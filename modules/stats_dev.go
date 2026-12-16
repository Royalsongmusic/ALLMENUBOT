package modules

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/amarnathcjd/gogram/telegram"

	"main/config"
	"main/database"
)

func init() {
	AddHelp(
		"📊 Chat Stats & Dev",
		"statsdev_help",
		"<b>📊 Chat Stats & Extra Dev</b>\n\n"+
			"• <code>/chatstats</code> – Top active members in this chat\n"+
			"• <code>/mystats</code> – Your message count in this chat\n"+
			"• <code>/resetstats</code> – Reset chat message stats (Admin)\n"+
			"• <code>/leave [chat_id]</code> – Leave a group (Owner/Sudo)\n"+
			"• <code>/groups</code> – Total served groups & users (Owner/Sudo)",
	)

	RegisterCmd([]string{"chatstats"}, "command:chatstats", chatStatsCmd)
	RegisterCmd([]string{"mystats"}, "command:mystats", myStatsCmd)
	RegisterCmd([]string{"resetstats"}, "command:resetstats", resetStatsCmd)
	RegisterCmd([]string{"leave"}, "command:leave", leaveChatCmd)
	RegisterCmd([]string{"groups"}, "command:groups", groupsCountCmd)
}

func chatStatsCmd(m *telegram.NewMessage) error {
	if !IsValidSupergroup(m) || CheckCmdDisabled(m, "chatstats") {
		return telegram.EndGroup
	}
	top := database.GetTopChatStats(m.ChatID(), 10)
	if len(top) == 0 {
		m.Respond("ℹ️ No chat statistics recorded yet.")
		return telegram.EndGroup
	}
	var sb strings.Builder
	sb.WriteString("<b>📊 Top Active Members:</b>\n\n")
	for i, s := range top {
		u, _ := m.Client.GetUser(s.UserID)
		sb.WriteString(fmt.Sprintf("%d. %s — <b>%d</b> msgs\n", i+1, MentionUser(u, s.UserID), s.Messages))
	}
	m.Respond(sb.String())
	return telegram.EndGroup
}

func myStatsCmd(m *telegram.NewMessage) error {
	if !IsValidSupergroup(m) {
		return telegram.EndGroup
	}
	count := database.GetUserChatStat(m.ChatID(), m.SenderID())
	m.Respond(fmt.Sprintf("📊 %s, you have sent <b>%d</b> messages in this chat.", MentionUser(m.Sender, m.SenderID()), count))
	return telegram.EndGroup
}

func resetStatsCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	_ = database.ResetChatStats(m.ChatID())
	m.Respond("🗑️ Chat statistics have been reset.")
	return telegram.EndGroup
}

func leaveChatCmd(m *telegram.NewMessage) error {
	if !IsOwnerOrSudo(m.SenderID()) {
		return telegram.EndGroup
	}
	chatID := m.ChatID()
	if arg := strings.TrimSpace(m.Args()); arg != "" {
		if id, err := strconv.ParseInt(arg, 10, 64); err == nil {
			chatID = id
		}
	}
	_, _ = m.Client.SendMessage(chatID, "👋 Leaving this chat by developer request.")
	if err := m.Client.LeaveChannel(chatID); err != nil {
		m.Respond(fmt.Sprintf("❌ Failed to leave: <code>%s</code>", html.EscapeString(err.Error())))
		return telegram.EndGroup
	}
	if chatID != m.ChatID() {
		m.Respond(fmt.Sprintf("✅ Left chat <code>%d</code>.", chatID))
	}
	return telegram.EndGroup
}

func groupsCountCmd(m *telegram.NewMessage) error {
	if !IsOwnerOrSudo(m.SenderID()) {
		return telegram.EndGroup
	}
	chats, _ := database.GetServedChats()
	users, _ := database.GetServedUsers()
	m.Respond(fmt.Sprintf("🌐 <b>Bot Network</b>\n• Served Chats: <b>%d</b>\n• Served Users: <b>%d</b>", len(chats), len(users)))
	return telegram.EndGroup
}

func handleChatStatInc(m *telegram.NewMessage) error {
	if !m.IsPrivate() && m.Sender != nil && !m.Sender.Bot {
		go database.IncChatStat(m.ChatID(), m.SenderID())
	}
	return nil
}

