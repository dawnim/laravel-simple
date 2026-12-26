package actions

import (
	"context"

	admin "github.com/dawnim/laravel-go-server/models"
	"github.com/dawnim/laravel-go-server/services"
	"go.laravel.com/model"
)

func SyncFiles(ctx context.Context, uid int64, kind string, old, ids []int64) ([]int64, error) {
	owner := services.Owner{Type: "user", ID: uid}
	return owner.SyncReferences(ctx, "bbs_"+kind, old, ids, kind != "message")
}

func Attachments(ctx context.Context, ids []int64) (map[int64]admin.AdminAttachment, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := model.Query[admin.AdminAttachment]().WhereEq("owner_type", "user").WhereIn("id", ids).Get(ctx)
	if err != nil {
		return nil, err
	}
	if err = services.LoadFiles(ctx, rows); err != nil {
		return nil, err
	}
	result := make(map[int64]admin.AdminAttachment, len(rows))
	for _, a := range rows {
		result[a.ID] = a
	}
	return result, nil
}
