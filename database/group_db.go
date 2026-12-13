package database

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"main/config"
)

var (
	warnsDB        *mongo.Collection
	warnSettingsDB *mongo.Collection
	rulesDB        *mongo.Collection
	notesDB        *mongo.Collection
	filtersDB      *mongo.Collection
	blacklistDB    *mongo.Collection
	locksDB        *mongo.Collection
	floodDB        *mongo.Collection
	approvalsDB    *mongo.Collection
	welcomeDB      *mongo.Collection
	afkDB          *mongo.Collection
	disabledDB     *mongo.Collection
	logChannelDB   *mongo.Collection
	sudoDB         *mongo.Collection
	gbanDB         *mongo.Collection
	reportDB       *mongo.Collection
	karmaDB        *mongo.Collection
	coupleDB       *mongo.Collection
	userInfoDB     *mongo.Collection
	connectionDB   *mongo.Collection
)

func init() {
	db := client.Database("EditGuardainBot")
	warnsDB = db.Collection("meow_warns")
	warnSettingsDB = db.Collection("meow_warn_settings")
	rulesDB = db.Collection("meow_rules")
	notesDB = db.Collection("meow_notes")
	filtersDB = db.Collection("meow_filters")
	blacklistDB = db.Collection("meow_blacklists")
	locksDB = db.Collection("meow_locks")
	floodDB = db.Collection("meow_antiflood")
	approvalsDB = db.Collection("meow_approvals")
	welcomeDB = db.Collection("meow_welcome")
	afkDB = db.Collection("meow_afk")
	disabledDB = db.Collection("meow_disabled")
	logChannelDB = db.Collection("meow_log_channels")
	sudoDB = db.Collection("meow_sudo_users")
	gbanDB = db.Collection("meow_gbans")
	reportDB = db.Collection("meow_reports")
	karmaDB = db.Collection("meow_karma")
	coupleDB = db.Collection("meow_couples")
	userInfoDB = db.Collection("meow_userinfo")
	connectionDB = db.Collection("meow_connections")

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	CreateIndex(ctx, warnsDB, bson.D{{Key: "chat_id", Value: 1}, {Key: "user_id", Value: 1}}, true)
	CreateIndex(ctx, warnSettingsDB, bson.D{{Key: "chat_id", Value: 1}}, true)
	CreateIndex(ctx, rulesDB, bson.D{{Key: "chat_id", Value: 1}}, true)
	CreateIndex(ctx, notesDB, bson.D{{Key: "chat_id", Value: 1}, {Key: "name", Value: 1}}, true)
	CreateIndex(ctx, filtersDB, bson.D{{Key: "chat_id", Value: 1}, {Key: "keyword", Value: 1}}, true)
	CreateIndex(ctx, blacklistDB, bson.D{{Key: "chat_id", Value: 1}}, true)
	CreateIndex(ctx, locksDB, bson.D{{Key: "chat_id", Value: 1}}, true)
	CreateIndex(ctx, floodDB, bson.D{{Key: "chat_id", Value: 1}}, true)
	CreateIndex(ctx, approvalsDB, bson.D{{Key: "chat_id", Value: 1}}, true)
	CreateIndex(ctx, welcomeDB, bson.D{{Key: "chat_id", Value: 1}}, true)
	CreateIndex(ctx, afkDB, bson.D{{Key: "user_id", Value: 1}}, true)
	CreateIndex(ctx, disabledDB, bson.D{{Key: "chat_id", Value: 1}}, true)
	CreateIndex(ctx, logChannelDB, bson.D{{Key: "chat_id", Value: 1}}, true)
	CreateIndex(ctx, sudoDB, bson.D{{Key: "user_id", Value: 1}}, true)
	CreateIndex(ctx, gbanDB, bson.D{{Key: "user_id", Value: 1}}, true)
	CreateIndex(ctx, reportDB, bson.D{{Key: "chat_id", Value: 1}}, true)
	CreateIndex(ctx, karmaDB, bson.D{{Key: "chat_id", Value: 1}}, true)
	CreateIndex(ctx, coupleDB, bson.D{{Key: "chat_id", Value: 1}}, true)
	CreateIndex(ctx, userInfoDB, bson.D{{Key: "user_id", Value: 1}}, true)
	CreateIndex(ctx, connectionDB, bson.D{{Key: "user_id", Value: 1}}, true)
}

