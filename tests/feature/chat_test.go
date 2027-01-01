package feature_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/dawnim/laravel-go-server/services"
	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/actions"
	"app/events"
	"app/tests"
)

const conversations = "/api/bbs/conversations"

func TestForumPrivateConversation(t *testing.T) {
	c := tests.New(t)
	alice, aliceID := forumUser(c, "alice")
	bob, bobID := forumUser(c, "bobby")
	other, _ := forumUser(c, "outsider")
	aliceUID, bobUID := publicUID(c, aliceID), publicUID(c, bobID)
	c.GetJSON(conversations).AssertStatus(401)
	alice.PostJSON(conversations, map[string]string{"user_id": aliceUID, "content": "hi", "request_id": "bad"}).AssertStatus(422)
	alice.PostJSON(conversations, map[string]string{"user_id": fmt.Sprint(bobID), "content": "hi", "request_id": "bad"}).AssertStatus(404)
	first := map[string]string{"user_id": bobUID, "content": "hello @outsider", "request_id": "first"}
	msg := alice.PostJSON(conversations, first).AssertOK().AssertJSONMissingPath("sender_id").
		AssertJSONMissingPath("sender.id").AssertJSONPath("sender.unique_id", aliceUID).JSON[actions.ChatMessage]()
	key := fmt.Sprintf("dm:%d:%d", aliceID, bobID)
	id, err := db.Table("bbs_conversations").WhereEq("code", key).Value[int64](c.Context(), "id")
	if err != nil {
		t.Fatal(err)
	}
	alice.PostJSON(conversations, first).AssertOK().AssertJSONPath("id", msg.ID).AssertJSONPath("conversation_id", fmt.Sprintf("dm:%d", id))
	alice.GetJSON(conversations + "/" + key + "/messages").AssertStatus(404)
	alice.PostJSON(conversations+"/"+key+"/messages", first).AssertStatus(404)
	c.AssertDatabaseHas("bbs_messages", db.Values{"id": msg.ID, "conversation_id": id})
	c.AssertDatabaseHas("bbs_conversation_users", db.Values{"user_id": aliceID, "conversation_id": id})
	c.AssertDatabaseHas("bbs_conversation_users", db.Values{"user_id": bobID, "conversation_id": id})
	c.AssertDatabaseCount("bbs_messages", 1).AssertDatabaseCount("bbs_conversation_users", 2).AssertDatabaseCount("bbs_notifications", 0)
	dm := conversations + "/" + msg.ConversationCode
	history := dm + "/messages"
	bob.GetJSON(conversations).AssertOK().AssertJSONPath("items.0.id", "lobby").AssertJSONPath("items.1.id", msg.ConversationCode).
		AssertJSONPath("items.1.last_message.conversation_id", msg.ConversationCode).AssertJSONPath("items.1.peer.unique_id", aliceUID).
		AssertJSONMissingPath("items.1.peer.id").AssertDontSee(key).
		AssertJSONPath("items.1.first_unread_id", msg.ID).AssertJSONPath("items.1.unread_count", 1)
	bob.GetJSON("/api/bbs/unread").AssertOK().AssertJSONPath("messages", 1)
	alice.GetJSON("/api/bbs/unread").AssertOK().AssertJSONPath("messages", 0)
	other.GetJSON(history).AssertStatus(404)
	other.PostJSON(history, map[string]string{"request_id": "outsider", "content": "hi"}).AssertStatus(404)
	other.PutJSON(dm+"/read", map[string]int64{"last_read_id": msg.ID}).AssertStatus(404)
	other.PutJSON(dm+"/block", nil).AssertStatus(404)

	reply := bob.PostJSON(conversations, map[string]any{"user_id": aliceUID, "content": "welcome", "request_id": "second", "reply_to_id": msg.ID, "is_quote": true}).
		AssertOK().AssertJSONPath("conversation_id", msg.ConversationCode).AssertJSONPath("quote.content", "hello @outsider").JSON[actions.ChatMessage]()
	c.AssertDatabaseCount("bbs_conversations", 2).AssertDatabaseCount("bbs_conversation_users", 2)
	broadcasts := broadcasttest.New(c)
	alice.GetJSON(conversations).AssertOK().AssertJSONPath("items.1.peer_last_read_id", 0)
	bob.PutJSON(dm+"/read", map[string]int64{"last_read_id": reply.ID}).AssertOK()
	bob.PutJSON(dm+"/read", map[string]int64{"last_read_id": msg.ID}).AssertOK().AssertJSONPath("last_read_id", reply.ID)
	broadcasts.AssertBroadcastedTimes[events.ForumChanged](1)
	broadcasts.AssertBroadcasted(func(e events.ForumChanged, b broadcasttest.Broadcast) bool {
		return e.Name == "bbs.read.changed" && e.ID == reply.ID && len(b.Channels) == 2 &&
			slices.Contains(b.Channels, broadcast.Presence("user."+aliceUID)) && slices.Contains(b.Channels, broadcast.Presence("user."+bobUID))
	})
	alice.GetJSON(conversations).AssertOK().AssertJSONPath("items.1.peer_last_read_id", reply.ID).AssertJSONPath("items.1.last_read_id", 0)
	bob.GetJSON(conversations).AssertOK().AssertJSONPath("items.1.unread_count", 0)
	bob.GetJSON("/api/bbs/unread").AssertOK().AssertJSONPath("messages", 0)
	bob.PutJSON(dm+"/block", nil).AssertStatus(204)
	alice.DeleteJSON(dm + "/block").AssertStatus(204)
	bob.GetJSON(conversations).AssertOK().AssertJSONPath("items.1.blocked", true)
	for _, user := range []*laraveltest.Client{alice, bob} {
		user.PostJSON(history, map[string]string{"content": "blocked", "request_id": "third"}).AssertStatus(403)
	}
	bob.DeleteJSON(dm + "/block").AssertStatus(204)
	alice.PostJSON(history, map[string]string{"content": "ok", "request_id": "third"}).AssertOK()
	recall := fmt.Sprintf("/api/bbs/messages/%d", msg.ID)
	bob.DeleteJSON(recall).AssertStatus(404)
	alice.DeleteJSON(recall).AssertStatus(204)
	alice.DeleteJSON(recall).AssertStatus(204)
	bob.GetJSON(history).AssertOK().AssertDontSee("hello @outsider").AssertJSONPath("items.1.quote.content", "")
	c.Travel(121 * time.Second)
	bob.DeleteJSON(fmt.Sprintf("/api/bbs/messages/%d", reply.ID)).AssertStatus(409)
}

