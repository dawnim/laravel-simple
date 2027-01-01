package actions

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

// 序号写入数据库，只在末尾追加，避免不同数据库按字符排序规则合并表情。
var messageEmojis = []string{"👍", "❤️", "😂", "😮", "😢", "🙏", "🔥", "🎉"}

type MessageReaction struct {
	Emoji string `json:"emoji"`
	Count int64  `json:"count"`
	Mine  bool   `json:"mine"`
}

func ReactToMessage(ctx context.Context, id int64, emoji *string) ([]MessageReaction, error) {
	if err := CanPost(ctx); err != nil {
		return nil, err
	}
	code := -1
	if emoji != nil {
		code = slices.Index(messageEmojis, *emoji)
		if code < 0 {
			return nil, web.Errorf(422, "请选择支持的表情")
		}
	}
	uid := models.CurrentUser(ctx).ID
	var result []MessageReaction
	err := db.Transaction(ctx, func(ctx context.Context) error {
		cid, err := db.Table("bbs_messages").WhereEq("id", id).WhereNull("hidden_at").WhereNull("recalled_at").
			LockForUpdate().Value[int64](ctx, "conversation_id")
		if err != nil {
			return err
		}
		mine := db.Table("bbs_message_reactions").WhereEq("message_id", id).WhereEq("user_id", uid)
		current, err := db.Table("bbs_conversations").WhereEq("id", cid).Select("code").
			SelectSub(mine.Select("emoji"), "emoji").First[struct {
			Code  string
			Emoji *int
		}](ctx)
		if err != nil {
			return err
		}
		var peer int64
		if current.Code == "lobby" {
			if !LobbyEnabled(ctx) {
				return web.Errorf(404, "聊天广场已关闭")
			}
		} else if peer, err = privatePeer(ctx, cid, uid); err != nil {
			return err
		}

		var changed int64
		if emoji == nil {
			changed, err = mine.Delete(ctx)
		} else if current.Emoji == nil || *current.Emoji != code {
			changed, err = db.Table("bbs_message_reactions").Upsert(ctx, []db.Values{{"message_id": id, "user_id": uid, "emoji": code}},
				[]string{"message_id", "user_id"}, []string{"emoji"})
		}
		if err != nil {
			return err
		}
		counts, err := messageReactions(ctx, []int64{id})
		if err != nil {
			return err
		}
		result = counts[id]
		if changed == 0 {
			return nil
		}
		if current.Code == "lobby" {
			return Changed(ctx, "bbs.lobby.changed", id)
		}
		return Changed(ctx, "bbs.message.changed", id, uid, peer)
	})
	return result, err
}

func messageReactions(ctx context.Context, ids []int64) (map[int64][]MessageReaction, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := db.Table("bbs_message_reactions").WhereIn("message_id", ids).Select("message_id", "emoji").
		SelectRaw("count(*) as total, max(case when user_id = ? then 1 else 0 end) as mine", models.CurrentUser(ctx).ID).
		GroupBy("message_id", "emoji").OrderBy("emoji").Get[struct {
		MessageID int64
		Emoji     int
		Total     int64
		Mine      bool
	}](ctx)
	if err != nil {
		return nil, err
	}
	result := make(map[int64][]MessageReaction)
	for _, row := range rows {
		if row.Emoji < 0 || row.Emoji >= len(messageEmojis) {
			continue
		}
		result[row.MessageID] = append(result[row.MessageID], MessageReaction{
			Emoji: messageEmojis[row.Emoji], Count: row.Total, Mine: row.Mine,
		})
	}
	return result, nil
}
