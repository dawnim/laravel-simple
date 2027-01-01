package actions

import (
	"context"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/dawnim/laravel-go-server/handlers"
	"github.com/dawnim/laravel-go-server/services"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

type TopicInput struct {
	Title    validation.Sometimes[*string] `json:"title"`
	Text     validation.Sometimes[*string] `json:"text"`
	Place    validation.Sometimes[*string] `json:"place"`
	Content  validation.Sometimes[*string] `json:"content"`
	ImageIDs []int64                       `json:"image_ids"`
}

type ReplyInput struct {
	Content  validation.Sometimes[*string] `json:"content"`
	ImageIDs []int64                       `json:"image_ids"`
}

// 网络图片在事务前导入，避免占用主题、回复的行锁。
func PreparePost(ctx context.Context, owner services.Owner, content validation.Sometimes[*string], reply bool) (PostText, error) {
	if !content.Present {
		return PostText{}, nil
	}
	post := ParsePost(handlers.Text(content))
	if reply && len(post.ImageIDs) > 9 {
		return post, web.Errorf(422, "回复最多 65535 字节和 9 张图片")
	}
	return post, post.ImportImages(ctx, owner)
}

func (f TopicInput) Save(ctx context.Context, editor services.Owner, topic *models.Topic, post *PostText) error {
	hasBody := topic.Title != nil
	if f.Title.Present {
		topic.Title = new(handlers.Text(f.Title))
	}
	if topic.Title != nil || f.Content.Present {
		if topic.Title == nil || *topic.Title == "" || utf8.RuneCountInString(*topic.Title) > 200 {
			return web.Errorf(422, "长帖标题需为 1 至 200 个字符")
		}
		if f.Text.Present || len(f.ImageIDs) > 0 {
			return web.Errorf(422, "长帖的摘要与图片由正文生成")
		}
		if hasBody && !f.Content.Present {
			return model.Save(ctx, topic)
		}
		if handlers.Text(f.Content) == "" {
			return web.Errorf(422, "请输入长帖正文")
		}
		topic.Text, f.ImageIDs = post.Summary, post.ImageIDs
		topic.Place = ""
	} else {
		if f.Place.Present {
			topic.Place = str.Squish(handlers.Text(f.Place))
			if utf8.RuneCountInString(topic.Place) > 80 {
				return web.Errorf(422, "地点名称最多 80 个字符")
			}
		}
		if f.Text.Present {
			topic.Text = strings.ReplaceAll(handlers.Text(f.Text), "\r\n", "\n")
		}
		if f.ImageIDs == nil {
			f.ImageIDs = topic.ImageIDs.V
		}
		if topic.Text == "" && len(f.ImageIDs) == 0 {
			return web.Errorf(422, "请填写动态或选择图片")
		}
		if utf8.RuneCountInString(topic.Text) > 512 || len(f.ImageIDs) > 9 {
			return web.Errorf(422, "动态最多 512 个字符和 9 张图片")
		}
		post.Mentions = Mentions(topic.Text)
	}
	files, err := SyncPostFiles(ctx, editor, topic.UserID, "topic", topic.ImageIDs.V, f.ImageIDs)
	if err != nil {
		return err
	}
	topic.ImageIDs = AttachmentIDs(files)
	if topic.ID == 0 {
		err = model.Create(ctx, topic)
	} else {
		err = model.Save(ctx, topic)
	}
	if err != nil {
		return err
	}
	if topic.Title != nil {
		body := db.Values{"topic_id": topic.ID, "content": post.WithImages(files)}
		if _, err := db.Table("bbs_posts").Upsert(ctx, []db.Values{body}, []string{"topic_id"}, []string{"content"}); err != nil {
			return err
		}
	}
	return services.BindAttachments(ctx, topic.TableName(), topic.ID, topic.ImageIDs.V)
}

func Gallery(ids, inline []int64) []int64 {
	if len(inline) == 0 {
		return ids
	}
	return slices.DeleteFunc(slices.Clone(ids), func(id int64) bool { return slices.Contains(inline, id) })
}

func (f ReplyInput) Save(ctx context.Context, editor services.Owner, row *models.Reply, post *PostText) error {
	if f.ImageIDs == nil {
		f.ImageIDs = row.ImageIDs.V
		if f.Content.Present && strings.Contains(row.Content, "attachment:") {
			f.ImageIDs = Gallery(f.ImageIDs, ParsePost(row.Content).ImageIDs)
		}
	}
	if f.Content.Present {
		row.Content = handlers.Text(f.Content)
	} else {
		*post = ParsePost(row.Content)
	}
	if row.Content == "" && len(f.ImageIDs) == 0 {
		return web.Errorf(422, "请填写回复或选择图片")
	}
	if len(f.ImageIDs) > 9 {
		return web.Errorf(422, "回复最多 65535 字节和 9 张图片")
	}
	ids, err := SyncPostFiles(ctx, editor, row.UserID, "reply", row.ImageIDs.V, append(post.ImageIDs, f.ImageIDs...))
	if err != nil {
		return err
	}
	row.ImageIDs = AttachmentIDs(ids)
	row.Content = post.WithImages(ids)
	if len(row.ImageIDs.V) > 9 || len(row.Content) > 65535 {
		return web.Errorf(422, "回复最多 65535 字节和 9 张图片")
	}
	if row.ID == 0 {
		err = model.Create(ctx, row)
	} else {
		err = model.Save(ctx, row)
	}
	if err != nil {
		return err
	}
	return services.BindAttachments(ctx, row.TableName(), row.ID, row.ImageIDs.V)
}
