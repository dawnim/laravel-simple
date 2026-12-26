package media

import (
	"slices"
	"strconv"
	"strings"

	"github.com/dawnim/laravel-go-server/handlers"
	admin "github.com/dawnim/laravel-go-server/models"
	"github.com/dawnim/laravel-go-server/services"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	id, err := handlers.ID(r)
	if err != nil {
		return web.Fail(err)
	}
	fileID, _ := strconv.ParseInt(r.PathValue("attachment"), 10, 64)
	switch r.PathValue("resource") {
	case "topics":
		row, err := models.VisibleTopics().Find(r, id)
		if err != nil {
			return web.Fail(err)
		}
		if !slices.Contains(row.ImageIDs.V, fileID) {
			return web.Abort(404)
		}
	case "replies":
		row, err := models.VisibleReplies().Find(r, id)
		if err != nil {
			return web.Fail(err)
		}
		if !slices.Contains(row.ImageIDs.V, fileID) {
			return web.Abort(404)
		}
	case "messages":
		user := models.CurrentUser(r)
		if user == nil {
			return web.Abort(401)
		}
		row, err := model.Query[models.Message]().WhereNull("recalled_at").WhereNull("hidden_at").
			WhereIn("conversation_id", actions.VisibleConversations(r, user.ID).Select("id")).Find(r, id)
		if err != nil {
			return web.Fail(err)
		}
		if !slices.Contains(row.AttachmentIDs.V, fileID) {
			return web.Abort(404)
		}
	case "":
		fileID, err = model.Query[models.User]().WhereEq("id", id).WhereEq("status", 1).Value[int64](r, "avatar_id")
		if err != nil {
			return web.Fail(err)
		}
	default:
		return web.Abort(404)
	}
	return Serve(r, fileID)
}

// Serve streams an attachment after the caller verifies its business record.
func Serve(r *web.Request, fileID int64) *web.Response {
	a, err := model.Query[admin.AdminAttachment]().WhereEq("owner_type", "user").Find(r, fileID)
	if err != nil {
		return web.Fail(err)
	}
	f, err := model.Find[admin.AdminFile](r, a.FileID)
	if err != nil {
		return web.Fail(err)
	}
	disk, err := services.PrivateDisk(r, f.Disk)
	if err != nil {
		return web.Fail(err)
	}
	var res *web.Response
	if r.URL.Query().Get("thumb") == "1" && f.Thumbnail != "" {
		res = web.DiskFile(disk, f.Thumbnail).WithHeader("Content-Type", "image/jpeg")
	} else if strings.HasPrefix(f.Mime, "image/") && f.Mime != "image/svg+xml" {
		res = web.DiskFile(disk, f.Path).WithHeader("Content-Type", f.Mime)
	} else {
		res = web.DiskDownload(disk, f.Path, a.Name)
	}
	return res.WithHeader("Cache-Control", "private, no-store").WithHeader("X-Content-Type-Options", "nosniff")
}