func TestForumLobby(t *testing.T) {
	c := tests.New(t)
	a, _ := forumUser(c, "alice")
	b, bid := forumUser(c, "bobby")
	lobby := conversations + "/lobby/messages"
	id, err := db.Table("bbs_conversations").WhereEq("code", "lobby").Value[int64](c.Context(), "id")
	if err != nil {
		t.Fatal(err)
	}
	a.GetJSON(fmt.Sprintf("%s/dm:%d/messages", conversations, id)).AssertStatus(404)
	body := map[string]string{"request_id": "first", "content": "hi @bobby @bobby"}
	a.PostJSON(lobby, map[string]string{"content": strings.Repeat("字", 1001), "request_id": "long"}).AssertStatus(422)
	initial := a.PostJSON(lobby, body).AssertOK().JSON[actions.ChatMessage]()
	a.PostJSON(lobby, body).AssertOK().AssertJSONPath("id", initial.ID).AssertJSONPath("conversation_id", "lobby")
	a.PostJSON(lobby, map[string]string{"content": "too soon", "request_id": "second"}).AssertStatus(429).AssertHeaderPresent("Retry-After")
	b.GetJSON(lobby).AssertOK().AssertJSONPath("mentions.bobby.unique_id", publicUID(c, bid)).AssertJSONMissingPath("mentions.bobby.id")
	b.GetJSON("/api/bbs/notifications").AssertOK().AssertJSONPath("items.0.excerpt", body["content"]).AssertJSONPath("items.0.topic_id", 0)
	b.PostJSON(lobby, map[string]any{"content": "@alice", "reply_to_id": initial.ID, "is_quote": true, "request_id": "answer"}).AssertOK()
	c.AssertDatabaseCount("bbs_conversation_users", 0).AssertDatabaseCount("bbs_notifications", 2)
	a.PostJSON(conversations, map[string]any{"user_id": publicUID(c, bid), "request_id": "cross", "content": "bad", "reply_to_id": initial.ID}).AssertStatus(404)
	c.AssertDatabaseCount("bbs_conversation_users", 0)
	a.DeleteJSON(fmt.Sprintf("/api/bbs/messages/%d", initial.ID)).AssertStatus(204)
	b.GetJSON(lobby).AssertOK().AssertDontSee("hi @bobby")
	if err := services.SaveGroup(c.Context(), "bbs", db.NewJSON(map[string]bool{"lobby": false})); err != nil {
		t.Fatal(err)
	}
	b.GetJSON(lobby).AssertStatus(404)
	b.PostJSON(lobby, body).AssertStatus(404)
	b.GetJSON(conversations).AssertOK().AssertJSONCount("items", 0)
}