func dbCtx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), timeout)
}

// --- Warns ---

type WarnSettings struct {
	ChatID     int64 `bson:"chat_id"`
	Limit      int   `bson:"limit"`
	SoftWarn   bool  `bson:"soft_warn"` // false = ban (strong), true = kick (soft)
}

type UserWarns struct {
	ChatID  int64    `bson:"chat_id"`
	UserID  int64    `bson:"user_id"`
	Reasons []string `bson:"reasons"`
}

func GetWarnSettings(chatID int64) WarnSettings {
	ctx, cancel := dbCtx()
	defer cancel()
	var ws WarnSettings
	err := warnSettingsDB.FindOne(ctx, bson.M{"chat_id": chatID}).Decode(&ws)
	if err != nil {
		return WarnSettings{ChatID: chatID, Limit: 3, SoftWarn: false}
	}
	if ws.Limit <= 0 {
		ws.Limit = 3
	}
	return ws
}

func SetWarnLimit(chatID int64, limit int) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := warnSettingsDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$set": bson.M{"limit": limit}}, options.UpdateOne().SetUpsert(true))
	return err
}

func SetWarnStrength(chatID int64, soft bool) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := warnSettingsDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$set": bson.M{"soft_warn": soft}}, options.UpdateOne().SetUpsert(true))
	return err
}

func AddWarn(chatID, userID int64, reason string) (int, []string, error) {
	ctx, cancel := dbCtx()
	defer cancel()
	if reason == "" {
		reason = "No reason given"
	}
	opts := options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)
	var res UserWarns
	err := warnsDB.FindOneAndUpdate(ctx, bson.M{"chat_id": chatID, "user_id": userID}, bson.M{"$push": bson.M{"reasons": reason}}, opts).Decode(&res)
	if err != nil {
		return 0, nil, err
	}
	return len(res.Reasons), res.Reasons, nil
}

func GetWarns(chatID, userID int64) []string {
	ctx, cancel := dbCtx()
	defer cancel()
	var res UserWarns
	if err := warnsDB.FindOne(ctx, bson.M{"chat_id": chatID, "user_id": userID}).Decode(&res); err != nil {
		return nil
	}
	return res.Reasons
}

func ResetWarns(chatID, userID int64) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := warnsDB.DeleteOne(ctx, bson.M{"chat_id": chatID, "user_id": userID})
	return err
}

func ResetAllChatWarns(chatID int64) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := warnsDB.DeleteMany(ctx, bson.M{"chat_id": chatID})
	return err
}

// --- Rules ---

type ChatRules struct {
	ChatID  int64  `bson:"chat_id"`
	Rules   string `bson:"rules"`
	Private bool   `bson:"private"`
}

func GetRules(chatID int64) ChatRules {
	ctx, cancel := dbCtx()
	defer cancel()
	var r ChatRules
	if err := rulesDB.FindOne(ctx, bson.M{"chat_id": chatID}).Decode(&r); err != nil {
		return ChatRules{ChatID: chatID}
	}
	return r
}

func SetRules(chatID int64, text string) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := rulesDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$set": bson.M{"rules": text}}, options.UpdateOne().SetUpsert(true))
	return err
}

func SetPrivateRules(chatID int64, priv bool) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := rulesDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$set": bson.M{"private": priv}}, options.UpdateOne().SetUpsert(true))
	return err
}

func ClearRules(chatID int64) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := rulesDB.DeleteOne(ctx, bson.M{"chat_id": chatID})
	return err
}

// --- Notes ---

type Note struct {
	ChatID  int64  `bson:"chat_id"`
	Name    string `bson:"name"`
	Content string `bson:"content"`
}

