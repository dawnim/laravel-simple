package forum

import (
	"cmp"
	"fmt"
	"regexp"

	"github.com/dawnim/laravel-go-server/services"
	"go.laravel.com/date"
	"go.laravel.com/web"
)

type footerLink struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

type footer struct {
	Copyright string       `json:"copyright"`
	Links     []footerLink `json:"links,omitempty"`
	Records   []footerLink `json:"records,omitempty"`
}

var policeCode = regexp.MustCompile(`[0-9]+`)

// 网页、App 和小程序只接收公开的页脚内容。
func siteFooter(r *web.Request) (footer, error) {
	s, err := services.Settings(r)
	if err != nil {
		return footer{}, err
	}
	f := footer{Copyright: fmt.Sprintf("© %d %s", date.Now(r).Year(), cmp.Or(s.Copyright, "TealIsle"))}
	if !s.HideProjectLinks {
		f.Links = []footerLink{
			{"项目源码", cmp.Or(s.SourceURL, "https://github.com/dawnim/laravel-simple")},
			{"使用文档", cmp.Or(s.DocsURL, "https://docs.tealisle.com/")},
		}
	}
	if s.ICP != "" {
		f.Records = append(f.Records, footerLink{s.ICP, "https://beian.miit.gov.cn/"})
	}
	if s.Police != "" {
		f.Records = append(f.Records, footerLink{s.Police, "https://beian.mps.gov.cn/#/query/webSearch?code=" + policeCode.FindString(s.Police)})
	}
	return f, nil
}

func Footer(r *web.Request) *web.Response {
	f, err := siteFooter(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(f)
}
