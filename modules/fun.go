package modules

import (
	"fmt"
	"html"
	"math/rand"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/amarnathcjd/gogram/telegram"

	"main/database"
)

var (
	runsStrings = []string{
		"Runs away faster than a cheetah!",
		"NIGERUNDAYO! SMOKEY!",
		"Leaves a trail of dust behind...",
		"Gone with the wind!",
		"Yeets themselves out of existence!",
	}
	eightBallAnswers = []string{
		"It is certain.", "Without a doubt.", "Yes – definitely.", "Most likely.",
		"Ask again later.", "Cannot predict now.", "Don't count on it.",
		"My reply is no.", "Very doubtful.", "Outlook not so good.",
	}
	truthQuestions = []string{
		"What's the most embarrassing thing you've ever done?",
		"Who was your first crush?",
		"What's a secret you've never told anyone?",
		"Have you ever lied to get out of trouble?",
		"What's the weirdest dream you've ever had?",
	}
	dareChallenges = []string{
		"Send a voice note singing your favorite song!",
		"Change your profile picture to a funny meme for 1 hour!",
		"Type your next 3 messages in ALL CAPS!",
		"Compliment the last person who spoke in this chat!",
		"Share the last photo in your gallery (if safe)!",
	}
)

func init() {
	AddHelp(
		"🎮 Fun & Karma",
		"fun_help",
		"<b>🎮 Fun, Games & Karma</b>\n\n"+
			"• <code>/runs</code>, <code>/slap</code>, <code>/pat</code>, <code>/shrug</code>, <code>/table</code>\n"+
			"• <code>/roll [max]</code>, <code>/toss</code>, <code>/decide</code>, <code>/8ball &lt;question&gt;</code>\n"+
			"• <code>/shout &lt;text&gt;</code>, <code>/rlg</code>, <code>/truth</code>, <code>/dare</code>, <code>/flames &lt;n1&gt; &lt;n2&gt;</code>\n"+
			"• <code>/couple</code> – Ship two random members of the day\n"+
			"• <code>/karma</code>, <code>/karmatoggle &lt;on/off&gt;</code> – Group karma leaderboard (reply <code>+</code> or <code>-</code>)",
	)

	RegisterCmd([]string{"runs"}, "command:runs", func(m *telegram.NewMessage) error {
		m.Respond(runsStrings[rand.Intn(len(runsStrings))])
		return telegram.EndGroup
	})
	RegisterCmd([]string{"slap"}, "command:slap", slapCmd)
	RegisterCmd([]string{"pat"}, "command:pat", patCmd)
	RegisterCmd([]string{"roll"}, "command:roll", rollCmd)
	RegisterCmd([]string{"toss"}, "command:toss", func(m *telegram.NewMessage) error {
		if rand.Intn(2) == 0 {
			m.Respond("🪙 <b>Heads!</b>")
		} else {
			m.Respond("🪙 <b>Tails!</b>")
		}
		return telegram.EndGroup
	})
	RegisterCmd([]string{"shrug"}, "command:shrug", func(m *telegram.NewMessage) error {
		m.Respond(`¯\_(ツ)_/¯`)
		return telegram.EndGroup
	})
	RegisterCmd([]string{"table"}, "command:table", func(m *telegram.NewMessage) error {
		m.Respond(`(╯°□°）╯︵ ┻━┻`)
		return telegram.EndGroup
	})
	RegisterCmd([]string{"decide"}, "command:decide", func(m *telegram.NewMessage) error {
		opts := []string{"Yes!", "No!", "Maybe!"}
		m.Respond("🤔 " + opts[rand.Intn(len(opts))])
		return telegram.EndGroup
	})
	RegisterCmd([]string{"8ball"}, "command:8ball", func(m *telegram.NewMessage) error {
		if strings.TrimSpace(m.Args()) == "" {
			m.Respond("⚠️ Ask a question!")
			return telegram.EndGroup
		}
		m.Respond("🎱 " + eightBallAnswers[rand.Intn(len(eightBallAnswers))])
		return telegram.EndGroup
	})
	RegisterCmd([]string{"shout"}, "command:shout", func(m *telegram.NewMessage) error {
		txt := strings.ToUpper(strings.TrimSpace(m.Args()))
		if txt == "" {
			m.Respond("⚠️ Give me something to shout!")
			return telegram.EndGroup
		}
		m.Respond("📢 <b>" + html.EscapeString(txt) + "</b>")
		return telegram.EndGroup
	})
	RegisterCmd([]string{"rlg"}, "command:rlg", func(m *telegram.NewMessage) error {
		eyes := []string{"ಠ", "ಥ", "Ծ", "•", "°", "¬"}
		mouths := []string{"_", "益", "Д", "ᴥ", "ω", "︵"}
		e := eyes[rand.Intn(len(eyes))]
		mo := mouths[rand.Intn(len(mouths))]
		m.Respond(fmt.Sprintf("%s%s%s", e, mo, e))
		return telegram.EndGroup
	})
	RegisterCmd([]string{"truth"}, "command:truth", func(m *telegram.NewMessage) error {
		m.Respond("🤔 <b>Truth:</b> " + truthQuestions[rand.Intn(len(truthQuestions))])
		return telegram.EndGroup
	})
	RegisterCmd([]string{"dare"}, "command:dare", func(m *telegram.NewMessage) error {
		m.Respond("🔥 <b>Dare:</b> " + dareChallenges[rand.Intn(len(dareChallenges))])
		return telegram.EndGroup
	})
	RegisterCmd([]string{"flames"}, "command:flames", flamesCmd)
	RegisterCmd([]string{"couple"}, "command:couple", coupleCmd)
	RegisterCmd([]string{"karma"}, "command:karma", karmaListCmd)
	RegisterCmd([]string{"karmatoggle"}, "command:karmatoggle", karmaToggleCmd)
}