func SaveNote(chatID int64, name, content string) error {
	ctx, cancel := dbCtx()
	defer cancel()
	name = strings.ToLower(strings.TrimSpace(name))
	_, err := notesDB.UpdateOne(ctx, bson.M{"chat_id": chatID, "name": name}, bson.M{"$set": bson.M{"content": content}}, options.UpdateOne().SetUpsert(true))
	return err
}

func GetNote(chatID int64, name string) (Note, bool) {
	ctx, cancel := dbCtx()
	defer cancel()
	var n Note
	err := notesDB.FindOne(ctx, bson.M{"chat_id": chatID, "name": strings.ToLower(strings.TrimSpace(name))}).Decode(&n)
	return n, err == nil
}

func ListNotes(chatID int64) ([]string, error) {
	ctx, cancel := dbCtx()
	defer cancel()
	cur, err := notesDB.Find(ctx, bson.M{"chat_id": chatID})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var names []string
	for cur.Next(ctx) {
		var n Note
		if err := cur.Decode(&n); err == nil {
			names = append(names, n.Name)
		}
	}
	return names, nil
}

func DeleteNote(chatID int64, name string) (bool, error) {
	ctx, cancel := dbCtx()
	defer cancel()
	res, err := notesDB.DeleteOne(ctx, bson.M{"chat_id": chatID, "name": strings.ToLower(strings.TrimSpace(name))})
	return res.DeletedCount > 0, err
}

func DeleteAllNotes(chatID int64) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := notesDB.DeleteMany(ctx, bson.M{"chat_id": chatID})
	return err
}

// --- Filters ---

type ChatFilter struct {
	ChatID  int64  `bson:"chat_id"`
	Keyword string `bson:"keyword"`
	Reply   string `bson:"reply"`
}

func SaveFilter(chatID int64, keyword, reply string) error {
	ctx, cancel := dbCtx()
	defer cancel()
	keyword = strings.ToLower(strings.TrimSpace(keyword))
	_, err := filtersDB.UpdateOne(ctx, bson.M{"chat_id": chatID, "keyword": keyword}, bson.M{"$set": bson.M{"reply": reply}}, options.UpdateOne().SetUpsert(true))
	if err == nil {
		config.Cache.Delete(fmt.Sprintf("db_filters:%d", chatID))
	}
	return err
}

func GetChatFilters(chatID int64) ([]ChatFilter, error) {
	key := fmt.Sprintf("db_filters:%d", chatID)
	if val, ok := config.Cache.Load(key); ok {
		if cached, valid := val.([]ChatFilter); valid {
			return cached, nil
		}
	}
	ctx, cancel := dbCtx()
	defer cancel()
	cur, err := filtersDB.Find(ctx, bson.M{"chat_id": chatID})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var out []ChatFilter
	for cur.Next(ctx) {
		var f ChatFilter
		if err := cur.Decode(&f); err == nil {
			out = append(out, f)
		}
	}
	config.Cache.Store(key, out)
	return out, nil
}

func DeleteFilter(chatID int64, keyword string) (bool, error) {
	ctx, cancel := dbCtx()
	defer cancel()
	res, err := filtersDB.DeleteOne(ctx, bson.M{"chat_id": chatID, "keyword": strings.ToLower(strings.TrimSpace(keyword))})
	if err == nil {
		config.Cache.Delete(fmt.Sprintf("db_filters:%d", chatID))
	}
	return res.DeletedCount > 0, err
}

func DeleteAllFilters(chatID int64) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := filtersDB.DeleteMany(ctx, bson.M{"chat_id": chatID})
	if err == nil {
		config.Cache.Delete(fmt.Sprintf("db_filters:%d", chatID))
	}
	return err
}

// --- Blacklists ---

type BlacklistConfig struct {
	ChatID int64    `bson:"chat_id"`
	Words  []string `bson:"words"`
	Mode   string   `bson:"mode"` // delete, warn, ban, mute, kick
}

