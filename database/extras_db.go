package database

import (
	"context"
	"fmt"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"main/config"
)

var (
	blStickersDB   *mongo.Collection
	ignoredUsersDB *mongo.Collection
	nightmodeDB    *mongo.Collection
	cleanerDB      *mongo.Collection
	fedsDB         *mongo.Collection
	fedBansDB      *mongo.Collection
	fedChatsDB     *mongo.Collection
	groupExtrasDB  *mongo.Collection
	chatStatsDB    *mongo.Collection
)

func init() {
	db := client.Database("EditGuardainBot")
	blStickersDB = db.Collection("meow_bl_stickers")
	ignoredUsersDB = db.Collection("meow_ignored_users")
	nightmodeDB = db.Collection("meow_nightmode")
	cleanerDB = db.Collection("meow_cleaner")
	fedsDB = db.Collection("meow_feds")
	fedBansDB = db.Collection("meow_fed_bans")
	fedChatsDB = db.Collection("meow_fed_chats")
	groupExtrasDB = db.Collection("meow_group_extras")
	chatStatsDB = db.Collection("meow_chat_stats")

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	CreateIndex(ctx, blStickersDB, bson.D{{Key: "chat_id", Value: 1}}, true)
	CreateIndex(ctx, ignoredUsersDB, bson.D{{Key: "user_id", Value: 1}}, true)
	CreateIndex(ctx, nightmodeDB, bson.D{{Key: "chat_id", Value: 1}}, true)
	CreateIndex(ctx, cleanerDB, bson.D{{Key: "chat_id", Value: 1}}, true)
	CreateIndex(ctx, fedsDB, bson.D{{Key: "fed_id", Value: 1}}, true)
	CreateIndex(ctx, fedBansDB, bson.D{{Key: "fed_id", Value: 1}, {Key: "user_id", Value: 1}}, true)
	CreateIndex(ctx, fedChatsDB, bson.D{{Key: "chat_id", Value: 1}}, true)
	CreateIndex(ctx, groupExtrasDB, bson.D{{Key: "chat_id", Value: 1}}, true)
	CreateIndex(ctx, chatStatsDB, bson.D{{Key: "chat_id", Value: 1}, {Key: "user_id", Value: 1}}, true)
}

// --- Blacklist Stickers ---

type BLStickerConfig struct {
	ChatID   int64    `bson:"chat_id"`
	Stickers []string `bson:"stickers"` // sticker set names or sticker IDs
	Mode     string   `bson:"mode"`
}

func GetBLStickers(chatID int64) BLStickerConfig {
	key := fmt.Sprintf("db_blstickers:%d", chatID)
	if val, ok := config.Cache.Load(key); ok {
		if cfg, valid := val.(BLStickerConfig); valid {
			return cfg
		}
	}
	ctx, cancel := dbCtx()
	defer cancel()
	var cfg BLStickerConfig
	if err := blStickersDB.FindOne(ctx, bson.M{"chat_id": chatID}).Decode(&cfg); err != nil {
		cfg = BLStickerConfig{ChatID: chatID, Mode: "delete"}
	}
	if cfg.Mode == "" {
		cfg.Mode = "delete"
	}
	config.Cache.Store(key, cfg)
	return cfg
}

func AddBLSticker(chatID int64, s string) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := blStickersDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$addToSet": bson.M{"stickers": s}}, options.UpdateOne().SetUpsert(true))
	if err == nil {
		config.Cache.Delete(fmt.Sprintf("db_blstickers:%d", chatID))
	}
	return err
}

func RemoveBLSticker(chatID int64, s string) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := blStickersDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$pull": bson.M{"stickers": s}})
	if err == nil {
		config.Cache.Delete(fmt.Sprintf("db_blstickers:%d", chatID))
	}
	return err
}

func SetBLStickerMode(chatID int64, mode string) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := blStickersDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$set": bson.M{"mode": mode}}, options.UpdateOne().SetUpsert(true))
	if err == nil {
		config.Cache.Delete(fmt.Sprintf("db_blstickers:%d", chatID))
	}
	return err
}

// --- Blacklist Users (Ignored) ---

type IgnoredUser struct {
	UserID int64  `bson:"user_id"`
	Reason string `bson:"reason"`
}

func IgnoreUser(userID int64, reason string) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := ignoredUsersDB.UpdateOne(ctx, bson.M{"user_id": userID}, bson.M{"$set": bson.M{"reason": reason}}, options.UpdateOne().SetUpsert(true))
	return err
}

func UnignoreUser(userID int64) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := ignoredUsersDB.DeleteOne(ctx, bson.M{"user_id": userID})
	return err
}

func IsUserIgnored(userID int64) bool {
	ctx, cancel := dbCtx()
	defer cancel()
	c, err := ignoredUsersDB.CountDocuments(ctx, bson.M{"user_id": userID})
	return err == nil && c > 0
}

