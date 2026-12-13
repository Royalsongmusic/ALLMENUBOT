package modules

import (
	"testing"

	"github.com/amarnathcjd/gogram/telegram"
)

func TestBotAddedNilBotInfoSafe(t *testing.T) {
	orig := BotInfo
	BotInfo = nil
	defer func() { BotInfo = orig }()

	// Must not panic when BotInfo is nil
	err := botAddded(&telegram.ParticipantUpdate{})
	if err != telegram.EndGroup {
		t.Fatalf("expected telegram.EndGroup, got %v", err)
	}
}

func TestDeleteEditedMessageNilSenderSafe(t *testing.T) {
	// Must not panic when m.Sender is nil (e.g., channel-edited message)
	m := &telegram.NewMessage{
		Message: &telegram.MessageObj{},
		Channel: &telegram.Channel{ID: 123, Megagroup: true},
	}
	if err := deleteEditedMessage(m); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestHandleChatbotReplyFastGuards(t *testing.T) {
	// Private chat or non-reply or bot sender must return immediately without panic/DB
	mBot := &telegram.NewMessage{
		Sender:  &telegram.UserObj{ID: 1, Bot: true},
		Message: &telegram.MessageObj{Message: "hello"},
	}
	if err := handleChatbotReply(mBot); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestCommandSetContainsCoreCommands(t *testing.T) {
	for _, cmd := range []string{"/start", "/help", "/chatbot", "/nsfw", "/cleanblue"} {
		if _, ok := commandSet[cmd]; !ok {
			t.Errorf("expected %s in commandSet", cmd)
		}
	}
}