func GetBlacklist(chatID int64) BlacklistConfig {
	key := fmt.Sprintf("db_blacklist:%d", chatID)
	if val, ok := config.Cache.Load(key); ok {
		if bl, valid := val.(BlacklistConfig); valid {
			return bl
		}
	}
	ctx, cancel := dbCtx()
	defer cancel()
	var bl BlacklistConfig
	if err := blacklistDB.FindOne(ctx, bson.M{"chat_id": chatID}).Decode(&bl); err != nil {
		bl = BlacklistConfig{ChatID: chatID, Mode: "delete"}
	}
	if bl.Mode == "" {
		bl.Mode = "delete"
	}
	config.Cache.Store(key, bl)
	return bl
}

func AddBlacklistWords(chatID int64, words []string) error {
	ctx, cancel := dbCtx()
	defer cancel()
	lower := make([]string, 0, len(words))
	for _, w := range words {
		w = strings.ToLower(strings.TrimSpace(w))
		if w != "" {
			lower = append(lower, w)
		}
	}
	_, err := blacklistDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$addToSet": bson.M{"words": bson.M{"$each": lower}}}, options.UpdateOne().SetUpsert(true))
	if err == nil {
		config.Cache.Delete(fmt.Sprintf("db_blacklist:%d", chatID))
	}
	return err
}

func RemoveBlacklistWords(chatID int64, words []string) error {
	ctx, cancel := dbCtx()
	defer cancel()
	lower := make([]string, 0, len(words))
	for _, w := range words {
		w = strings.ToLower(strings.TrimSpace(w))
		if w != "" {
			lower = append(lower, w)
		}
	}
	_, err := blacklistDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$pull": bson.M{"words": bson.M{"$in": lower}}})
	if err == nil {
		config.Cache.Delete(fmt.Sprintf("db_blacklist:%d", chatID))
	}
	return err
}

func SetBlacklistMode(chatID int64, mode string) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := blacklistDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$set": bson.M{"mode": mode}}, options.UpdateOne().SetUpsert(true))
	if err == nil {
		config.Cache.Delete(fmt.Sprintf("db_blacklist:%d", chatID))
	}
	return err
}

// --- Locks ---

type ChatLocks struct {
	ChatID int64           `bson:"chat_id"`
	Locks  map[string]bool `bson:"locks"`
}

func GetLocks(chatID int64) map[string]bool {
	key := fmt.Sprintf("db_locks:%d", chatID)
	if val, ok := config.Cache.Load(key); ok {
		if locks, valid := val.(map[string]bool); valid {
			return locks
		}
	}
	ctx, cancel := dbCtx()
	defer cancel()
	var l ChatLocks
	if err := locksDB.FindOne(ctx, bson.M{"chat_id": chatID}).Decode(&l); err != nil || l.Locks == nil {
		l.Locks = map[string]bool{}
	}
	config.Cache.Store(key, l.Locks)
	return l.Locks
}

func SetLock(chatID int64, lockType string, locked bool) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := locksDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$set": bson.M{"locks." + lockType: locked}}, options.UpdateOne().SetUpsert(true))
	if err == nil {
		config.Cache.Delete(fmt.Sprintf("db_locks:%d", chatID))
	}
	return err
}

// --- AntiFlood ---

type FloodConfig struct {
	ChatID int64  `bson:"chat_id"`
	Limit  int    `bson:"limit"`
	Mode   string `bson:"mode"` // ban, mute, kick
}

func GetFloodConfig(chatID int64) FloodConfig {
	key := fmt.Sprintf("db_flood:%d", chatID)
	if val, ok := config.Cache.Load(key); ok {
		if f, valid := val.(FloodConfig); valid {
			return f
		}
	}
	ctx, cancel := dbCtx()
	defer cancel()
	var f FloodConfig
	if err := floodDB.FindOne(ctx, bson.M{"chat_id": chatID}).Decode(&f); err != nil {
		f = FloodConfig{ChatID: chatID, Limit: 0, Mode: "mute"}
	}
	if f.Mode == "" {
		f.Mode = "mute"
	}
	config.Cache.Store(key, f)
	return f
}

