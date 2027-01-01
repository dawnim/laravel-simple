package forum

import (
	"encoding/json/jsontext"
	"errors"
	"image"
	"image/png"
	"io"
	"os"
	"strings"

	"github.com/skip2/go-qrcode"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/lang"
	"go.laravel.com/web"
	"golang.org/x/image/draw"

	"app/services"
)

type appUpdate struct {
	Enabled       bool           `json:"enabled"`
	AndroidLatest string         `json:"android_latest"`
	AndroidMin    string         `json:"android_min"`
	IOSLatest     string         `json:"ios_latest"`
	IOSMin        string         `json:"ios_min"`
	AndroidURL    string         `json:"android_url"`
	IOSURL        string         `json:"ios_url"`
	Bundle        jsontext.Value `json:"bundle,omitempty"`
}

func AppUpdate(r *web.Request) *web.Response {
	row, err := db.Table("admin_settings").WhereEq("key", "app_update").Value[db.JSON[appUpdate]](r, "val")
	if db.IsNotFound(err) {
		row.V.Enabled = true
	} else if err != nil {
		return web.Fail(err)
	}
	links := services.From(r).Downloads
	row.V.AndroidURL, row.V.IOSURL = links.Android, links.IOS
	if row.V.Enabled {
		row.V.Bundle, err = os.ReadFile(config.From(r).App.PublicPath("updates", "manifest.json"))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return web.Fail(err)
		}
	}
	return web.JSON(row.V).WithHeader("Cache-Control", "no-store")
}

func Download(r *web.Request) *web.Response {
	const title = "App"
	head.Merge(r, head.Head{
		Title: title, Canonical: head.CurrentURL(), Type: "website",
		Description: lang.Get(r, "记录生活里的小事，和有趣的人聊聊。"),
	})
	return web.View("forum", Page{Title: title, Download: true})
}

func DownloadQR(r *web.Request) *web.Response {
	app := config.From(r).App
	code, err := qrcode.New(strings.TrimRight(app.URL, "/")+"/download", qrcode.Highest)
	if err != nil {
		return web.Fail(err)
	}
	return web.Stream(func(w io.Writer) error {
		const module = 12
		file, err := os.Open(app.PublicPath("pwa", "icon-192.png"))
		if err != nil {
			return code.Write(-module, w)
		}
		defer file.Close()
		icon, err := png.Decode(file)
		if err != nil {
			return code.Write(-module, w)
		}

		// 中心只占 7×7 个码点，图标四周留半格白边。
		qr := code.Image(-module)
		img := image.NewRGBA(qr.Bounds())
		draw.Draw(img, img.Bounds(), qr, image.Point{}, draw.Src)
		box := img.Bounds().Inset((img.Bounds().Dx() - 7*module) / 2)
		draw.Draw(img, box, image.White, image.Point{}, draw.Src)
		draw.BiLinear.Scale(img, box.Inset(module/2), icon, icon.Bounds(), draw.Over, nil)
		return png.Encode(w, img)
	}).WithHeader("Content-Type", "image/png").WithHeader("Cache-Control", "private, max-age=3600")
}
