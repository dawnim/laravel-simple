package forum

import (
	"go.laravel.com/head"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Announcements(r *web.Request) *web.Response {
	rows, err := models.VisibleAnnouncements(r).OrderByDesc("id").Select("id", "title", "starts_at", "created_at").Paginate[models.Announcement](r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"items": rows.Items(), "page": rows.CurrentPage(), "per_page": rows.PerPage(), "total": rows.Total()})
}

func Announcement(r *web.Request) *web.Response {
	row, err := models.VisibleAnnouncements(r).FromRoute(r, "id")
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(row)
}

func ShowAnnouncement(r *web.Request) *web.Response {
	row, err := models.VisibleAnnouncements(r).FromRoute(r, "id")
	if err != nil {
		return web.Fail(err)
	}
	body, err := actions.RenderPost(row.Content, "announcements", row.ID)
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: row.Title, Type: "article", Canonical: head.CurrentURL(), Description: str.Limit(actions.ParsePost(row.Content).Summary, 150)})
	return web.View("forum", Page{Title: row.Title, Announcement: &row, Body: body})
}