func SetFloodLimit(chatID int64, limit int) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := floodDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$set": bson.M{"limit": limit}}, options.UpdateOne().SetUpsert(true))
	if err == nil {
		config.Cache.Delete(fmt.Sprintf("db_flood:%d", chatID))
	}
	return err
}

func SetFloodMode(chatID int64, mode string) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := floodDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$set": bson.M{"mode": mode}}, options.UpdateOne().SetUpsert(true))
	if err == nil {
		config.Cache.Delete(fmt.Sprintf("db_flood:%d", chatID))
	}
	return err
}

// --- Approvals ---

type ChatApprovals struct {
	ChatID int64   `bson:"chat_id"`
	Users  []int64 `bson:"users"`
}

func GetApprovedUsers(chatID int64) []int64 {
	ctx, cancel := dbCtx()
	defer cancel()
	var a ChatApprovals
	if err := approvalsDB.FindOne(ctx, bson.M{"chat_id": chatID}).Decode(&a); err != nil {
		return nil
	}
	return a.Users
}

func IsUserApproved(chatID, userID int64) bool {
	key := fmt.Sprintf("db_approved:%d:%d", chatID, userID)
	if val, ok := config.Cache.Load(key); ok {
		if approved, valid := val.(bool); valid {
			return approved
		}
	}
	ctx, cancel := dbCtx()
	defer cancel()
	count, err := approvalsDB.CountDocuments(ctx, bson.M{"chat_id": chatID, "users": userID})
	approved := err == nil && count > 0
	if err == nil {
		config.Cache.Store(key, approved)
	}
	return approved
}

func ApproveUser(chatID, userID int64) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := approvalsDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$addToSet": bson.M{"users": userID}}, options.UpdateOne().SetUpsert(true))
	if err == nil {
		config.Cache.Store(fmt.Sprintf("db_approved:%d:%d", chatID, userID), true)
	}
	return err
}

func UnapproveUser(chatID, userID int64) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := approvalsDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$pull": bson.M{"users": userID}})
	if err == nil {
		config.Cache.Store(fmt.Sprintf("db_approved:%d:%d", chatID, userID), false)
	}
	return err
}

func UnapproveAll(chatID int64) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := approvalsDB.DeleteOne(ctx, bson.M{"chat_id": chatID})
	if err == nil {
		prefix := fmt.Sprintf("db_approved:%d:", chatID)
		config.Cache.Range(func(k, _ any) bool {
			if ks, ok := k.(string); ok && strings.HasPrefix(ks, prefix) {
				config.Cache.Delete(k)
			}
			return true
		})
	}
	return err
}

// --- Welcome / Goodbye ---

type WelcomeConfig struct {
	ChatID       int64  `bson:"chat_id"`
	WelcomeOn    bool   `bson:"welcome_on"`
	GoodbyeOn    bool   `bson:"goodbye_on"`
	WelcomeText  string `bson:"welcome_text"`
	GoodbyeText  string `bson:"goodbye_text"`
	CleanService bool   `bson:"clean_service"`
	CleanWelcome int32  `bson:"clean_welcome_msg_id"`
	CleanWelOn   bool   `bson:"clean_welcome_on"`
	WelcomeMute  bool   `bson:"welcome_mute"`
}

func GetWelcomeConfig(chatID int64) WelcomeConfig {
	ctx, cancel := dbCtx()
	defer cancel()
	var w WelcomeConfig
	if err := welcomeDB.FindOne(ctx, bson.M{"chat_id": chatID}).Decode(&w); err != nil {
		return WelcomeConfig{
			ChatID:      chatID,
			WelcomeOn:   true,
			GoodbyeOn:   false,
			WelcomeText: "Hey {mention}, welcome to <b>{chatname}</b>!",
			GoodbyeText: "Goodbye {mention}, we'll miss you!",
		}
	}
	if w.WelcomeText == "" {
		w.WelcomeText = "Hey {mention}, welcome to <b>{chatname}</b>!"
	}
	if w.GoodbyeText == "" {
		w.GoodbyeText = "Goodbye {mention}, we'll miss you!"
	}
	return w
}

