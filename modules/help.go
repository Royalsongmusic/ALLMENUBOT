package modules

import (
	"fmt"
	"html"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"github.com/amarnathcjd/gogram/telegram"
)

type helpNavState struct {
	helpPage    int
	allCmdsPage int
	backData    string
}

var helpNavStates sync.Map // key: "chatID:msgID" -> helpNavState

func helpNavKey(chatID int64, msgID int32) string {
	return fmt.Sprintf("%d:%d", chatID, msgID)
}

func getHelpNavState(chatID int64, msgID int32) helpNavState {
	if val, ok := helpNavStates.Load(helpNavKey(chatID, msgID)); ok {
		if st, valid := val.(helpNavState); valid {
			if st.backData == "" {
				st.backData = "start_callback"
			}
			return st
		}
	}
	return helpNavState{backData: "start_callback"}
}

func setHelpNavState(chatID int64, msgID int32, st helpNavState) {
	if chatID == 0 || msgID == 0 {
		return
	}
	helpNavStates.Store(helpNavKey(chatID, msgID), st)
}

const (
	helpPageSize    = 12
	allCmdsPageSize = 16
)

type CommandItem struct {
	Cmd         string
	Line        string
	ModName     string
	ModCallback string
	Index       int
}

type ModuleSummary struct {
	Name     string
	Callback string
	Commands []string
}

var cmdExtractRe = regexp.MustCompile(`<code>(/[a-zA-Z0-9_]+)[^<]*</code>`)

func extractModuleCommands(modName, modCallback, helpText string) []CommandItem {
	lines := strings.Split(helpText, "\n")
	var items []CommandItem
	seen := make(map[string]bool)
	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		matches := cmdExtractRe.FindAllStringSubmatch(line, -1)
		if len(matches) == 0 {
			continue
		}
		for _, m := range matches {
			cmd := m[1]
			if seen[cmd] {
				continue
			}
			seen[cmd] = true
			items = append(items, CommandItem{
				Cmd:         cmd,
				Line:        line,
				ModName:     modName,
				ModCallback: modCallback,
				Index:       len(items),
			})
		}
	}
	return items
}

func findModuleByCallback(cb string) (string, *HelpModule) {
	for name, mod := range ModulesHelp {
		if mod.Callback == cb {
			return name, mod
		}
	}
	return "", nil
}

func GetAllModulesSummary() []ModuleSummary {
	keys := make([]string, 0, len(ModulesHelp))
	for name := range ModulesHelp {
		keys = append(keys, name)
	}
	sort.Slice(keys, func(i, j int) bool {
		return stripPrefixEmoji(keys[i]) < stripPrefixEmoji(keys[j])
	})

	summaries := make([]ModuleSummary, 0, len(keys))
	for _, name := range keys {
		mod := ModulesHelp[name]
		items := extractModuleCommands(name, mod.Callback, mod.Help)
		cmds := make([]string, 0, len(items))
		for _, it := range items {
			cmds = append(cmds, it.Cmd)
		}
		summaries = append(summaries, ModuleSummary{
			Name:     name,
			Callback: mod.Callback,
			Commands: cmds,
		})
	}
	return summaries
}

func getAllCommandsSorted() []CommandItem {
	var all []CommandItem
	for name, mod := range ModulesHelp {
		items := extractModuleCommands(name, mod.Callback, mod.Help)
		all = append(all, items...)
	}
	sort.Slice(all, func(i, j int) bool {
		return strings.ToLower(all[i].Cmd) < strings.ToLower(all[j].Cmd)
	})
	return all
}