func ListIgnoredUsers() []IgnoredUser {
	ctx, cancel := dbCtx()
	defer cancel()
	cur, err := ignoredUsersDB.Find(ctx, bson.M{})
	if err != nil {
		return nil
	}
	defer cur.Close(ctx)
	var out []IgnoredUser
	for cur.Next(ctx) {
		var u IgnoredUser
		if err := cur.Decode(&u); err == nil {
			out = append(out, u)
		}
	}
	return out
}

// --- Nightmode ---

type NightmodeConfig struct {
	ChatID  int64 `bson:"chat_id"`
	Enabled bool  `bson:"enabled"`
	Closed  bool  `bson:"closed"`
}

func SetNightmode(chatID int64, enabled bool) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := nightmodeDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$set": bson.M{"enabled": enabled}}, options.UpdateOne().SetUpsert(true))
	return err
}

func SetNightmodeClosed(chatID int64, closed bool) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := nightmodeDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$set": bson.M{"closed": closed}}, options.UpdateOne().SetUpsert(true))
	return err
}

func GetNightmodeChats() []NightmodeConfig {
	ctx, cancel := dbCtx()
	defer cancel()
	cur, err := nightmodeDB.Find(ctx, bson.M{"enabled": true})
	if err != nil {
		return nil
	}
	defer cur.Close(ctx)
	var out []NightmodeConfig
	for cur.Next(ctx) {
		var c NightmodeConfig
		if err := cur.Decode(&c); err == nil {
			out = append(out, c)
		}
	}
	return out
}

func IsNightmodeEnabled(chatID int64) bool {
	ctx, cancel := dbCtx()
	defer cancel()
	var c NightmodeConfig
	if err := nightmodeDB.FindOne(ctx, bson.M{"chat_id": chatID}).Decode(&c); err != nil {
		return false
	}
	return c.Enabled
}

// --- Bluetext Cleaner ---

type CleanerConfig struct {
	ChatID      int64    `bson:"chat_id"`
	Enabled     bool     `bson:"enabled"`
	IgnoredCmds []string `bson:"ignored_cmds"`
}

func GetCleaner(chatID int64) CleanerConfig {
	key := fmt.Sprintf("db_cleaner:%d", chatID)
	if val, ok := config.Cache.Load(key); ok {
		if cfg, valid := val.(CleanerConfig); valid {
			return cfg
		}
	}
	ctx, cancel := dbCtx()
	defer cancel()
	var c CleanerConfig
	if err := cleanerDB.FindOne(ctx, bson.M{"chat_id": chatID}).Decode(&c); err != nil {
		c = CleanerConfig{ChatID: chatID}
	}
	config.Cache.Store(key, c)
	return c
}

func SetCleanerEnabled(chatID int64, enabled bool) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := cleanerDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$set": bson.M{"enabled": enabled}}, options.UpdateOne().SetUpsert(true))
	if err == nil {
		config.Cache.Delete(fmt.Sprintf("db_cleaner:%d", chatID))
	}
	return err
}

func AddCleanerIgnore(chatID int64, cmd string) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := cleanerDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$addToSet": bson.M{"ignored_cmds": strings.ToLower(cmd)}}, options.UpdateOne().SetUpsert(true))
	if err == nil {
		config.Cache.Delete(fmt.Sprintf("db_cleaner:%d", chatID))
	}
	return err
}

func RemoveCleanerIgnore(chatID int64, cmd string) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := cleanerDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$pull": bson.M{"ignored_cmds": strings.ToLower(cmd)}})
	if err == nil {
		config.Cache.Delete(fmt.Sprintf("db_cleaner:%d", chatID))
	}
	return err
}

// --- Federations ---

type Federation struct {
	FedID   string  `bson:"fed_id"`
	Name    string  `bson:"name"`
	OwnerID int64   `bson:"owner_id"`
	Admins  []int64 `bson:"admins"`
}

type FedBan struct {
	FedID  string `bson:"fed_id"`
	UserID int64  `bson:"user_id"`
	Reason string `bson:"reason"`
	By     int64  `bson:"by"`
}

type FedChat struct {
	ChatID int64  `bson:"chat_id"`
	FedID  string `bson:"fed_id"`
}

func CreateFed(fedID, name string, ownerID int64) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := fedsDB.InsertOne(ctx, Federation{FedID: fedID, Name: name, OwnerID: ownerID})
	return err
}

func GetFed(fedID string) (Federation, bool) {
	ctx, cancel := dbCtx()
	defer cancel()
	var f Federation
	err := fedsDB.FindOne(ctx, bson.M{"fed_id": fedID}).Decode(&f)
	return f, err == nil
}

func DeleteFed(fedID string) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, _ = fedBansDB.DeleteMany(ctx, bson.M{"fed_id": fedID})
	_, _ = fedChatsDB.DeleteMany(ctx, bson.M{"fed_id": fedID})
	_, err := fedsDB.DeleteOne(ctx, bson.M{"fed_id": fedID})
	return err
}

func JoinFed(chatID int64, fedID string) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := fedChatsDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$set": bson.M{"fed_id": fedID}}, options.UpdateOne().SetUpsert(true))
	return err
}