func UpdateWelcomeField(chatID int64, field string, val any) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := welcomeDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$set": bson.M{field: val}}, options.UpdateOne().SetUpsert(true))
	return err
}

// --- AFK ---

type AFKStatus struct {
	UserID int64     `bson:"user_id"`
	Reason string    `bson:"reason"`
	Since  time.Time `bson:"since"`
}

func SetAFK(userID int64, reason string) error {
	ctx, cancel := dbCtx()
	defer cancel()
	now := time.Now()
	_, err := afkDB.UpdateOne(ctx, bson.M{"user_id": userID}, bson.M{"$set": bson.M{"reason": reason, "since": now}}, options.UpdateOne().SetUpsert(true))
	if err == nil {
		config.Cache.Store(fmt.Sprintf("db_afk:%d", userID), AFKStatus{UserID: userID, Reason: reason, Since: now})
	}
	return err
}

func GetAFK(userID int64) (AFKStatus, bool) {
	key := fmt.Sprintf("db_afk:%d", userID)
	if val, ok := config.Cache.Load(key); ok {
		if s, valid := val.(AFKStatus); valid {
			return s, s.UserID != 0
		}
	}
	ctx, cancel := dbCtx()
	defer cancel()
	var s AFKStatus
	err := afkDB.FindOne(ctx, bson.M{"user_id": userID}).Decode(&s)
	if err != nil {
		config.Cache.Store(key, AFKStatus{})
		return s, false
	}
	config.Cache.Store(key, s)
	return s, true
}

func RemoveAFK(userID int64) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := afkDB.DeleteOne(ctx, bson.M{"user_id": userID})
	if err == nil {
		config.Cache.Store(fmt.Sprintf("db_afk:%d", userID), AFKStatus{})
	}
	return err
}

// --- Disabled Commands ---

type DisabledCmds struct {
	ChatID   int64    `bson:"chat_id"`
	Commands []string `bson:"commands"`
}

func GetDisabledCmds(chatID int64) []string {
	ctx, cancel := dbCtx()
	defer cancel()
	var d DisabledCmds
	if err := disabledDB.FindOne(ctx, bson.M{"chat_id": chatID}).Decode(&d); err != nil {
		return nil
	}
	return d.Commands
}

func IsCmdDisabledDB(chatID int64, cmd string) bool {
	ctx, cancel := dbCtx()
	defer cancel()
	count, err := disabledDB.CountDocuments(ctx, bson.M{"chat_id": chatID, "commands": strings.ToLower(cmd)})
	return err == nil && count > 0
}

func DisableCmd(chatID int64, cmd string) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := disabledDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$addToSet": bson.M{"commands": strings.ToLower(cmd)}}, options.UpdateOne().SetUpsert(true))
	return err
}

func EnableCmd(chatID int64, cmd string) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := disabledDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$pull": bson.M{"commands": strings.ToLower(cmd)}})
	return err
}

// --- Log Channels ---

type LogChannel struct {
	ChatID    int64 `bson:"chat_id"`
	ChannelID int64 `bson:"channel_id"`
}

func SetLogChannel(chatID, channelID int64) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := logChannelDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$set": bson.M{"channel_id": channelID}}, options.UpdateOne().SetUpsert(true))
	return err
}

func UnsetLogChannel(chatID int64) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := logChannelDB.DeleteOne(ctx, bson.M{"chat_id": chatID})
	return err
}

func GetLogChannel(chatID int64) (int64, bool) {
	ctx, cancel := dbCtx()
	defer cancel()
	var lc LogChannel
	if err := logChannelDB.FindOne(ctx, bson.M{"chat_id": chatID}).Decode(&lc); err != nil || lc.ChannelID == 0 {
		return 0, false
	}
	return lc.ChannelID, true
}

// --- Disasters / Sudo ---

type ElevatedUser struct {
	UserID int64  `bson:"user_id"`
	Role   string `bson:"role"` // sudo, support, tiger, whitelist
}