func buildHelpKeyboard(page int, backData string, allCmdsPage ...int) (*telegram.ReplyInlineMarkup, int, int) {
	cmdsPage := 0
	if len(allCmdsPage) > 0 && allCmdsPage[0] >= 0 {
		cmdsPage = allCmdsPage[0]
	}
	keys := make([]string, 0, len(ModulesHelp))
	for name := range ModulesHelp {
		keys = append(keys, name)
	}
	sort.Slice(keys, func(i, j int) bool {
		return stripPrefixEmoji(keys[i]) < stripPrefixEmoji(keys[j])
	})

	totalPages := (len(keys) + helpPageSize - 1) / helpPageSize
	if totalPages < 1 {
		totalPages = 1
	}
	if page < 0 {
		page = 0
	}
	if page >= totalPages {
		page = totalPages - 1
	}

	start := page * helpPageSize
	end := start + helpPageSize
	if end > len(keys) {
		end = len(keys)
	}

	keyboard := telegram.NewKeyboard()
	keyboard.AddRow(
		telegram.Button.Data("📋 All Commands (One-by-One Buttons)", fmt.Sprintf("all_cmds_page:%d", cmdsPage)),
	)

	var buttons []telegram.KeyboardButton
	for _, name := range keys[start:end] {
		mod := ModulesHelp[name]
		buttons = append(buttons, telegram.Button.Data(name, mod.Callback))
	}

	keyboard.NewColumn(2, buttons...)

	if totalPages > 1 {
		prevPage := (page - 1 + totalPages) % totalPages
		nextPage := (page + 1) % totalPages
		keyboard.AddRow(
			telegram.Button.Data("⬅️ Prev", fmt.Sprintf("help_page:%d", prevPage)),
			telegram.Button.Data(fmt.Sprintf("📄 %d/%d", page+1, totalPages), "help_noop"),
			telegram.Button.Data("Next ➡️", fmt.Sprintf("help_page:%d", nextPage)),
		)
	}

	if backData == "close" {
		keyboard.AddRow(telegram.Button.Data("🗑️ Close", "close"))
	} else {
		keyboard.AddRow(telegram.Button.Data("⬅️ Back", "start_callback"))
	}

	return keyboard.Build(), page, totalPages
}

func buildAllCmdsKeyboard(page int, modulesPage ...int) (*telegram.ReplyInlineMarkup, int, int, int) {
	modPage := 0
	if len(modulesPage) > 0 && modulesPage[0] >= 0 {
		modPage = modulesPage[0]
	}
	all := getAllCommandsSorted()
	total := len(all)
	totalPages := (total + allCmdsPageSize - 1) / allCmdsPageSize
	if totalPages < 1 {
		totalPages = 1
	}
	if page < 0 {
		page = 0
	}
	if page >= totalPages {
		page = totalPages - 1
	}

	start := page * allCmdsPageSize
	end := start + allCmdsPageSize
	if end > total {
		end = total
	}

	keyboard := telegram.NewKeyboard()
	var buttons []telegram.KeyboardButton
	for _, it := range all[start:end] {
		cb := fmt.Sprintf("help_cmd:%s:%d", it.ModCallback, it.Index)
		if len(cb) > 64 {
			cb = it.ModCallback
		}
		buttons = append(buttons, telegram.Button.Data("🔹 "+it.Cmd, cb))
	}
	keyboard.NewColumn(2, buttons...)

	if totalPages > 1 {
		prevPage := (page - 1 + totalPages) % totalPages
		nextPage := (page + 1) % totalPages
		keyboard.AddRow(
			telegram.Button.Data("⬅️ Prev", fmt.Sprintf("all_cmds_page:%d", prevPage)),
			telegram.Button.Data(fmt.Sprintf("📄 %d/%d", page+1, totalPages), "help_noop"),
			telegram.Button.Data("Next ➡️", fmt.Sprintf("all_cmds_page:%d", nextPage)),
		)
	}
	keyboard.AddRow(
		telegram.Button.Data("📦 Modules Menu", fmt.Sprintf("help_page:%d", modPage)),
		telegram.Button.Data("🗑️ Close", "close"),
	)
	return keyboard.Build(), page, totalPages, total
}

func help(m *telegram.NewMessage) error {
	m.Delete()
	if m.ChatType() != telegram.EntityUser {
		keyboard := telegram.Button.Keyboard(
			telegram.Button.Row(
				telegram.Button.URL("🗒 Command", fmt.Sprintf("https://t.me/%s?start=help", m.Client.Me().Username)),
			),
		)
		_, err := m.Respond(
			"Contact me in PM for help!", telegram.SendOptions{
				ReplyMarkup: keyboard,
			})
		return L(m, "Modules -> help -> pvt-respond", err)
	}

	markup, _, _ := buildHelpKeyboard(0, "close")
	helpText := `📚 <b>Bot Command Help</b>

Here you'll find details for all available plugins and features.

👇 Tap any module or <b>All Commands</b> below to view individual command buttons:`

	resp, err := m.Respond(helpText, telegram.SendOptions{
		ReplyMarkup: markup,
	})
	if err == nil && resp != nil {
		setHelpNavState(m.ChatID(), resp.ID, helpNavState{helpPage: 0, allCmdsPage: 0, backData: "close"})
	}
	return L(m, "Modules -> help -> grp/respond", err)
}

