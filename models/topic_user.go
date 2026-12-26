package models

type TopicUser struct {
	ID          int64  `json:"id"`
	TopicID     int64  `json:"topic_id"`
	UserID      int64  `json:"user_id"`
	LikedAt     *int64 `json:"liked_at"`
	FavoritedAt *int64 `json:"favorited_at"`
}

func (TopicUser) TableName() string { return "bbs_topic_users" }