func TestForumLobbyReactions(t *testing.T) {
	c, admin := communityAdmin(t)
	alice, _ := forumUser(c, "alice")
	bob, bid := forumUser(c, "bobby")
	const lobby = conversations + "/lobby/messages"
	msg := alice.PostJSON(lobby, map[string]string{"request_id": "first", "content": "hi"}).
		AssertOK().AssertJSONCount("reactions", 0).JSON[actions.ChatMessage]()
	path := fmt.Sprintf("/api/bbs/messages/%d/reaction", msg.ID)
	back := fmt.Sprintf("%s/messages/%d", community, msg.ID)
	heart := map[string]string{"emoji": "❤️"}
	broadcasts := broadcasttest.New(c)
	c.PutJSON(path, heart).AssertStatus(401)
	bob.PutJSON(path, map[string]string{"emoji": "invalid"}).AssertStatus(422)
	bob.PutJSON(path, heart).AssertOK().AssertJSONPath("reactions.0.mine", true)
	broadcasts.AssertBroadcasted(func(e events.ForumChanged, b broadcasttest.Broadcast) bool {
		return e.Name == "bbs.lobby.changed" && e.ID == msg.ID && len(b.Channels) == 1 && b.Channels[0] == broadcast.Private("bbs.lobby")
	})
	bob.PutJSON(path, heart).AssertOK().AssertJSONPath("reactions.0.count", 1)
	broadcasts.AssertBroadcastedTimes[events.ForumChanged](1)
	alice.PutJSON(path, heart).AssertOK().AssertJSONPath("reactions.0.count", 2)
	alice.PutJSON(path, map[string]string{"emoji": "👍"}).AssertOK().AssertJSONCount("reactions", 2).
		AssertJSONPath("reactions.0.emoji", "👍").AssertJSONPath("reactions.0.mine", true).
		AssertJSONPath("reactions.1.emoji", "❤️").AssertJSONPath("reactions.1.mine", false).AssertJSONPath("reactions.1.count", 1)
	bob.GetJSON(lobby).AssertOK().AssertJSONPath("items.0.reactions.0.mine", false).AssertJSONPath("items.0.reactions.1.mine", true)
	alice.DeleteJSON(path).AssertOK().AssertJSONCount("reactions", 1)
	alice.DeleteJSON(path).AssertOK().AssertJSONCount("reactions", 1)
	c.AssertDatabaseCount("bbs_messages", 1).AssertDatabaseCount("bbs_notifications", 0).AssertDatabaseCount("bbs_message_reactions", 1)
	admin.PatchJSON(fmt.Sprintf("%s/users/%d/mute", community, bid), map[string]int64{"value": c.Now().Add(time.Hour).Unix()}).AssertOK()
	bob.PutJSON(path, heart).AssertStatus(403)
	on, off := map[string]int{"value": 1}, map[string]int{"value": 0}
	admin.PatchJSON(community+"/lobby", off).AssertOK()
	alice.PutJSON(path, heart).AssertStatus(404)
	admin.PatchJSON(community+"/lobby", on).AssertOK()
	admin.PatchJSON(back+"/hide", on).AssertOK()
	alice.PutJSON(path, heart).AssertStatus(404)
	alice.GetJSON(lobby).AssertOK().AssertJSONCount("items.0.reactions", 0)
	admin.PatchJSON(back+"/hide", off).AssertOK()
	alice.GetJSON(lobby).AssertOK().AssertJSONCount("items.0.reactions", 1)
	admin.DeleteJSON(back).AssertOK()
	alice.PutJSON(path, heart).AssertStatus(404)
	c.AssertDatabaseCount("bbs_message_reactions", 0)
}