func allCommandsCmd(m *telegram.NewMessage) error {
	markup, page, totalPages, total := buildAllCmdsKeyboard(0)
	text := fmt.Sprintf("📋 <b>All Bot Commands (%d total)</b>\nPage <b>%d/%d</b> — Tap any command button for usage & details:", total, page+1, totalPages)
	resp, err := m.Respond(text, telegram.SendOptions{ReplyMarkup: markup})
	if err == nil && resp != nil {
		setHelpNavState(m.ChatID(), resp.ID, helpNavState{helpPage: 0, allCmdsPage: page, backData: "close"})
	}
	return err
}

func helpCB(c *telegram.CallbackQuery) error {
	_, _ = c.Answer("")
	st := getHelpNavState(c.ChatID, c.MessageID)
	st.helpPage = 0
	st.backData = "start_callback"
	setHelpNavState(c.ChatID, c.MessageID, st)
	markup, _, _ := buildHelpKeyboard(0, st.backData, st.allCmdsPage)
	helpText := `📚 <b>Bot Command Help</b>

Here you'll find details for all available plugins and features.

👇 Tap any module or <b>All Commands</b> below to view individual command buttons:`

	_, err := c.Edit(helpText, &telegram.SendOptions{
		ReplyMarkup: markup,
	})
	return err
}

func helpPageCB(c *telegram.CallbackQuery) error {
	_, _ = c.Answer("")
	data := string(c.Data)
	page := 0
	if strings.HasPrefix(data, "help_page:") {
		if p, err := strconv.Atoi(strings.TrimPrefix(data, "help_page:")); err == nil {
			page = p
		}
	}
	st := getHelpNavState(c.ChatID, c.MessageID)
	markup, normalizedPage, _ := buildHelpKeyboard(page, st.backData, st.allCmdsPage)
	st.helpPage = normalizedPage
	setHelpNavState(c.ChatID, c.MessageID, st)
	helpText := `📚 <b>Bot Command Help</b>

Here you'll find details for all available plugins and features.

👇 Tap any module or <b>All Commands</b> below to view individual command buttons:`

	_, err := c.Edit(helpText, &telegram.SendOptions{
		ReplyMarkup: markup,
	})
	return err
}

func allCmdsPageCB(c *telegram.CallbackQuery) error {
	_, _ = c.Answer("")
	data := string(c.Data)
	page := 0
	if strings.HasPrefix(data, "all_cmds_page:") {
		if p, err := strconv.Atoi(strings.TrimPrefix(data, "all_cmds_page:")); err == nil {
			page = p
		}
	}
	st := getHelpNavState(c.ChatID, c.MessageID)
	markup, p, totalPages, total := buildAllCmdsKeyboard(page, st.helpPage)
	st.allCmdsPage = p
	setHelpNavState(c.ChatID, c.MessageID, st)
	text := fmt.Sprintf("📋 <b>All Bot Commands (%d total)</b>\nPage <b>%d/%d</b> — Tap any command button for usage & details:", total, p+1, totalPages)
	_, err := c.Edit(text, &telegram.SendOptions{ReplyMarkup: markup})
	return err
}

func helpModuleCB(c *telegram.CallbackQuery) error {
	_, _ = c.Answer("")
	st := getHelpNavState(c.ChatID, c.MessageID)
	modName, mod := findModuleByCallback(string(c.Data))
	if mod == nil {
		keyboard := telegram.Button.Keyboard(
			telegram.Button.Row(
				telegram.Button.Data("⬅️ Back", fmt.Sprintf("help_page:%d", st.helpPage)),
			),
		)
		_, err := c.Edit("❌ No help found for this module.", &telegram.SendOptions{ReplyMarkup: keyboard})
		return err
	}

	items := extractModuleCommands(modName, mod.Callback, mod.Help)
	keyboard := telegram.NewKeyboard()
	if len(items) > 0 {
		var btns []telegram.KeyboardButton
		for _, it := range items {
			cb := fmt.Sprintf("help_cmd:%s:%d", mod.Callback, it.Index)
			if len(cb) <= 64 {
				btns = append(btns, telegram.Button.Data("🔹 "+it.Cmd, cb))
			}
		}
		if len(btns) > 0 {
			keyboard.NewColumn(2, btns...)
		}
	}
	keyboard.AddRow(
		telegram.Button.Data("⬅️ Back to Modules", fmt.Sprintf("help_page:%d", st.helpPage)),
		telegram.Button.Data("📋 All Commands", fmt.Sprintf("all_cmds_page:%d", st.allCmdsPage)),
	)

	_, err := c.Edit(mod.Help, &telegram.SendOptions{
		ReplyMarkup: keyboard.Build(),
	})
	return err
}

