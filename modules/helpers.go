package modules

import (
	"fmt"
	"html"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/amarnathcjd/gogram/telegram"

	"main/config"
	"main/config/helpers"
	"main/database"
)

// RegisterCmd registers a command pattern into the deferred handler list and commandSet.
func RegisterCmd(names []string, pattern string, fn any, filters ...telegram.Filter) {
	if commandSet == nil {
		commandSet = make(map[string]struct{})
	}
	handler = append(handler, DeferredHandler{
		Pattern: pattern,
		Handler: fn,
		Filters: filters,
	})
	for _, n := range names {
		if !strings.HasPrefix(n, "/") {
			n = "/" + n
		}
		commandSet[n] = struct{}{}
	}
}

// RegisterHandler registers a non-command event/callback/message handler into the deferred handler list.
func RegisterHandler(pattern string, fn any, filters ...telegram.Filter) {
	handler = append(handler, DeferredHandler{
		Pattern: pattern,
		Handler: fn,
		Filters: filters,
	})
}

// IsOwnerOrSudo returns true if userID is a bot owner or has sudo role.
func IsOwnerOrSudo(userID int64) bool {
	if slices.Contains(config.OwnerId, userID) {
		return true
	}
	return database.GetElevatedRole(userID) == "sudo"
}

// IsSupportOrAbove returns true if userID is owner, sudo, or support.
func IsSupportOrAbove(userID int64) bool {
	if IsOwnerOrSudo(userID) {
		return true
	}
	return database.GetElevatedRole(userID) == "support"
}

// IsElevatedAny returns true if userID is owner, sudo, support, tiger, or whitelist.
func IsElevatedAny(userID int64) bool {
	if slices.Contains(config.OwnerId, userID) {
		return true
	}
	return database.GetElevatedRole(userID) != ""
}

// IsUserProtected returns true if the user cannot be banned/muted/warned (admin, approved, or elevated).
func IsUserProtected(c *telegram.Client, chatID, userID int64) bool {
	if IsElevatedAny(userID) {
		return true
	}
	if isAdm, err := helpers.IsChatAdmin(c, chatID, userID); err == nil && isAdm {
		return true
	}
	return database.IsUserApproved(chatID, userID)
}

// MentionUser returns an HTML-escaped mention link for a user.
func MentionUser(u *telegram.UserObj, fallbackID int64) string {
	if u == nil {
		return fmt.Sprintf("<a href=\"tg://user?id=%d\">User %d</a>", fallbackID, fallbackID)
	}
	name := strings.TrimSpace(u.FirstName + " " + u.LastName)
	if name == "" {
		if u.Username != "" {
			name = "@" + u.Username
		} else {
			name = strconv.FormatInt(u.ID, 10)
		}
	}
	return fmt.Sprintf("<a href=\"tg://user?id=%d\">%s</a>", u.ID, html.EscapeString(name))
}

// ExtractUserAndReason extracts target user ID, optional UserObj, and remaining reason string from a command message.
func ExtractUserAndReason(m *telegram.NewMessage) (int64, *telegram.UserObj, string) {
	args := strings.Fields(m.Text())

	if m.IsReply() {
		reply, err := m.GetReplyMessage()
		if err == nil && reply != nil && reply.Sender != nil {
			reason := ""
			if len(args) > 1 {
				reason = strings.TrimSpace(strings.Join(args[1:], " "))
			}
			return reply.Sender.ID, reply.Sender, reason
		}
	}

	if len(args) < 2 {
		return 0, nil, ""
	}

	target := args[1]
	reason := ""
	if len(args) > 2 {
		reason = strings.TrimSpace(strings.Join(args[2:], " "))
	}

	if id, err := strconv.ParseInt(target, 10, 64); err == nil {
		u, err := m.Client.GetUser(id)
		if err == nil && u != nil {
			return u.ID, u, reason
		}
		return id, nil, reason
	}

	uname := strings.TrimPrefix(target, "@")
	if uname != "" {
		resolved, err := m.Client.ResolveUsername(uname)
		if err == nil {
			if u, ok := resolved.(*telegram.UserObj); ok && u != nil {
				return u.ID, u, reason
			}
		}
	}

	return 0, nil, ""
}

// ParseDuration parses strings like "10m", "2h", "3d", "1w" into time.Duration.
func ParseDuration(s string) (time.Duration, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if len(s) < 2 {
		return 0, false
	}
	unit := s[len(s)-1]
	val, err := strconv.Atoi(s[:len(s)-1])
	if err != nil || val <= 0 {
		return 0, false
	}
	switch unit {
	case 'm':
		return time.Duration(val) * time.Minute, true
	case 'h':
		return time.Duration(val) * time.Hour, true
	case 'd':
		return time.Duration(val) * 24 * time.Hour, true
	case 'w':
		return time.Duration(val) * 7 * 24 * time.Hour, true
	default:
		return 0, false
	}
}

// RequireGroupAdmin checks that the message is in a supergroup and sender is an admin (or owner/sudo).
// Returns false and sends an error message if not.
func RequireGroupAdmin(m *telegram.NewMessage) bool {
	if !IsValidSupergroup(m) {
		return false
	}
	if IsOwnerOrSudo(m.SenderID()) {
		return true
	}
	isAdmin, err := helpers.IsChatAdmin(m.Client, m.ChatID(), m.SenderID())
	if err != nil || !isAdmin {
		m.Respond("❌ Access denied: Only group admins can use this command.")
		return false
	}
	return true
}

// ResolveEffectiveChatID returns the chat ID to operate on: either the group itself or a connected chat in PM.
func ResolveEffectiveChatID(m *telegram.NewMessage) (int64, bool) {
	if !m.IsPrivate() {
		if !IsValidSupergroup(m) {
			return 0, false
		}
		return m.ChatID(), true
	}
	chatID, ok := database.GetConnection(m.SenderID())
	if !ok {
		m.Respond("⚠️ Use this in a group, or connect to a group first with <code>/connect &lt;chat_id&gt;</code>.")
		return 0, false
	}
	return chatID, true
}

// CheckCmdDisabled checks if a command is disabled in the current group for non-admins.
func CheckCmdDisabled(m *telegram.NewMessage, cmd string) bool {
	if m.IsPrivate() {
		return false
	}
	if !database.IsCmdDisabledDB(m.ChatID(), cmd) {
		return false
	}
	if IsOwnerOrSudo(m.SenderID()) {
		return false
	}
	if isAdm, err := helpers.IsChatAdmin(m.Client, m.ChatID(), m.SenderID()); err == nil && isAdm {
		return false
	}
	return true
}

// SendChatLog sends an HTML log message to the chat's configured log channel, if any.
func SendChatLog(c *telegram.Client, chatID int64, text string) {
	if logID, ok := database.GetLogChannel(chatID); ok {
		_, _ = c.SendMessage(logID, text)
	}
}

// FormatDurationHuman formats a duration nicely (e.g. "2h 15m 10s").
func FormatDurationHuman(d time.Duration) string {
	d = d.Round(time.Second)
	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	mins := int(d.Minutes()) % 60
	secs := int(d.Seconds()) % 60
	var parts []string
	if days > 0 {
		parts = append(parts, fmt.Sprintf("%dd", days))
	}
	if hours > 0 {
		parts = append(parts, fmt.Sprintf("%dh", hours))
	}
	if mins > 0 {
		parts = append(parts, fmt.Sprintf("%dm", mins))
	}
	if secs > 0 || len(parts) == 0 {
		parts = append(parts, fmt.Sprintf("%ds", secs))
	}
	return strings.Join(parts, " ")
}
