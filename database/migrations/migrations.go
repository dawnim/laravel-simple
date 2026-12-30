package migrations

import (
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/queue"
	"go.laravel.com/session"
)

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: session.CreateTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: cache.CreateTables},
	{Name: "0001_01_01_000003_create_jobs_table", Run: queue.CreateTables},
	{Name: "2026_12_25_010000_create_user_tokens_table", Run: createUserTokensTable},
	{Name: "2026_12_26_000010_create_bbs_boards_table", Run: createBbsBoardsTable},
	{Name: "2026_12_26_000011_create_bbs_topics_table", Run: createBbsTopicsTable},
	{Name: "2026_12_26_000012_create_bbs_posts_table", Run: createBbsPostsTable},
	{Name: "2026_12_26_000013_create_bbs_replies_table", Run: createBbsRepliesTable},
	{Name: "2026_12_26_000014_create_bbs_topic_users_table", Run: createBbsTopicUsersTable},
	{Name: "2026_12_26_000015_create_bbs_notifications_table", Run: createBbsNotificationsTable},
	{Name: "2026_12_26_000016_create_bbs_conversations_table", Run: createBbsConversationsTable},
	{Name: "2026_12_26_000017_create_bbs_conversation_users_table", Run: createBbsConversationUsersTable},
	{Name: "2026_12_26_000018_create_bbs_messages_table", Run: createBbsMessagesTable},
	{Name: "2026_12_28_000001_create_bills_table", Run: createBillsTable},
	{Name: "2026_12_28_000002_create_bbs_announcements_table", Run: createBbsAnnouncementsTable},
}
