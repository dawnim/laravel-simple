package actions

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Recount(ctx context.Context, topicID int64) error {
	result, err := db.Table("bbs_replies").WhereEq("topic_id", topicID).WhereEq("status", 1).WhereNull("deleted_at").
		SelectRaw("count(*) as replies, max(created_at) as last_reply").First[struct {
		Replies   int64
		LastReply *int64
	}](ctx)
	if err != nil {
		return err
	}
	_, err = model.Query[models.Topic]().WhereEq("id", topicID).Update(ctx, db.Values{"reply_count": result.Replies, "last_reply_at": result.LastReply})
	return err
}

// 同一作者的重复发布在同一行锁下查重，不依赖额外的唯一约束。
func PreviousSubmission(ctx context.Context, table string, uid int64, requestID string) (int64, error) {
	if strings.TrimSpace(requestID) == "" || len(requestID) > 64 {
		return 0, web.Errorf(422, "请提供有效的请求号")
	}
	if _, err := db.Table("users").WhereEq("id", uid).LockForUpdate().Value[int64](ctx, "id"); err != nil {
		return 0, err
	}
	id, err := db.Table(table).WhereEq("user_id", uid).WhereEq("request_id", requestID).Value[int64](ctx, "id")
	if db.IsNotFound(err) {
		return 0, nil
	}
	return id, err
}

func MentionedUsers(ctx context.Context, names []string) (map[string]models.Profile, error) {
	if len(names) == 0 {
		return nil, nil
	}
	users, err := models.Profiles().WhereEq("status", 1).WhereIn("username", names).Get[models.Profile](ctx)
	profiles := make(map[string]models.Profile, len(users))
	for _, u := range users {
		profiles[u.Username] = u
	}
	return profiles, err
}

// 一页只查一次用户，每条正文只附带自己提及的人。
func MentionProfiles(ctx context.Context, texts []string) ([]map[string]models.Profile, error) {
	names := make([][]string, len(texts))
	var all []string
	for i, text := range texts {
		names[i] = Mentions(text)
		all = append(all, names[i]...)
	}
	users, err := MentionedUsers(ctx, all)
	if err != nil {
		return nil, err
	}
	result := make([]map[string]models.Profile, len(texts))
	for i, row := range names {
		if len(row) == 0 {
			continue
		}
		result[i] = make(map[string]models.Profile, len(row))
		for _, name := range row {
			if u, ok := users[name]; ok {
				result[i][name] = u
			}
		}
	}
	return result, nil
}

// 原图和已发布的引用可能被同时选中，图库按第一次出现的顺序去重。
func ImageIDs(ids []int64) db.JSON[[]int64] {
	seen := make(map[int64]bool, len(ids))
	images := make([]int64, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			images = append(images, id)
		}
	}
	return db.NewJSON(images)
}