func SetElevatedRole(userID int64, role string) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := sudoDB.UpdateOne(ctx, bson.M{"user_id": userID}, bson.M{"$set": bson.M{"role": role}}, options.UpdateOne().SetUpsert(true))
	if err == nil {
		config.Cache.Store(fmt.Sprintf("db_elevated:%d", userID), role)
	}
	return err
}

func RemoveElevatedRole(userID int64) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := sudoDB.DeleteOne(ctx, bson.M{"user_id": userID})
	if err == nil {
		config.Cache.Store(fmt.Sprintf("db_elevated:%d", userID), "")
	}
	return err
}

func GetElevatedRole(userID int64) string {
	key := fmt.Sprintf("db_elevated:%d", userID)
	if val, ok := config.Cache.Load(key); ok {
		if role, valid := val.(string); valid {
			return role
		}
	}
	ctx, cancel := dbCtx()
	defer cancel()
	var e ElevatedUser
	if err := sudoDB.FindOne(ctx, bson.M{"user_id": userID}).Decode(&e); err != nil {
		config.Cache.Store(key, "")
		return ""
	}
	config.Cache.Store(key, e.Role)
	return e.Role
}

func ListElevatedByRole(role string) []int64 {
	ctx, cancel := dbCtx()
	defer cancel()
	cur, err := sudoDB.Find(ctx, bson.M{"role": role})
	if err != nil {
		return nil
	}
	defer cur.Close(ctx)
	var ids []int64
	for cur.Next(ctx) {
		var e ElevatedUser
		if err := cur.Decode(&e); err == nil {
			ids = append(ids, e.UserID)
		}
	}
	return ids
}

// --- Global Bans ---

type GBan struct {
	UserID int64  `bson:"user_id"`
	Reason string `bson:"reason"`
	By     int64  `bson:"by"`
}

func AddGBan(userID, by int64, reason string) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := gbanDB.UpdateOne(ctx, bson.M{"user_id": userID}, bson.M{"$set": bson.M{"reason": reason, "by": by}}, options.UpdateOne().SetUpsert(true))
	return err
}

func RemoveGBan(userID int64) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := gbanDB.DeleteOne(ctx, bson.M{"user_id": userID})
	return err
}

func GetGBan(userID int64) (GBan, bool) {
	ctx, cancel := dbCtx()
	defer cancel()
	var g GBan
	err := gbanDB.FindOne(ctx, bson.M{"user_id": userID}).Decode(&g)
	return g, err == nil
}

func ListGBans() []GBan {
	ctx, cancel := dbCtx()
	defer cancel()
	cur, err := gbanDB.Find(ctx, bson.M{})
	if err != nil {
		return nil
	}
	defer cur.Close(ctx)
	var out []GBan
	for cur.Next(ctx) {
		var g GBan
		if err := cur.Decode(&g); err == nil {
			out = append(out, g)
		}
	}
	return out
}

// --- Reports ---

func SetReportsEnabled(chatID int64, enabled bool) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := reportDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$set": bson.M{"enabled": enabled}}, options.UpdateOne().SetUpsert(true))
	return err
}

func AreReportsEnabled(chatID int64) bool {
	ctx, cancel := dbCtx()
	defer cancel()
	var res struct {
		Enabled bool `bson:"enabled"`
	}
	if err := reportDB.FindOne(ctx, bson.M{"chat_id": chatID}).Decode(&res); err != nil {
		return true // enabled by default
	}
	return res.Enabled
}

// --- Karma ---

type KarmaChat struct {
	ChatID  int64            `bson:"chat_id"`
	Enabled bool             `bson:"enabled"`
	Points  map[string]int64 `bson:"points"`
}

func SetKarmaEnabled(chatID int64, enabled bool) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := karmaDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$set": bson.M{"enabled": enabled}}, options.UpdateOne().SetUpsert(true))
	if err == nil {
		config.Cache.Store(fmt.Sprintf("db_karma_en:%d", chatID), enabled)
	}
	return err
}