var chatbotRepliesByLang = map[string][]string{
	"en": {
		"Meow! 😺 How's it going?",
		"Interesting... tell me more! 👀",
		"Haha, that's actually funny 😄",
		"I'm just a guardian cat keeping the chat safe 🐾",
		"Wait really?! No way! 🤯",
		"Agreed! 💯",
	},
	"hi": {
		"म्याऊं! 😺 क्या हाल है?",
		"अरे वाह, और बताओ! 👀",
		"हाहा, ये तो काफी मज़ेदार था 😄",
		"मैं तो बस इस ग्रुप का गार्डियन कैट हूँ 🐾",
		"सच में?! कमाल है! 🤯",
		"बिल्कुल सही कहा! 💯",
	},
	"hinglish": {
		"Meow! 😺 Kya haal hai bhai?",
		"Interesting... aur batao! 👀",
		"Haha, ye toh kaafi funny tha 😄",
		"Main bas group ki safety dekhne wala guardian cat hoon 🐾",
		"Sach me?! No way yaar! 🤯",
		"Bilkul sahi baat! 💯",
	},
	"ur": {
		"میاؤں! 😺 کیا حال ہے؟",
		"دلچسپ... مزید بتائیں! 👀",
		"ہاہا، یہ واقعی مزے کا تھا 😄",
		"میں بس اس چیٹ کی حفاظت کرنے والی بلی ہوں 🐾",
		"سچ میں؟! کمال ہے! 🤯",
		"بالکل صحیح! 💯",
	},
	"bn": {
		"ম্যাঁও! 😺 কেমন চলছে?",
		"বাহ, দারুণ তো! আরও বলো 👀",
		"হাহা, এটা বেশ মজার ছিল 😄",
		"আমি শুধু এই গ্রুপের গার্ডিয়ান বিড়াল 🐾",
		"সত্যি নাকি?! অবিশ্বাস্য! 🤯",
		"একদম ঠিক! 💯",
	},
	"pa": {
		"ਮਿਆਊਂ! 😺 ਕੀ ਹਾਲ ਏ?",
		"ਦਿਲਚਸਪ... ਹੋਰ ਦੱਸੋ! 👀",
		"ਹਾਹਾ, ਇਹ ਤਾਂ ਬੜਾ ਮਜ਼ੇਦਾਰ ਸੀ 😄",
		"ਮੈਂ ਤਾਂ ਬੱਸ ਗਰੁੱਪ ਦੀ ਰਾਖੀ ਕਰਨ ਵਾਲੀ ਬਿੱਲੀ ਹਾਂ 🐾",
		"ਸੱਚੀਂ?! ਕਮਾਲ ਐ! 🤯",
		"ਬਿਲਕੁਲ ਸਹੀ! 💯",
	},
	"ta": {
		"மியாவ்! 😺 எப்படி இருக்கீங்க?",
		"சுவாரஸ்யமா இருக்கு... இன்னும் சொல்லுங்க! 👀",
		"ஹாஹா, ரொம்ப காமெடியா இருக்கு 😄",
		"நான் இந்த குரூப்பை பாதுகாக்கும் பூனை 🐾",
		"நிஜமாவா?! நம்பவே முடியல! 🤯",
		"சரியா சொன்னீங்க! 💯",
	},
	"te": {
		"మ్యావ్! 😺 ఎలా ఉన్నారు?",
		"ఆసక్తికరంగా ఉంది... ఇంకా చెప్పండి! 👀",
		"హాహా, అది నిజంగా ఫన్నీగా ఉంది 😄",
		"నేను ఈ గ్రూప్‌ను కాపాడే గార్డియన్ పిల్లిని 🐾",
		"నిజంగానా?! నమ్మలేకపోతున్నా! 🤯",
		"నిజమే! 💯",
	},
	"es": {
		"¡Miau! 😺 ¿Cómo va todo?",
		"Interesante... ¡cuéntame más! 👀",
		"Jaja, eso fue muy gracioso 😄",
		"Solo soy un gato guardián cuidando el chat 🐾",
		"¿En serio?! ¡No puede ser! 🤯",
		"¡Totalmente de acuerdo! 💯",
	},
	"fr": {
		"Miaou ! 😺 Comment ça va ?",
		"Intéressant... dis-m'en plus ! 👀",
		"Haha, c'est vraiment drôle 😄",
		"Je suis juste un chat gardien qui veille sur le groupe 🐾",
		"Vraiment ?! Pas possible ! 🤯",
		"Tout à fait d'accord ! 💯",
	},
	"de": {
		"Miau! 😺 Wie läuft's?",
		"Interessant... erzähl mir mehr! 👀",
		"Haha, das ist echt lustig 😄",
		"Ich bin nur eine Wächterkatze, die den Chat schützt 🐾",
		"Echt jetzt?! Wahnsinn! 🤯",
		"Stimme voll zu! 💯",
	},
	"ar": {
		"مياو! 😺 كيف حالك؟",
		"مثير للاهتمام... أخبرني المزيد! 👀",
		"هاها، هذا مضحك حقاً 😄",
		"أنا مجرد قط حارس يحمي الدردشة 🐾",
		"حقاً؟! لا أصدق! 🤯",
		"أتفق تماماً! 💯",
	},
	"ru": {
		"Мяу! 😺 Как дела?",
		"Интересно... расскажи ещё! 👀",
		"Хаха, это реально смешно 😄",
		"Я просто кот-хранитель, слежу за порядком в чате 🐾",
		"Правда?! Не может быть! 🤯",
		"Согласен! 💯",
	},
	"id": {
		"Meow! 😺 Apa kabar?",
		"Menarik... cerita lagi dong! 👀",
		"Haha, itu lucu banget 😄",
		"Aku cuma kucing penjaga yang jagain grup ini 🐾",
		"Seriusan?! Masa sih! 🤯",
		"Setuju banget! 💯",
	},
	"ja": {
		"にゃー！😺 元気ですか？",
		"へぇ〜、もっと教えて！👀",
		"はは、それ面白いね 😄",
		"私はチャットを守るガード猫だよ 🐾",
		"マジで？！信じられない！🤯",
		"その通り！💯",
	},
	"ko": {
		"야옹! 😺 어떻게 지내요?",
		"흥미롭네요... 더 말해줘요! 👀",
		"하하, 진짜 웃기네요 😄",
		"전 그냥 채팅방을 지키는 수호 고양이예요 🐾",
		"진짜요?! 대박! 🤯",
		"완전 동의해요! 💯",
	},
}

