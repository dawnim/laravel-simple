package actions

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"regexp"
	"strconv"
	"strings"

	"github.com/dawnim/laravel-go-server/services"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"go.laravel.com/rate"
	"go.laravel.com/str"
)

var markdown = goldmark.New(goldmark.WithExtensions(extension.GFM), goldmark.WithRendererOptions(html.WithHardWraps()))
var handle = regexp.MustCompile(`(?:https?://|www\.)[^\s\x00，。！？、]+|(?:^|[^\w@\\])@([a-z][a-z0-9_]{0,29})\b`)

type PostText struct {
	Summary      string
	ImageIDs     []int64
	Mentions     []string
	source       []byte
	destinations map[*byte]int
	urls         []string
}

func Mentions(content string) []string {
	if !strings.Contains(content, "@") {
		return nil
	}
	return ParsePost(content).Mentions
}

func ParsePost(content string) PostText {
	post := PostText{source: []byte(content), destinations: make(map[*byte]int)}
	doc := markdown.Parser().Parse(text.NewReader(post.source))
	var preview strings.Builder
	var plain []byte
	if strings.Contains(content, "@") {
		plain = make([]byte, len(post.source))
	}
	skip := 0
	images := map[string]int{}
	ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		switch v := node.(type) {
		case *ast.Image:
			if !entering {
				break
			}
			if url := string(v.Destination); url != "" {
				if _, ok := images[url]; !ok {
					images[url] = len(post.ImageIDs)
					post.ImageIDs = append(post.ImageIDs, attachmentID(v))
					post.urls = append(post.urls, url)
				}
				post.destinations[&v.Destination[0]] = images[url]
			}
			return ast.WalkSkipChildren, nil
		case *ast.CodeSpan, *ast.Link, *ast.Blockquote:
			if entering {
				skip++
			} else {
				skip--
			}
		case *ast.Text:
			if entering {
				preview.Write(v.Value(post.source))
				if v.SoftLineBreak() || v.HardLineBreak() {
					preview.WriteByte(' ')
				}
				if skip == 0 && plain != nil {
					copy(plain[v.Segment.Start:], v.Value(post.source))
				}
			}
		}
		if !entering && node.Type() == ast.TypeBlock {
			preview.WriteByte(' ')
		}
		return ast.WalkContinue, nil
	})
	post.Summary = str.LimitWith(strings.Join(strings.Fields(preview.String()), " "), 512, "")
	if plain == nil {
		return post
	}
	seen := map[string]bool{}
	for _, match := range handle.FindAllSubmatch(plain, -1) {
		name := string(match[1])
		if name != "" && name != "all" && !seen[name] {
			post.Mentions = append(post.Mentions, name)
			seen[name] = true
		}
	}
	return post
}

func attachmentID(image *ast.Image) int64 {
	value, ok := strings.CutPrefix(string(image.Destination), "attachment:")
	if !ok {
		return 0
	}
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0
	}
	return id
}

// 在业务事务外导入图片，避免下载时占用行锁。普通链接和代码块不参与导入。
func (p PostText) ImportImages(ctx context.Context, owner services.Owner) error {
	for i, url := range p.urls {
		if p.ImageIDs[i] > 0 {
			continue
		}
		if owner.Type == "admin" && strings.HasPrefix(url, "/admin/attachments/") && strings.HasSuffix(url, "/download") {
			id, err := strconv.ParseInt(strings.TrimSuffix(strings.TrimPrefix(url, "/admin/attachments/"), "/download"), 10, 64)
			if err == nil && id > 0 {
				p.ImageIDs[i] = id
				continue
			}
		}
		if owner.Type == "user" {
			if _, err := rate.Attempt(ctx, fmt.Sprintf("bbs:images:%d", owner.ID), rate.PerMinute(20)); err != nil {
				return err
			}
		}
		image, err := owner.ImportImage(ctx, url, services.FileInfo{})
		if err != nil {
			return err
		}
		p.ImageIDs[i] = image.ID
	}
	return nil
}

// Goldmark 默认禁用原始 HTML 和危险链接。仅改写实际图片节点，保留代码示例。
func RenderPost(content string, resource string, id int64) (template.HTML, error) {
	source := []byte(content)
	doc := markdown.Parser().Parse(text.NewReader(source))
	base := fmt.Sprintf("/api/bbs/%s/%d/attachments/", resource, id)
	ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if image, ok := node.(*ast.Image); ok && entering {
			if id := attachmentID(image); id > 0 {
				image.Destination = strconv.AppendInt([]byte(base), id, 10)
			}
		}
		return ast.WalkContinue, nil
	})
	var out bytes.Buffer
	err := markdown.Renderer().Render(&out, source, doc)
	return template.HTML(out.String()), err
}

// Goldmark 的图片目标切片指向源文本，只替换相应位置。
func (p PostText) WithImages(ids []int64) string {
	if len(p.destinations) == 0 {
		return string(p.source)
	}
	var out strings.Builder
	start := 0
	for i := range p.source {
		if n, ok := p.destinations[&p.source[i]]; ok {
			out.Write(p.source[start:i])
			out.WriteString("attachment:")
			out.WriteString(strconv.FormatInt(ids[n], 10))
			start = i + len(p.urls[n])
		}
	}
	out.Write(p.source[start:])
	return out.String()
}