func TestForumPrivateReactions(t *testing.T) {
	c := tests.New(t)
	alice, aid := forumUser(c, "alice")
	bob, bid := forumUser(c, "bobby")
	other, _ := forumUser(c, "outsider")
	msg := alice.PostJSON(conversations, map[string]any{"user_id": publicUID(c, bid), "request_id": "dm", "content": "hi"}).AssertOK().JSON[actions.ChatMessage]()
	dm := conversations + "/" + msg.ConversationCode
	message := fmt.Sprintf("/api/bbs/messages/%d", msg.ID)
	path := message + "/reaction"
	reaction := map[string]string{"emoji": "🎉"}
	broadcasts := broadcasttest.New(c)
	other.PutJSON(path, reaction).AssertStatus(404)
	other.DeleteJSON(path).AssertStatus(404)
	broadcasts.AssertNothingBroadcasted()
	bob.PutJSON(path, reaction).AssertOK().AssertJSONPath("reactions.0.mine", true)
	aliceChannel, bobChannel := broadcast.Presence("user."+publicUID(c, aid)), broadcast.Presence("user."+publicUID(c, bid))
	broadcasts.AssertBroadcasted(func(e events.ForumChanged, b broadcasttest.Broadcast) bool {
		return e.Name == "bbs.message.changed" && e.ID == msg.ID && len(b.Channels) == 2 &&
			slices.Contains(b.Channels, aliceChannel) && slices.Contains(b.Channels, bobChannel)
	})
	alice.GetJSON(dm+"/messages").AssertOK().AssertJSONPath("items.0.reactions.0.mine", false)
	alice.GetJSON("/api/bbs/unread").AssertOK().AssertJSONPath("messages", 0)
	bob.GetJSON("/api/bbs/unread").AssertOK().AssertJSONPath("messages", 1)
	bob.PutJSON(dm+"/block", nil).AssertStatus(204)
	alice.PutJSON(path, reaction).AssertStatus(403)
	bob.DeleteJSON(path).AssertStatus(403)
	bob.DeleteJSON(dm + "/block").AssertStatus(204)
	bob.DeleteJSON(path).AssertOK().AssertJSONCount("reactions", 0)
	bob.PutJSON(path, reaction).AssertOK()
	alice.DeleteJSON(message).AssertStatus(204)
	bob.PutJSON(path, reaction).AssertStatus(404)
	c.AssertDatabaseCount("bbs_message_reactions", 0)
}

func TestForumChatAttachments(t *testing.T) {
	c, admin := communityAdmin(t)
	a, _ := forumUser(c, "alice")
	b, bid := forumUser(c, "bobby")
	other, _ := forumUser(c, "outsider")
	file := a.Upload("/api/attachments", nil, webtest.File{Field: "file", Name: "hello.txt", Content: []byte("private attachment")}).
		AssertOK().JSON[struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}]().Data
	body := map[string]any{"user_id": publicUID(c, bid), "request_id": "file", "attachment_ids": []int64{file.ID, file.ID}}
	other.PostJSON(conversations, body).AssertStatus(422)
	msg := a.PostJSON(conversations, body).AssertOK().AssertJSONCount("attachments", 1).AssertJSONCount("attachment_ids", 1).AssertJSONPath("attachments.0.name", "hello.txt").JSON[actions.ChatMessage]()
	path := fmt.Sprintf("/api/bbs/messages/%d/attachments/%d", msg.ID, msg.Attachments[0].ID)
	other.GetJSON(path).AssertStatus(404)
	b.Get(path).AssertOK().AssertSee("private attachment")
	b.PutJSON(path+"/played", nil).AssertStatus(404)
	a.DeleteJSON(fmt.Sprintf("/api/bbs/messages/%d", msg.ID)).AssertStatus(204)
	b.GetJSON(path).AssertStatus(404)

	msg = a.PostJSON(conversations+"/lobby/messages", map[string]any{"request_id": "lobby", "attachment_ids": []int64{file.ID}}).AssertOK().JSON[actions.ChatMessage]()
	path = fmt.Sprintf("/api/bbs/messages/%d/attachments/%d", msg.ID, msg.Attachments[0].ID)
	back := fmt.Sprintf("%s/messages/%d", community, msg.ID)
	admin.PatchJSON(back, map[string]string{"content": "说明"}).AssertOK()
	b.Get(path).AssertOK().AssertSee("private attachment")
	admin.DeleteJSON(back).AssertOK()
	b.GetJSON(path).AssertStatus(404)
	c.AssertDatabaseHas("admin_attachments", db.Values{"id": file.ID, "scope": "library"})
}