func pickChatbotReply(lang string) string {
	replies, ok := chatbotRepliesByLang[lang]
	if !ok || len(replies) == 0 {
		replies = chatbotRepliesByLang["en"]
	}
	return replies[rand.Intn(len(replies))]
}

var chatbotHTTPClient = &http.Client{Timeout: 15 * time.Second}

type chatbotMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

const (
	chatbotMaxChats   = 1000
	chatbotMaxHistory = 8
)

var (
	chatbotHistMu    sync.Mutex
	chatbotHistories = make(map[int64][]chatbotMsg)
	chatbotHistOrder = make([]int64, 0, chatbotMaxChats)
	chatbotTriggers  = []string{
		"hi", "hello", "hey", "hii", "hiii", "heyy", "good morning", "good afternoon", "good evening", "good night",
		"how are you", "how r u", "kese ho", "kaise ho", "kaisa hai", "kaisi ho", "kya haal", "kya hal",
		"kya kar rahe", "kya kr rhe", "what are you doing", "sup", "wassup", "bye", "goodbye", "thank you", "thanks",
		"baby", "meow", "😂", "❤️",
	}
)

func appendChatbotHistory(chatID int64, role, content string) []chatbotMsg {
	chatbotHistMu.Lock()
	defer chatbotHistMu.Unlock()

	if _, exists := chatbotHistories[chatID]; !exists {
		if len(chatbotHistOrder) >= chatbotMaxChats {
			oldest := chatbotHistOrder[0]
			chatbotHistOrder = chatbotHistOrder[1:]
			delete(chatbotHistories, oldest)
		}
		chatbotHistOrder = append(chatbotHistOrder, chatID)
	}

	hist := append(chatbotHistories[chatID], chatbotMsg{Role: role, Content: content})
	if len(hist) > chatbotMaxHistory {
		hist = hist[len(hist)-chatbotMaxHistory:]
	}
	chatbotHistories[chatID] = hist

	out := make([]chatbotMsg, len(hist))
	copy(out, hist)
	return out
}

var chatbotLangInstructions = map[string]string{
	"en":       "English",
	"hi":       "Hindi (in Devanagari script)",
	"hinglish": "Hinglish (casual Hindi written in Roman/English script)",
	"ur":       "Urdu (in Urdu script)",
	"bn":       "Bengali",
	"pa":       "Punjabi",
	"ta":       "Tamil",
	"te":       "Telugu",
	"es":       "Spanish",
	"fr":       "French",
	"de":       "German",
	"ar":       "Arabic",
	"ru":       "Russian",
	"id":       "Indonesian",
	"ja":       "Japanese",
	"ko":       "Korean",
}

func chatbotLangInstruction(code string) string {
	if instr, ok := chatbotLangInstructions[code]; ok {
		return instr
	}
	return "Hinglish and English"
}

