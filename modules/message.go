package modules

import (
        "errors"
        "strings"

        "github.com/amarnathcjd/gogram/telegram"

        "main/database"
)

func OnMessageFnc(m *telegram.NewMessage) error {
        go func() {
                if m.IsPrivate() {
                        database.AddServedUser(m.ChatID())
                } else {
                        database.AddServedChat(m.ChatID())
                }
        }()

        cmd := strings.ToLower(m.GetCommand())
        if idx := strings.Index(cmd, "@"); idx != -1 {
                cmd = cmd[:idx]
        }
        if _, ok := commandSet[cmd]; ok {
                return nil
        }

        // All message handlers
        handlers := []func(*telegram.NewMessage) error{
                // Guardian core message handlers
                handleBluetextCleaner,
                handleSecurityExtras,
                handleNSFWMedia,
                handleAFKMessage,
                handleAntiFlood,
                handleChatLocks,
                handleBlacklistMessage,
                handleBlacklistSticker,
                handleAtAdminReport,

                // Existing handlers
                handleHashtags,         // Hashtag blocking
                handlePromoMessages,    // Promo message blocking
                handleForwardedMessage, // Forward blocking

                deleteLongMessage,
                deleteLinkMessage,
                DeleteAbuseHandle,
                handlePhoneNumber,   // Phone number blocking
                handleMediaDelete,   // Media auto-delete
                handleMsgAutoDelete, // Message auto-delete

                // NEW HANDLERS
                deleteUserMsgIfBio,

                // Non-blocking triggers
                handleChatStatInc,
                handleHashNoteTrigger,
                handleChatFilters,
                handleKarmaMessage,
                handleSedMessage,
        }

        for _, handler := range handlers {
                if err := handler(m); err != nil {
                        if errors.Is(err, telegram.EndGroup) || telegram.MatchError(err, "You can't delete one of the messages you tried to delete, most likely because it is a service message") {
                                return telegram.EndGroup
                        }
                        return L(m, "Modules -> message -> Handler", err)
                }
        }

        if txt := strings.TrimSpace(m.Text()); txt != "" && !strings.HasPrefix(txt, "/") {
                go func(msg *telegram.NewMessage) {
                        _ = handleChatbotReply(msg)
                }(m)
        }

        return nil
}