func helpCmdDetailCB(c *telegram.CallbackQuery) error {
	_, _ = c.Answer("")
	st := getHelpNavState(c.ChatID, c.MessageID)
	raw := strings.TrimPrefix(string(c.Data), "help_cmd:")
	idxSep := strings.LastIndex(raw, ":")
	if idxSep == -1 {
		return helpPageCB(c)
	}
	modCB := raw[:idxSep]
	idx, err := strconv.Atoi(raw[idxSep+1:])
	if err != nil {
		return helpPageCB(c)
	}

	modName, mod := findModuleByCallback(modCB)
	if mod == nil {
		return helpPageCB(c)
	}
	items := extractModuleCommands(modName, mod.Callback, mod.Help)
	if idx < 0 || idx >= len(items) {
		return helpPageCB(c)
	}
	item := items[idx]
	text := fmt.Sprintf(
		"🔹 <b>Command:</b> <code>%s</code>\n📦 <b>Module:</b> %s\n\n<b>📝 Details &amp; Usage:</b>\n%s",
		html.EscapeString(item.Cmd),
		html.EscapeString(modName),
		item.Line,
	)

	keyboard := telegram.NewKeyboard()
	keyboard.AddRow(
		telegram.Button.Data("⬅️ Back to "+modName, mod.Callback),
	)
	keyboard.AddRow(
		telegram.Button.Data("📋 All Commands", fmt.Sprintf("all_cmds_page:%d", st.allCmdsPage)),
		telegram.Button.Data("🏠 Modules Menu", fmt.Sprintf("help_page:%d", st.helpPage)),
	)
	_, editErr := c.Edit(text, &telegram.SendOptions{
		ReplyMarkup: keyboard.Build(),
	})
	return editErr
}

func stripPrefixEmoji(s string) string {
	for i, r := range s {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return strings.ToLower(s[i:])
		}
	}
	return s
}

func init() {
	AddHelp(
		"⚙️ Settings & Web",
		"settings_web_help",
		"<b>⚙️ Settings &amp; Web Dashboard</b>\n\n"+
			"• <code>/settings</code> / <code>/setting</code> – Open group settings Mini App\n"+
			"• <code>/webapp</code> – Open MeowGuardians Web Dashboard",
	)
	AddHelp(
		"🏓 General & Stats",
		"general_stats_help",
		"<b>🏓 General &amp; Bot Stats</b>\n\n"+
			"• <code>/start</code> – Start the bot &amp; view main menu\n"+
			"• <code>/help</code> – Open interactive modules help\n"+
			"• <code>/commands</code> / <code>/cmds</code> – Browse all commands one-by-one\n"+
			"• <code>/ping</code> – Check bot latency &amp; uptime\n"+
			"• <code>/stats</code> – View bot users &amp; chats statistics\n"+
			"• <code>/reload</code> – Refresh group admin cache",
	)
	AddHelp(
		"📏 LongMode & MsgDelete",
		"longmode_msgdel_help",
		"<b>📏 Long Messages &amp; Auto-Delete</b>\n\n"+
			"• <code>/setlongmode &lt;off/manual/auto&gt;</code> – Configure long message mode\n"+
			"• <code>/setlonglimit &lt;200-4000&gt;</code> – Set max message character limit\n"+
			"• <code>/msgdelete &lt;on/off&gt;</code> – Auto-delete messages after delay\n"+
			"• <code>/setmsgdelay &lt;duration&gt;</code> – Set message auto-delete delay",
	)
	AddHelp(
		"📢 Broadcast & Owner",
		"owner_help",
		"<b>📢 Broadcast &amp; Owner Tools</b>\n\n"+
			"• <code>/broadcast -user -assistant -pin [text]</code> – Broadcast to users/groups and pin in groups (Owner)\n"+
			"• <code>/sh</code> / <code>/bash</code> – Run shell command (Owner)\n"+
			"• <code>/ls</code> – List directory contents (Owner)\n"+
			"• <code>/eval</code> – Evaluate code snippet (Owner)",
	)

	RegisterCmd([]string{"commands", "cmds"}, "command:(commands|cmds)", allCommandsCmd)
	RegisterHandler("callback:^help_page:.*$", helpPageCB)
	RegisterHandler("callback:^all_cmds_page:.*$", allCmdsPageCB)
	RegisterHandler("callback:^help_cmd:.*$", helpCmdDetailCB)
	RegisterHandler("callback:^help_noop$", func(c *telegram.CallbackQuery) error {
		_, err := c.Answer("")
		return err
	})
}