func TestForumVoiceMessages(t *testing.T) {
	c, admin := communityAdmin(t)
	alice, _ := forumUser(c, "alice")
	bob, bid := forumUser(c, "bobby")
	other, _ := forumUser(c, "outsider")
	var ids []int64
	for _, brand := range []string{"M4A ", "mp42"} {
		file := webtest.File{Field: "file", Name: "voice.m4a", Content: []byte("\x00\x00\x00\x14ftyp" + brand + "\x00\x00\x00\x00isom")}
		item := alice.Upload("/api/attachments", nil, file).AssertOK().JSON[struct {
			Data actions.ChatAttachment `json:"data"`
		}]().Data
		ids = append(ids, item.ID)
	}
	msg := alice.PostJSON(conversations, map[string]any{
		"user_id": publicUID(c, bid), "request_id": "voice", "attachment_ids": ids,
	}).AssertOK().AssertJSONPath("attachments.0.played", true).AssertJSONPath("attachments.0.mime", "audio/mp4").
		AssertJSONPath("attachments.1.mime", "audio/mp4").JSON[actions.ChatMessage]()
	for _, file := range msg.Attachments {
		path := fmt.Sprintf("/api/bbs/messages/%d/attachments/%d", msg.ID, file.ID)
		other.Get(path).AssertStatus(404)
		bob.Get(path).AssertOK().AssertHeader("Content-Type", "audio/mp4").AssertHeader("Cache-Control", "private, no-store")
	}
	dm := conversations + "/" + msg.ConversationCode
	play := fmt.Sprintf("/api/bbs/messages/%d/attachments/%d/played", msg.ID, msg.Attachments[0].ID)
	c.PutJSON(play, nil).AssertStatus(401)
	other.PutJSON(play, nil).AssertStatus(404)
	alice.PutJSON(play, nil).AssertStatus(204)
	bob.PutJSON(dm+"/read", map[string]int64{"last_read_id": msg.ID}).AssertOK()
	bob.GetJSON(dm+"/messages").AssertOK().AssertJSONPath("items.0.attachments.0.played", false)
	c.AssertDatabaseCount("bbs_message_plays", 0)
	broadcasts := broadcasttest.New(c)
	bob.PutJSON(play, nil).AssertStatus(204)
	bob.PutJSON(play, nil).AssertStatus(204)
	channel := broadcast.Presence("user." + publicUID(c, bid))
	broadcasts.AssertBroadcastedTimes[events.ForumChanged](1)
	broadcasts.AssertBroadcasted(func(e events.ForumChanged, b broadcasttest.Broadcast) bool {
		return e.Name == "bbs.message.changed" && e.ID == msg.ID && len(b.Channels) == 1 && b.Channels[0] == channel
	})
	c.AssertDatabaseCount("bbs_message_plays", 1)
	bob.GetJSON(dm+"/messages").AssertOK().AssertJSONPath("items.0.attachments.0.played", true).AssertJSONPath("items.0.attachments.1.played", false)
	bob.GetJSON(conversations).AssertOK().AssertJSONPath("items.1.last_message.attachments.0.played", true)

	const lobby = conversations + "/lobby/messages"
	post := alice.PostJSON(lobby, map[string]any{"request_id": "lobby", "attachment_ids": ids[:1]}).AssertOK().JSON[actions.ChatMessage]()
	bob.GetJSON(lobby).AssertOK().AssertJSONPath("items.0.attachments.0.played", false)
	bob.PutJSON(fmt.Sprintf("/api/bbs/messages/%d/attachments/%d/played", post.ID, msg.Attachments[0].ID), nil).AssertStatus(404)
	public := fmt.Sprintf("/api/bbs/messages/%d/attachments/%d/played", post.ID, post.Attachments[0].ID)
	back := fmt.Sprintf("%s/messages/%d", community, post.ID)
	admin.PatchJSON(back+"/hide", map[string]int{"value": 1}).AssertOK()
	bob.PutJSON(public, nil).AssertStatus(404)
	admin.PatchJSON(back+"/hide", map[string]int{"value": 0}).AssertOK()
	bob.PutJSON(public, nil).AssertStatus(204)
	bob.GetJSON(lobby).AssertOK().AssertJSONPath("items.0.attachments.0.played", true)
	other.GetJSON(lobby).AssertOK().AssertJSONPath("items.0.attachments.0.played", false)
	c.AssertDatabaseCount("bbs_message_plays", 2)
	admin.DeleteJSON(back).AssertOK()
	c.AssertDatabaseCount("bbs_message_plays", 1)
	alice.DeleteJSON(fmt.Sprintf("/api/bbs/messages/%d", msg.ID)).AssertStatus(204)
	bob.PutJSON(play, nil).AssertStatus(404)
	bob.Get(strings.TrimSuffix(play, "/played")).AssertStatus(404)
	c.AssertDatabaseCount("bbs_message_plays", 0)
}

