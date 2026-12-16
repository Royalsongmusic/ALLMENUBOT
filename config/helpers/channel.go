package helpers

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/amarnathcjd/gogram/telegram"
)

type fullChannelCacheEntry struct {
	value   *telegram.ChannelFull
	err     error
	expires time.Time
}

var fullChannelCache = struct {
	sync.Mutex
	entries map[int64]fullChannelCacheEntry
}{entries: make(map[int64]fullChannelCacheEntry)}

func GetFullChannel(c *telegram.Client, chatId any) (*telegram.ChannelFull, error) {
	id, _ := chatId.(int64)
	if id != 0 {
		fullChannelCache.Lock()
		entry, ok := fullChannelCache.entries[id]
		if ok && time.Now().Before(entry.expires) {
			fullChannelCache.Unlock()
			return entry.value, entry.err
		}
		fullChannelCache.Unlock()
	}
	resolvedPeer, err := c.ResolvePeer(chatId)
	if err != nil {
		cacheFullChannelResult(id, nil, err)
		return nil, err
	}

	inPeer, ok := resolvedPeer.(*telegram.InputPeerChannel)
	if !ok {
		return nil, fmt.Errorf("chatId is not a channel")
	}

	fullChatRaw, err := c.ChannelsGetFullChannel(&telegram.InputChannelObj{
		ChannelID:  inPeer.ChannelID,
		AccessHash: inPeer.AccessHash,
	})
	if err != nil {
		cacheFullChannelResult(id, nil, err)
		return nil, err
	}

	if fullChatRaw == nil {
		return nil, fmt.Errorf("fullChatRaw is nil")
	}

	fullChat, ok := fullChatRaw.FullChat.(*telegram.ChannelFull)
	if !ok {
		return nil, fmt.Errorf("fullChatRaw.FullChat is not a ChannelFull")
	}

	cacheFullChannelResult(id, fullChat, nil)
	return fullChat, nil
}

func cacheFullChannelResult(id int64, value *telegram.ChannelFull, err error) {
	if id == 0 {
		return
	}
	ttl := 10 * time.Minute
	if err != nil {
		// Respect Telegram FloodWait and avoid immediately repeating a failing lookup.
		ttl = 30 * time.Second
		if strings.Contains(strings.ToUpper(err.Error()), "FLOOD_WAIT") {
			ttl = 60 * time.Second
		}
	}
	fullChannelCache.Lock()
	fullChannelCache.entries[id] = fullChannelCacheEntry{value: value, err: err, expires: time.Now().Add(ttl)}
	fullChannelCache.Unlock()
}

// GetUser fetches a Telegram user by ID without using cache.
func GetUser(client *telegram.Client, userID int64) (*telegram.UserObj, error) {
	input := &telegram.InputUserObj{
		UserID:     userID,
		AccessHash: 0, // If you're sure you don't need access hash, keep 0
	}

	users, err := client.UsersGetUsers([]telegram.InputUser{input})
	if err != nil {
		return nil, err
	}
	if len(users) == 0 {
		return nil, fmt.Errorf("no user found with id '%d'", userID)
	}

	user, ok := users[0].(*telegram.UserObj)
	if !ok {
		return nil, fmt.Errorf("expected UserObj for id '%d', but got different type", userID)
	}

	return user, nil
}