func slapCmd(m *telegram.NewMessage) error {
	uid, uobj, _ := ExtractUserAndReason(m)
	if uid == 0 {
		m.Respond("👋 *slaps the air*")
		return telegram.EndGroup
	}
	items := []string{"a large trout", "a frying pan", "a rubber chicken", "a stale baguette", "a Nokia 3310"}
	m.Respond(fmt.Sprintf("👋 %s slaps %s with %s!", MentionUser(m.Sender, m.SenderID()), MentionUser(uobj, uid), items[rand.Intn(len(items))]))
	return telegram.EndGroup
}

func patCmd(m *telegram.NewMessage) error {
	uid, uobj, _ := ExtractUserAndReason(m)
	if uid == 0 {
		m.Respond("🥰 *pats you on the head*")
		return telegram.EndGroup
	}
	m.Respond(fmt.Sprintf("🥰 %s gently pats %s!", MentionUser(m.Sender, m.SenderID()), MentionUser(uobj, uid)))
	return telegram.EndGroup
}

func rollCmd(m *telegram.NewMessage) error {
	max := 6
	if n, err := strconv.Atoi(strings.TrimSpace(m.Args())); err == nil && n > 1 && n <= 1000000 {
		max = n
	}
	m.Respond(fmt.Sprintf("🎲 Rolled: <b>%d</b> (1-%d)", rand.Intn(max)+1, max))
	return telegram.EndGroup
}

func flamesCmd(m *telegram.NewMessage) error {
	args := strings.Fields(m.Args())
	if len(args) < 2 {
		m.Respond("⚠️ Usage: <code>/flames &lt;name1&gt; &lt;name2&gt;</code>")
		return telegram.EndGroup
	}
	res := []string{"Friends 🤝", "Lovers ❤️", "Affection 🥰", "Marriage 💍", "Enemies ⚔️", "Siblings 👨‍👩‍👧"}
	sum := 0
	for _, r := range strings.ToLower(args[0] + args[1]) {
		sum += int(r)
	}
	m.Respond(fmt.Sprintf("🔥 <b>FLAMES</b> (%s + %s): <b>%s</b>", html.EscapeString(args[0]), html.EscapeString(args[1]), res[sum%len(res)]))
	return telegram.EndGroup
}