func TestForumMessageCursors(t *testing.T) {
	c := tests.New(t)
	a, uid := forumUser(c, "alice")
	lobbyID, err := db.Table("bbs_conversations").WhereEq("code", "lobby").Value[int64](c.Context(), "id")
	if err != nil {
		t.Fatal(err)
	}
	var rows []db.Values
	for i := 1; i <= 64; i++ {
		rows = append(rows, db.Values{"id": i, "sender_id": uid, "conversation_id": lobbyID, "request_id": fmt.Sprint(i), "content": "测试", "attachment_ids": db.NewJSON([]int64{}), "created_at": 1, "is_quote": false})
	}
	if err := db.Table("bbs_messages").Insert(c.Context(), rows...); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("bbs_conversations").WhereEq("id", lobbyID).Update(c.Context(), db.Values{"last_message_id": 64}); err != nil {
		t.Fatal(err)
	}
	lobby := conversations + "/lobby/messages"
	a.GetJSON(lobby).AssertOK().AssertJSONCount("items", 30).AssertJSONPath("items.0.id", 35).AssertJSONPath("has_more_after", false)
	a.GetJSON(lobby+"?before_id=35").AssertOK().AssertJSONPath("items.0.id", 5).AssertJSONPath("items.29.id", 34)
	a.GetJSON(lobby+"?after_id=0").AssertOK().AssertJSONPath("items.0.id", 1).AssertJSONPath("items.0.conversation_id", "lobby").AssertJSONPath("has_more_after", true)
	a.GetJSON(lobby+"?before_id=31").AssertOK().AssertJSONCount("items", 30).AssertJSONPath("has_more_before", false).AssertJSONPath("has_more_after", true)
	a.GetJSON(lobby+"?after_id=63").AssertOK().AssertJSONCount("items", 1).AssertJSONPath("has_more_before", true).AssertJSONPath("has_more_after", false)
	a.GetJSON(lobby+"?around_id=1").AssertOK().AssertJSONPath("has_more_before", false).AssertJSONPath("items.0.id", 1)
	a.GetJSON(lobby + "?around_id=65").AssertStatus(404)
	a.GetJSON(lobby+"?around_id=32").AssertOK().AssertJSONPath("items.15.id", 32).AssertJSONPath("has_more_after", true).AssertJSONPath("has_more_before", true)
}

func TestForumChannelAuthorization(t *testing.T) {
	c := tests.New(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb", "REVERB_APP_ID": "test", "REVERB_APP_KEY": "key", "REVERB_APP_SECRET": "secret",
	}))
	user, uid := forumUser(c, "alice")
	other, _ := forumUser(c, "bobby")
	const path = "/api/broadcasting/auth"
	body := map[string]string{"socket_id": "1.2", "channel_name": "presence-user." + publicUID(c, uid)}
	c.PostJSON(path, body).AssertStatus(401)
	other.PostJSON(path, body).AssertStatus(403)
	user.PostJSON(path, body).AssertOK().AssertSee("channel_data").AssertDontSee(fmt.Sprintf("user-%d-", uid))
	for _, name := range []string{fmt.Sprintf("presence-user.%d", uid), "presence-user.9999999", "presence-admin.1", "private-bbs.other"} {
		body["channel_name"] = name
		user.PostJSON(path, body).AssertStatus(403)
	}
	body["channel_name"] = "private-bbs.lobby"
	user.PostJSON(path, body).AssertOK().AssertSee("auth").AssertJSONMissingPath("channel_data")
	if err := services.SaveGroup(c.Context(), "bbs", db.NewJSON(map[string]bool{"lobby": false})); err != nil {
		t.Fatal(err)
	}
	user.PostJSON(path, body).AssertStatus(403)
}

