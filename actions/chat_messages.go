package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
)

type ChatMessage struct {
	models.Message
	Sender      models.Profile   `json:"sender"`
	Attachments []ChatAttachment `json:"attachments"`
	Quote       *ChatQuote       `json:"quote,omitempty"`
}

type ChatAttachment struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Size int64  `json:"size"`
	Mime string `json:"mime"`
}

type ChatQuote struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Content string `json:"content"`
}

// Load the current source of a quote so hidden and recalled content never persists in replies.
func ChatMessages(ctx context.Context, rows []models.Message) ([]ChatMessage, error) {
	if len(rows) == 0 {
		return []ChatMessage{}, nil
	}
	var people, files, targets []int64
	for i := range rows {
		row := &rows[i]
		people = append(people, row.SenderID)
		if row.HiddenAt != nil || row.RecalledAt != nil {
			row.Content, row.AttachmentIDs, row.ReplyToID = "", db.NewJSON([]int64{}), nil
			continue
		}
		files = append(files, row.AttachmentIDs.V...)
		if row.ReplyToID != nil {
			targets = append(targets, *row.ReplyToID)
		}
	}
	quotes := make(map[int64]models.Message, len(targets))
	if len(targets) > 0 {
		originals, err := model.Query[models.Message]().WhereIn("id", targets).WhereNull("hidden_at").WhereNull("recalled_at").Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, original := range originals {
			people = append(people, original.SenderID)
			quotes[original.ID] = original
		}
	}
	users, err := Users(ctx, people)
	if err != nil {
		return nil, err
	}
	attachments, err := Attachments(ctx, files)
	if err != nil {
		return nil, err
	}
	out := make([]ChatMessage, len(rows))
	for i, row := range rows {
		item := ChatMessage{Message: row, Sender: users[row.SenderID], Attachments: make([]ChatAttachment, 0, len(row.AttachmentIDs.V))}
		for _, id := range row.AttachmentIDs.V {
			f := attachments[id]
			item.Attachments = append(item.Attachments, ChatAttachment{ID: id, Name: f.Name, Size: f.Size, Mime: f.Mime})
		}
		if row.ReplyToID != nil {
			q := &ChatQuote{ID: *row.ReplyToID, Content: "原消息已不可见"}
			if original, ok := quotes[q.ID]; ok && original.ConversationID == row.ConversationID {
				q.Name = users[original.SenderID].Name
				q.Content = str.Limit(original.Content, 80)
				if q.Content == "" {
					q.Content = "[附件]"
				}
			}
			item.Quote = q
		}
		out[i] = item
	}
	return out, nil
}