func coupleCmd(m *telegram.NewMessage) error {
	if !IsValidSupergroup(m) || CheckCmdDisabled(m, "couple") {
		return telegram.EndGroup
	}
	today := time.Now().Format("2006-01-02")
	if c, ok := database.GetCouple(m.ChatID(), today); ok {
		u1, _ := m.Client.GetUser(c.User1)
		u2, _ := m.Client.GetUser(c.User2)
		m.Respond(fmt.Sprintf("💞 <b>Couple of the Day (%s):</b>\n%s + %s ❤️", today, MentionUser(u1, c.User1), MentionUser(u2, c.User2)))
		return telegram.EndGroup
	}

	members, _, err := m.Client.GetChatMembers(m.ChatID(), &telegram.ParticipantOptions{Limit: 100})
	if err != nil {
		m.Respond("❌ Could not fetch members.")
		return telegram.EndGroup
	}
	var humans []*telegram.UserObj
	for _, p := range members {
		if p.User != nil && !p.User.Bot && !p.User.Deleted {
			humans = append(humans, p.User)
		}
	}
	if len(humans) < 2 {
		m.Respond("❌ Not enough members to pick a couple!")
		return telegram.EndGroup
	}
	i1 := rand.Intn(len(humans))
	i2 := rand.Intn(len(humans))
	for i2 == i1 {
		i2 = rand.Intn(len(humans))
	}
	u1, u2 := humans[i1], humans[i2]
	_ = database.SaveCouple(m.ChatID(), u1.ID, u2.ID, today)
	m.Respond(fmt.Sprintf("💞 <b>Couple of the Day (%s):</b>\n%s + %s ❤️", today, MentionUser(u1, u1.ID), MentionUser(u2, u2.ID)))
	return telegram.EndGroup
}

func karmaToggleCmd(m *telegram.NewMessage) error {
	if !RequireGroupAdmin(m) {
		return telegram.EndGroup
	}
	arg := strings.ToLower(strings.TrimSpace(m.Args()))
	if arg == "on" {
		_ = database.SetKarmaEnabled(m.ChatID(), true)
		m.Respond("✅ Karma system <b>enabled</b>! Reply with <code>+</code> or <code>-</code> to give/take karma.")
	} else if arg == "off" {
		_ = database.SetKarmaEnabled(m.ChatID(), false)
		m.Respond("❌ Karma system <b>disabled</b>.")
	} else {
		m.Respond("⚠️ Usage: <code>/karmatoggle on</code> or <code>/karmatoggle off</code>")
	}
	return telegram.EndGroup
}

func karmaListCmd(m *telegram.NewMessage) error {
	if !IsValidSupergroup(m) || CheckCmdDisabled(m, "karma") {
		return telegram.EndGroup
	}
	if !database.IsKarmaEnabled(m.ChatID()) {
		m.Respond("ℹ️ Karma is disabled in this chat. Admins can enable it with <code>/karmatoggle on</code>.")
		return telegram.EndGroup
	}
	kmap := database.GetKarmaMap(m.ChatID())
	if len(kmap) == 0 {
		m.Respond("ℹ️ No karma recorded yet!")
		return telegram.EndGroup
	}
	type kv struct {
		uid string
		pts int64
	}
	var list []kv
	for k, v := range kmap {
		list = append(list, kv{k, v})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].pts > list[j].pts })
	var sb strings.Builder
	sb.WriteString("<b>🏆 Karma Leaderboard:</b>\n\n")
	for i, item := range list {
		if i >= 10 {
			break
		}
		uid, _ := strconv.ParseInt(item.uid, 10, 64)
		u, _ := m.Client.GetUser(uid)
		sb.WriteString(fmt.Sprintf("%d. %s — <b>%d</b>\n", i+1, MentionUser(u, uid), item.pts))
	}
	m.Respond(sb.String())
	return telegram.EndGroup
}

func handleKarmaMessage(m *telegram.NewMessage) error {
	if m.IsPrivate() || !m.IsReply() {
		return nil
	}
	txt := strings.TrimSpace(m.Text())
	var delta int64
	switch txt {
	case "+", "+1", "++", "👍":
		delta = 1
	case "-", "-1", "--", "👎":
		delta = -1
	default:
		return nil
	}
	if !database.IsKarmaEnabled(m.ChatID()) {
		return nil
	}
	rep, err := m.GetReplyMessage()
	if err != nil || rep == nil || rep.Sender == nil || rep.Sender.Bot || rep.Sender.ID == m.SenderID() {
		return nil
	}
	total, err := database.AddKarma(m.ChatID(), strconv.FormatInt(rep.Sender.ID, 10), delta)
	if err == nil {
		_, _ = m.Reply(fmt.Sprintf("✨ Karma of %s is now <b>%d</b>.", MentionUser(rep.Sender, rep.Sender.ID), total))
	}
	return nil
}
