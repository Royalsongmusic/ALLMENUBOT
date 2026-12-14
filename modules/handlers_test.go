package modules

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/amarnathcjd/gogram/telegram"

	"main/config"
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

func TestChatbotLanguagesCompleteAndLocalized(t *testing.T) {
	if len(chatbotLanguages) < 10 {
		t.Fatalf("expected at least 10 chatbot languages, got %d", len(chatbotLanguages))
	}
	for _, opt := range chatbotLanguages {
		if cb := "chatbot_lang:" + opt.Code; len(cb) > 64 {
			t.Errorf("callback data too long for %s: %d", opt.Code, len(cb))
		}
		if replies, ok := chatbotRepliesByLang[opt.Code]; !ok || len(replies) == 0 {
			t.Errorf("missing localized replies for language %q", opt.Code)
		}
		if got := pickChatbotReply(opt.Code); got == "" {
			t.Errorf("empty reply for language %q", opt.Code)
		}
	}
	if got := pickChatbotReply("unknown_lang"); got == "" {
		t.Errorf("expected fallback English reply for unknown language")
	}
	kb := buildChatbotLangKeyboard("hi")
	if kb == nil || len(kb.Rows) == 0 {
		t.Fatalf("expected non-empty chatbot language keyboard")
	}
}

func TestHelpNavStatePreservesPages(t *testing.T) {
	setHelpNavState(1001, 2002, helpNavState{helpPage: 2, allCmdsPage: 3, backData: "close"})
	st := getHelpNavState(1001, 2002)
	if st.helpPage != 2 || st.allCmdsPage != 3 || st.backData != "close" {
		t.Fatalf("unexpected helpNavState: %+v", st)
	}
	def := getHelpNavState(9999, 8888)
	if def.helpPage != 0 || def.allCmdsPage != 0 || def.backData != "start_callback" {
		t.Fatalf("unexpected default helpNavState: %+v", def)
	}
}

func TestFetchChatbotAPIReply(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("expected Bearer test-key, got %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"Main theek hoon bhai!"}}]}`))
	}))
	defer srv.Close()

	origURL, origKey := config.ChatbotApiUrl, config.ChatbotApiKey
	config.ChatbotApiUrl = srv.URL
	config.ChatbotApiKey = "test-key"
	defer func() {
		config.ChatbotApiUrl = origURL
		config.ChatbotApiKey = origKey
	}()

	got, err := fetchChatbotAPIReply("kaise ho?", "hinglish", srv.Client())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "Main theek hoon bhai!" {
		t.Fatalf("unexpected reply: %q", got)
	}

	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer errSrv.Close()
	config.ChatbotApiUrl = errSrv.URL
	if _, err := fetchChatbotAPIReply("hi", "en", errSrv.Client()); err == nil || !strings.Contains(err.Error(), "502") {
		t.Fatalf("expected 502 error, got %v", err)
	}
}
