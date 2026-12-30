package forum

import (
	"io"
	"strings"

	"github.com/skip2/go-qrcode"
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/lang"
	"go.laravel.com/web"
)

func Download(r *web.Request) *web.Response {
	const title = "App"
	head.Merge(r, head.Head{
		Title: title, Canonical: head.CurrentURL(), Type: "website",
		Description: lang.Get(r, "记录生活里的小事，和有趣的人聊聊。"),
	})
	return web.View("forum", Page{Title: title, Download: true})
}

func DownloadQR(r *web.Request) *web.Response {
	link := strings.TrimRight(config.From(r).App.URL, "/") + "/download"
	code, err := qrcode.New(link, qrcode.Medium)
	if err != nil {
		return web.Fail(err)
	}
	return web.Stream(func(w io.Writer) error {
		return code.Write(320, w)
	}).WithHeader("Content-Type", "image/png")
}