func extractChatbotReplyJSON(raw []byte) string {
	var parsed map[string]any
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return ""
	}
	for _, key := range []string{"response", "reply", "message"} {
		if val, ok := parsed[key]; ok {
			switch v := val.(type) {
			case string:
				if s := strings.TrimSpace(v); s != "" {
					return s
				}
			case map[string]any:
				if c, ok := v["content"].(string); ok {
					if s := strings.TrimSpace(c); s != "" {
						return s
					}
				}
			}
		}
	}
	if choices, ok := parsed["choices"].([]any); ok && len(choices) > 0 {
		if ch, ok := choices[0].(map[string]any); ok {
			if msg, ok := ch["message"].(map[string]any); ok {
				if c, ok := msg["content"].(string); ok {
					if s := strings.TrimSpace(c); s != "" {
						return s
					}
				}
			}
		}
	}
	return ""
}

func fetchChatbotAPIReplyWithHistory(userText, lang, userName, groupName string, history []chatbotMsg, client *http.Client) (string, error) {
	apiURL := strings.TrimSpace(config.ChatbotApiUrl)
	if apiURL == "" {
		apiURL = "https://chatbot.riteshyt.in/api/chat"
	}
	if client == nil {
		client = chatbotHTTPClient
	}
	if userName == "" {
		userName = "Friend"
	}
	if groupName == "" {
		groupName = "Private Chat"
	}

	sysPrompt := fmt.Sprintf(
		"You are a warm, witty, respectful group-chat companion. IMPORTANT: Reply ONLY in %s for every answer. Do not switch languages, even if the user writes in another language. Use the correct native script where applicable. User is %s. You are talking in: %s. Keep replies concise (1–3 short sentences), natural, and context-aware. Be playful but never rude, pushy, romantic, or misleading about being an AI assistant.",
		chatbotLangInstruction(lang),
		userName,
		groupName,
	)

	messagesPayload := make([]chatbotMsg, 0, len(history)+2)
	messagesPayload = append(messagesPayload, chatbotMsg{Role: "system", Content: sysPrompt})
	if len(history) > 0 {
		messagesPayload = append(messagesPayload, history...)
	} else {
		messagesPayload = append(messagesPayload, chatbotMsg{Role: "user", Content: userName + ": " + userText})
	}

	var histLines strings.Builder
	for _, h := range history {
		histLines.WriteString(fmt.Sprintf("[%s]: %s\n", h.Role, h.Content))
	}
	formattedPrompt := fmt.Sprintf("System: %s\n\nRecent Chat Context:\n%s\nUser: %s\nAssistant:", sysPrompt, histLines.String(), userText)

	payload := map[string]any{
		"messages": messagesPayload,
		"prompt":   formattedPrompt,
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	const maxRetries = 1
	var lastErr error
	for attempt := 0; attempt < maxRetries; attempt++ {
		req, err := http.NewRequest(http.MethodPost, apiURL, bytes.NewReader(bodyBytes))
		if err != nil {
			return "", err
		}
		req.Header.Set("Content-Type", "application/json")
		if key := strings.TrimSpace(config.ChatbotApiKey); key != "" {
			req.Header.Set("Authorization", "Bearer "+key)
		}

		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			if attempt < maxRetries-1 {
				continue
			}
			break
		}

		raw, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()
		if readErr != nil {
			lastErr = readErr
			continue
		}

		if resp.StatusCode == http.StatusOK {
			reply := extractChatbotReplyJSON(raw)
			if reply != "" && !strings.Contains(reply, "503") && !strings.Contains(reply, "系统通知") {
				return reply, nil
			}
			lastErr = fmt.Errorf("invalid or empty chatbot api response")
			if attempt < maxRetries-1 {
				continue
			}
		} else if resp.StatusCode == 429 || resp.StatusCode == 500 || resp.StatusCode == 502 || resp.StatusCode == 503 {
			lastErr = fmt.Errorf("chatbot api status %d", resp.StatusCode)
			if attempt < maxRetries-1 {
				continue
			}
		} else {
			return "", fmt.Errorf("chatbot api status %d", resp.StatusCode)
		}
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("chatbot api failed")
	}
	return "", lastErr
}

func fetchChatbotAPIReply(userText, lang string, client *http.Client) (string, error) {
	return fetchChatbotAPIReplyWithHistory(userText, lang, "Friend", "Group", nil, client)
}