func IsKarmaEnabled(chatID int64) bool {
	key := fmt.Sprintf("db_karma_en:%d", chatID)
	if val, ok := config.Cache.Load(key); ok {
		if enabled, valid := val.(bool); valid {
			return enabled
		}
	}
	ctx, cancel := dbCtx()
	defer cancel()
	var k KarmaChat
	if err := karmaDB.FindOne(ctx, bson.M{"chat_id": chatID}).Decode(&k); err != nil {
		config.Cache.Store(key, false)
		return false
	}
	config.Cache.Store(key, k.Enabled)
	return k.Enabled
}

func AddKarma(chatID int64, userID string, delta int64) (int64, error) {
	ctx, cancel := dbCtx()
	defer cancel()
	opts := options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)
	var k KarmaChat
	err := karmaDB.FindOneAndUpdate(ctx, bson.M{"chat_id": chatID}, bson.M{"$inc": bson.M{"points." + userID: delta}}, opts).Decode(&k)
	if err != nil {
		return 0, err
	}
	return k.Points[userID], nil
}

func GetKarmaMap(chatID int64) map[string]int64 {
	ctx, cancel := dbCtx()
	defer cancel()
	var k KarmaChat
	if err := karmaDB.FindOne(ctx, bson.M{"chat_id": chatID}).Decode(&k); err != nil || k.Points == nil {
		return map[string]int64{}
	}
	return k.Points
}

// --- Couples ---

type CoupleRecord struct {
	ChatID int64  `bson:"chat_id"`
	User1  int64  `bson:"user1"`
	User2  int64  `bson:"user2"`
	Date   string `bson:"date"`
}

func GetCouple(chatID int64, date string) (CoupleRecord, bool) {
	ctx, cancel := dbCtx()
	defer cancel()
	var c CoupleRecord
	err := coupleDB.FindOne(ctx, bson.M{"chat_id": chatID, "date": date}).Decode(&c)
	return c, err == nil
}

func SaveCouple(chatID, u1, u2 int64, date string) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := coupleDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$set": bson.M{"user1": u1, "user2": u2, "date": date}}, options.UpdateOne().SetUpsert(true))
	return err
}

// --- User Info (Bio / Me) ---

type UserProfile struct {
	UserID int64  `bson:"user_id"`
	Bio    string `bson:"bio"`
	About  string `bson:"about"`
}

func GetUserProfile(userID int64) UserProfile {
	ctx, cancel := dbCtx()
	defer cancel()
	var p UserProfile
	if err := userInfoDB.FindOne(ctx, bson.M{"user_id": userID}).Decode(&p); err != nil {
		return UserProfile{UserID: userID}
	}
	return p
}

func SetUserBio(userID int64, bio string) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := userInfoDB.UpdateOne(ctx, bson.M{"user_id": userID}, bson.M{"$set": bson.M{"bio": bio}}, options.UpdateOne().SetUpsert(true))
	return err
}

func SetUserAbout(userID int64, about string) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := userInfoDB.UpdateOne(ctx, bson.M{"user_id": userID}, bson.M{"$set": bson.M{"about": about}}, options.UpdateOne().SetUpsert(true))
	return err
}

// --- Connections ---

type Connection struct {
	UserID int64 `bson:"user_id"`
	ChatID int64 `bson:"chat_id"`
}

func SetConnection(userID, chatID int64) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := connectionDB.UpdateOne(ctx, bson.M{"user_id": userID}, bson.M{"$set": bson.M{"chat_id": chatID}}, options.UpdateOne().SetUpsert(true))
	return err
}

func GetConnection(userID int64) (int64, bool) {
	ctx, cancel := dbCtx()
	defer cancel()
	var c Connection
	if err := connectionDB.FindOne(ctx, bson.M{"user_id": userID}).Decode(&c); err != nil || c.ChatID == 0 {
		return 0, false
	}
	return c.ChatID, true
}

func ClearConnection(userID int64) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := connectionDB.DeleteOne(ctx, bson.M{"user_id": userID})
	return err
}
