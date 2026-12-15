package modules

import (
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/amarnathcjd/gogram/telegram"

	"main/config/helpers"
)

func handleNeedPerm(e error, m *telegram.NewMessage) bool {
	if e == nil {
		return false
	} else if strings.Contains(e.Error(), "MESSAGE_DELETE_FORBIDDEN") {
		m.Respond("I need 'Delete Message' Permission to work properly")
		return true
	}
	return false
}

func IsSupergroup(m *telegram.NewMessage) bool {
	return m.ChatType() == telegram.EntityChat && m.Channel != nil
}

func IsBasicGroup(m *telegram.NewMessage) bool {
	return m.ChatType() == telegram.EntityChat && m.Channel == nil
}

func IsAnonymousAdmin(m *telegram.NewMessage) bool {
	if m == nil || m.Message == nil {
		return false
	}
	if m.Message.FromID == nil {
		return true
	}
	if _, isChannel := m.Message.FromID.(*telegram.PeerChannel); isChannel {
		return true
	}
	return false
}

func IsValidSupergroup(m *telegram.NewMessage) bool {
	if !IsSupergroup(m) {
		m.Delete()
		m.Respond("⚠️ This command is only usable in supergroups!")
		return false
	}
	if _, isChannel := m.Message.FromID.(*telegram.PeerChannel); isChannel {
		return false
	}
	if IsAnonymousAdmin(m) {
		m.Delete()
		m.Respond("🚫 You are an anonymous admin. You can't use this command.")
		return false
	}
	return true
}

// linkedChannelCache prevents a ChannelsGetFullChannel request for every
// anonymous-admin message. Successful lookups are cached for 10 minutes;
// failed lookups are cooled down, respecting Telegram FLOOD_WAIT seconds.
type linkedChannelCacheEntry struct {
	linkedChatID int64
	expiresAt    time.Time
	lastErrorLog time.Time
}

var linkedChannelCache = struct {
	sync.Mutex
	entries map[int64]linkedChannelCacheEntry
}{entries: make(map[int64]linkedChannelCacheEntry)}

func cachedLinkedChannelID(chatID int64) (int64, bool, bool) {
	linkedChannelCache.Lock()
	defer linkedChannelCache.Unlock()
	e, ok := linkedChannelCache.entries[chatID]
	if !ok {
		return 0, false, false
	}
	if time.Now().After(e.expiresAt) {
		delete(linkedChannelCache.entries, chatID)
		return 0, false, false
	}
	return e.linkedChatID, true, e.linkedChatID == -1
}

func cacheLinkedChannel(chatID, linkedID int64, ttl time.Duration) {
	linkedChannelCache.Lock()
	linkedChannelCache.entries[chatID] = linkedChannelCacheEntry{
		linkedChatID: linkedID,
		expiresAt:    time.Now().Add(ttl),
	}
	linkedChannelCache.Unlock()
}

func floodWaitCooldown(err error) time.Duration {
	msg := err.Error()
	// Gogram commonly formats this as: "A wait of 26 seconds is required".
	const marker = "A wait of "
	if i := strings.Index(msg, marker); i >= 0 {
		rest := msg[i+len(marker):]
		if j := strings.Index(rest, " seconds"); j >= 0 {
			if seconds, parseErr := strconv.Atoi(strings.TrimSpace(rest[:j])); parseErr == nil && seconds > 0 {
				return time.Duration(seconds+2) * time.Second
			}
		}
	}
	return 60 * time.Second
}

func ShouldIgnoreGroupAnonymous(m *telegram.NewMessage) bool {
	if !IsAnonymousAdmin(m) {
		return false
	}

	if m.SenderID() == m.ChatID() || m.SenderID() == 0 {
		return true
	}

	chatID := m.ChatID()
	if linkedID, found, coolingDown := cachedLinkedChannelID(chatID); found {
		return !coolingDown && m.SenderID() == linkedID
	}

	fullChat, err := helpers.GetFullChannel(m.Client, chatID)
	if err != nil {
		// Store a negative cache entry so every incoming message does not
		// repeat the same failing Telegram API call.
		cacheLinkedChannel(chatID, -1, floodWaitCooldown(err))
		L(m, "Modules -> groupOnly -> GetFullChannel", err)
		return false
	}

	cacheLinkedChannel(chatID, fullChat.LinkedChatID, 10*time.Minute)
	return m.SenderID() == fullChat.LinkedChatID
}
