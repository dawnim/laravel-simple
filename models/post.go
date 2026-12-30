package models

type Post struct {
	ID      int64  `json:"id"`
	TopicID int64  `json:"topic_id"`
	Content string `json:"content"`
}

func (Post) TableName() string { return "bbs_posts" }
