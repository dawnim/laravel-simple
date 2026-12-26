package models

import (
	"context"

	admin "github.com/dawnim/laravel-go-server/models"
)

type Article struct {
	ID           int64  `json:"id"`
	Title        string `json:"title"`
	Content      string `json:"content"`
	Status       int64  `json:"status"`
	CreatedBy    int64  `json:"-"`
	DepartmentID int64  `json:"-"`
	admin.Timestamps
}

func (a *Article) Creating(ctx context.Context) error {
	user := admin.CurrentUser(ctx)
	a.CreatedBy, a.DepartmentID = user.ID, user.DepartmentID
	return a.Timestamps.Creating(ctx)
}
