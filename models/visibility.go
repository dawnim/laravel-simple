package models

import "go.laravel.com/model"

func PublishedTopics() *model.Builder[Topic] {
	return model.Query[Topic]().WhereEq("status", 1).WhereNull("deleted_at")
}

func VisibleTopics() *model.Builder[Topic] {
	return PublishedTopics().WhereIn("board_id", model.Query[Board]().WhereEq("status", 1).Select("id"))
}

func VisibleReplies() *model.Builder[Reply] {
	return model.Query[Reply]().WhereEq("status", 1).WhereNull("deleted_at").WhereIn("topic_id", VisibleTopics().Select("id"))
}
