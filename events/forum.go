package events

import (
	"fmt"

	"go.laravel.com/broadcast"
)

// Only opaque change hints leave the HTTP authorization boundary.
type ForumChanged struct {
	Name  string  `json:"-"`
	ID    int64   `json:"id"`
	Users []int64 `json:"-"`
}

func (e ForumChanged) BroadcastAs() string { return e.Name }
func (e ForumChanged) BroadcastOn() []broadcast.Channel {
	switch e.Name {
	case "bbs.lobby.changed":
		return []broadcast.Channel{broadcast.Private("bbs.lobby")}
	case "bbs.topic.changed", "bbs.boards.changed", "bbs.lobby.toggled":
		return []broadcast.Channel{broadcast.Private("bbs.community")}
	}
	channels := make([]broadcast.Channel, 0, len(e.Users))
	for _, id := range e.Users {
		channels = append(channels, broadcast.Presence(fmt.Sprintf("user.%d", id)))
	}
	return channels
}