func LeaveFed(chatID int64) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := fedChatsDB.DeleteOne(ctx, bson.M{"chat_id": chatID})
	return err
}

func GetChatFed(chatID int64) (string, bool) {
	ctx, cancel := dbCtx()
	defer cancel()
	var fc FedChat
	if err := fedChatsDB.FindOne(ctx, bson.M{"chat_id": chatID}).Decode(&fc); err != nil || fc.FedID == "" {
		return "", false
	}
	return fc.FedID, true
}

func GetFedChats(fedID string) []int64 {
	ctx, cancel := dbCtx()
	defer cancel()
	cur, err := fedChatsDB.Find(ctx, bson.M{"fed_id": fedID})
	if err != nil {
		return nil
	}
	defer cur.Close(ctx)
	var out []int64
	for cur.Next(ctx) {
		var fc FedChat
		if err := cur.Decode(&fc); err == nil {
			out = append(out, fc.ChatID)
		}
	}
	return out
}

func AddFedBan(fedID string, userID, by int64, reason string) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := fedBansDB.UpdateOne(ctx, bson.M{"fed_id": fedID, "user_id": userID}, bson.M{"$set": bson.M{"reason": reason, "by": by}}, options.UpdateOne().SetUpsert(true))
	return err
}

func RemoveFedBan(fedID string, userID int64) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := fedBansDB.DeleteOne(ctx, bson.M{"fed_id": fedID, "user_id": userID})
	return err
}

func GetFedBan(fedID string, userID int64) (FedBan, bool) {
	ctx, cancel := dbCtx()
	defer cancel()
	var fb FedBan
	err := fedBansDB.FindOne(ctx, bson.M{"fed_id": fedID, "user_id": userID}).Decode(&fb)
	return fb, err == nil
}

// --- Group Extras (AntiChannel, AntiRaid, FSub, Captcha, Chatbot, AutoDemote) ---

type GroupExtras struct {
	ChatID      int64  `bson:"chat_id"`
	AntiChannel bool   `bson:"anti_channel"`
	AntiRaid    bool   `bson:"anti_raid"`
	FSubChannel string `bson:"fsub_channel"`
	Captcha     bool   `bson:"captcha"`
	Chatbot     bool   `bson:"chatbot"`
	ChatbotLang string `bson:"chatbot_lang"`
	AutoDemote  bool   `bson:"auto_demote"`
}

func GetGroupExtras(chatID int64) GroupExtras {
	key := fmt.Sprintf("db_group_extras:%d", chatID)
	if val, ok := config.Cache.Load(key); ok {
		if g, valid := val.(GroupExtras); valid {
			return g
		}
	}
	ctx, cancel := dbCtx()
	defer cancel()
	var g GroupExtras
	if err := groupExtrasDB.FindOne(ctx, bson.M{"chat_id": chatID}).Decode(&g); err != nil {
		g = GroupExtras{ChatID: chatID}
	}
	config.Cache.Store(key, g)
	return g
}

func SetGroupExtraField(chatID int64, field string, val any) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := groupExtrasDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$set": bson.M{field: val}}, options.UpdateOne().SetUpsert(true))
	if err == nil {
		config.Cache.Delete(fmt.Sprintf("db_group_extras:%d", chatID))
	}
	return err
}

// --- Chat Stats ---

type UserChatStat struct {
	ChatID   int64 `bson:"chat_id"`
	UserID   int64 `bson:"user_id"`
	Messages int64 `bson:"messages"`
}

func IncChatStat(chatID, userID int64) {
	ctx, cancel := dbCtx()
	defer cancel()
	_, _ = chatStatsDB.UpdateOne(ctx, bson.M{"chat_id": chatID, "user_id": userID}, bson.M{"$inc": bson.M{"messages": 1}}, options.UpdateOne().SetUpsert(true))
}

func GetUserChatStat(chatID, userID int64) int64 {
	ctx, cancel := dbCtx()
	defer cancel()
	var s UserChatStat
	if err := chatStatsDB.FindOne(ctx, bson.M{"chat_id": chatID, "user_id": userID}).Decode(&s); err != nil {
		return 0
	}
	return s.Messages
}

func GetTopChatStats(chatID int64, limit int64) []UserChatStat {
	ctx, cancel := dbCtx()
	defer cancel()
	opts := options.Find().SetSort(bson.D{{Key: "messages", Value: -1}}).SetLimit(limit)
	cur, err := chatStatsDB.Find(ctx, bson.M{"chat_id": chatID}, opts)
	if err != nil {
		return nil
	}
	defer cur.Close(ctx)
	var out []UserChatStat
	for cur.Next(ctx) {
		var s UserChatStat
		if err := cur.Decode(&s); err == nil {
			out = append(out, s)
		}
	}
	return out
}

func ResetChatStats(chatID int64) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := chatStatsDB.DeleteMany(ctx, bson.M{"chat_id": chatID})
	return err
}