// sendChatbotTyping sends Telegram's chat action and logs API failures so
// configuration/permission problems are visible in Heroku logs.
func sendChatbotTyping(chatID int64) bool {
	if strings.TrimSpace(config.Token) == "" || chatID == 0 {
		log.Printf("chatbot typing: missing bot token or chat id (chat_id=%d)", chatID)
		return false
	}
	form := url.Values{}
	form.Set("chat_id", strconv.FormatInt(chatID, 10))
	form.Set("action", "typing")
	req, err := http.NewRequest(http.MethodPost,
		"https://api.telegram.org/bot"+config.Token+"/sendChatAction", strings.NewReader(form.Encode()))
	if err != nil {
		log.Printf("chatbot typing: create request: %v", err)
		return false
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := (&http.Client{Timeout: 3 * time.Second}).Do(req)
	if err != nil {
		log.Printf("chatbot typing: Telegram API request failed: %v", err)
		return false
	}
	defer resp.Body.Close()
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if readErr != nil {
		log.Printf("chatbot typing: read Telegram response: %v", readErr)
		return false
	}
	if resp.StatusCode != http.StatusOK || !bytes.Contains(body, []byte(`"ok":true`)) {
		log.Printf("chatbot typing: Telegram API rejected request (HTTP %d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
		return false
	}
	return true
}

func startChatbotTyping(chatID int64) func() {
	// Send immediately before the potentially slow AI request, then refresh
	// every four seconds (Telegram typing status expires after a few seconds).
	// Do not keep retrying a rejected chat_id; that only creates noisy logs.
	if !sendChatbotTyping(chatID) {
		return func() {}
	}
	stop := make(chan struct{})
	go func() {
		ticker := time.NewTicker(4 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				if !sendChatbotTyping(chatID) {
					return
				}
			case <-stop:
				return
			}
		}
	}()
	return func() { close(stop) }
}

func handleChatbotReply(m *telegram.NewMessage) error {
	text := strings.TrimSpace(m.Text())
	if text == "" || strings.HasPrefix(text, "/") {
		return nil
	}
	if m.Sender != nil && m.Sender.Bot {
		return nil
	}

	var lang string
	if !m.IsPrivate() {
		ext := database.GetGroupExtras(m.ChatID())
		if !ext.Chatbot {
			return nil
		}
		lang = strings.TrimSpace(ext.ChatbotLang)
		if lang == "" {
			lang = "en"
		}

		textLower := strings.ToLower(strings.TrimSpace(text))
		isTrigger := false
		for _, t := range chatbotTriggers {
			// Match complete words/phrases so "this" does not accidentally trigger on "hi".
			if textLower == t || strings.HasPrefix(textLower, t+" ") || strings.Contains(textLower, " "+t+" ") || strings.HasSuffix(textLower, " "+t) || strings.HasPrefix(textLower, t+",") || strings.HasPrefix(textLower, t+"!") || strings.HasPrefix(textLower, t+"?") {
				isTrigger = true
				break
			}
		}

		isMentioned := false
		if BotInfo != nil && BotInfo.Username != "" {
			mention := "@" + strings.ToLower(BotInfo.Username)
			if strings.Contains(textLower, mention) {
				isMentioned = true
				text = strings.TrimSpace(strings.ReplaceAll(text, "@"+BotInfo.Username, ""))
				if text == "" {
					return nil
				}
			}
		}

		isReplyToBot := false
		if m.IsReply() {
			if rep, err := m.GetReplyMessage(); err == nil && rep != nil && rep.Sender != nil && BotInfo != nil && rep.Sender.ID == BotInfo.ID {
				isReplyToBot = true
			}
		}

		if !isTrigger && !isMentioned && !isReplyToBot {
			return nil
		}
	}

	userName := "Friend"
	if m.Sender != nil && strings.TrimSpace(m.Sender.FirstName) != "" {
		userName = strings.TrimSpace(m.Sender.FirstName)
	}
	groupName := "Private Chat"
	if m.Channel != nil && m.Channel.Title != "" {
		groupName = m.Channel.Title
	} else if m.Chat != nil && m.Chat.Title != "" {
		groupName = m.Chat.Title
	}

	stopTyping := startChatbotTyping(m.ChatID())
	hist := appendChatbotHistory(m.ChatID(), "user", userName+": "+text)
	reply, apiErr := fetchChatbotAPIReplyWithHistory(text, lang, userName, groupName, hist, chatbotHTTPClient)
	stopTyping()
	if apiErr != nil || strings.TrimSpace(reply) == "" {
		reply = pickChatbotReply(lang)
	} else {
		appendChatbotHistory(m.ChatID(), "assistant", reply)
		reply = html.EscapeString(reply)
	}
	_, _ = m.Reply(reply)
	return nil
}