func TestLobbyMessageModeration(t *testing.T) {
	c, admin := communityAdmin(t)
	alice, aid := forumUser(c, "alice")
	mod, uid := forumUser(c, "bobby")
	const lobby = conversations + "/lobby/messages"
	message := alice.PostJSON(lobby, map[string]string{"request_id": "lobby", "content": "old"}).AssertOK().JSON[actions.ChatMessage]()
	quote := mod.PostJSON(lobby, map[string]any{"request_id": "response", "content": "reply", "reply_to_id": message.ID, "is_quote": true}).AssertOK().JSON[actions.ChatMessage]()
	private := alice.PostJSON(conversations, map[string]any{"user_id": publicUID(c, uid), "content": "private", "request_id": "dm"}).AssertOK().JSON[actions.ChatMessage]()
	path := fmt.Sprintf("/api/bbs/lobby/messages/%d", message.ID)
	back := fmt.Sprintf("%s/messages/%d", community, message.ID)
	user := fmt.Sprintf("%s/users/%d", community, uid)
	edit := map[string]string{"content": "  updated @bobby  "}
	on, off := map[string]int{"value": 1}, map[string]int{"value": 0}
	c.PatchJSON(path, edit).AssertStatus(401)
	mod.PatchJSON(path, edit).AssertStatus(403)
	alice.DeleteJSON(path).AssertStatus(403)
	admin.PatchJSON(user+"/moderate", on).AssertOK()
	c.Travel(121 * time.Second)
	for _, item := range []struct {
		client *laraveltest.Client
		path   string
	}{
		{admin, fmt.Sprintf("%s/messages/%d", community, private.ID)},
		{mod, fmt.Sprintf("/api/bbs/lobby/messages/%d", private.ID)},
	} {
		item.client.PatchJSON(item.path, edit).AssertStatus(404)
		item.client.DeleteJSON(item.path).AssertStatus(404)
	}
	mod.PatchJSON(path, map[string]string{"content": "  "}).AssertStatus(422)
	admin.PatchJSON(back, map[string]string{"content": strings.Repeat("字", 1001)}).AssertStatus(422)
	admin.PatchJSON(back+"/hide", on).AssertOK()
	mod.PatchJSON(path, edit).AssertStatus(404)
	admin.PatchJSON(back, map[string]string{"content": "corrected"}).AssertOK()
	admin.PatchJSON(back+"/hide", off).AssertOK()
	alice.GetJSON(lobby).AssertOK().AssertJSONPath("items.0.content", "corrected")
	admin.PatchJSON(community+"/lobby", off).AssertOK()
	mod.DeleteJSON(path).AssertStatus(404)
	admin.PatchJSON(community+"/lobby", on).AssertOK()
	admin.PatchJSON(user+"/mute", map[string]int64{"value": c.Now().Add(time.Hour).Unix()}).AssertOK()
	mod.DeleteJSON(path).AssertStatus(403)
	admin.PatchJSON(user+"/mute", off).AssertOK()
	mod.PatchJSON(path, edit).AssertStatus(204)
	alice.GetJSON(lobby).AssertOK().AssertJSONPath("items.0.content", "updated @bobby").AssertJSONPath("items.0.sender.unique_id", publicUID(c, aid)).AssertJSONPath("items.1.quote.content", "updated @bobby")
	mod.GetJSON("/api/bbs/unread").AssertOK().AssertJSONPath("notifications", 0)
	mod.DeleteJSON(path).AssertStatus(204)
	alice.GetJSON(lobby).AssertOK().AssertJSONPath("items.0.content", "").AssertJSONPath("items.1.quote.content", "")
	admin.PatchJSON(back, edit).AssertStatus(404)
	admin.DeleteJSON(fmt.Sprintf("%s/messages/%d", community, quote.ID), map[string]string{"reason": "cleanup"}).AssertOK()
	admin.GetJSON(community+"/messages").AssertOK().AssertJSONPath("data.total", 0)
	alice.GetJSON("/api/bbs/unread").AssertOK().AssertJSONPath("notifications", 0)
	alice.GetJSON(conversations + "/" + private.ConversationCode + "/messages").AssertOK().AssertSee("private")
}
