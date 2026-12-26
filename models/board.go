package models

import admin "github.com/dawnim/laravel-go-server/models"

type Board struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Icon        string `json:"icon"`
	Description string `json:"description"`
	Sort        int64  `json:"sort"`
	Status      int64  `json:"status"`
	admin.Timestamps
}

func (Board) TableName() string { return "bbs_boards" }
