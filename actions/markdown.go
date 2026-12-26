package actions

import (
	"bytes"
	"html/template"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
	"go.laravel.com/str"
)

var markdown = goldmark.New(goldmark.WithExtensions(extension.GFM))
var handle = regexp.MustCompile(`(?:https?://|www\.)[^\s\x00，。！？、]+|(?:^|[^\w@\\])@([a-z][a-z0-9_]{0,29})\b`)
var attachment = regexp.MustCompile(`attachment:\d+`)

type PostText struct {
	Summary      string
	ImageIDs     []int64
	Mentions     []string
	source       []byte
	destinations map[*byte]int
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
	plain := make([]byte, len(post.source))
	skip := 0
	images := map[int64]int{}
	ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		switch v := node.(type) {
		case *ast.Image:
			if !entering {
				break
			}
			if id := attachmentID(v); id > 0 {
				if _, ok := images[id]; !ok {
					images[id] = len(post.ImageIDs)
					post.ImageIDs = append(post.ImageIDs, id)
				}
				post.destinations[&v.Destination[0]] = images[id]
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
				if skip == 0 {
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

// Goldmark 默认禁用原始 HTML 和危险链接。仅改写长帖中的附件图片节点，保留代码示例。
func RenderPost(content string, topicID int64) (template.HTML, error) {
	source := []byte(content)
	doc := markdown.Parser().Parse(text.NewReader(source))
	if topicID != 0 {
		base := "/api/bbs/topics/" + strconv.FormatInt(topicID, 10) + "/attachments/"
		ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
			if image, ok := node.(*ast.Image); ok && entering {
				if id := attachmentID(image); id > 0 {
					image.Destination = strconv.AppendInt([]byte(base), id, 10)
				}
			}
			return ast.WalkContinue, nil
		})
	}
	var out bytes.Buffer
	err := markdown.Renderer().Render(&out, source, doc)
	return template.HTML(out.String()), err
}

// Goldmark 的图片目标切片直接指向源文本，只修改这些位置，同名代码示例和链接原样保留。
func (p PostText) WithImages(ids []int64) string {
	if slices.Equal(ids, p.ImageIDs) {
		return string(p.source)
	}
	return string(attachment.ReplaceAllFunc(p.source, func(token []byte) []byte {
		if i, ok := p.destinations[&token[0]]; ok {
			return strconv.AppendInt([]byte("attachment:"), ids[i], 10)
		}
		return token
	}))
}
