package database

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"main/config"
)

var (
	nsfwCacheDB  *mongo.Collection
	nsfwGroupsDB *mongo.Collection
)

func init() {
	db := client.Database("EditGuardainBot")
	nsfwCacheDB = db.Collection("meow_nsfw_cache")
	nsfwGroupsDB = db.Collection("meow_nsfw_groups")

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	CreateIndex(ctx, nsfwCacheDB, bson.D{{Key: "media_id", Value: 1}}, true)
	CreateIndex(ctx, nsfwGroupsDB, bson.D{{Key: "chat_id", Value: 1}}, true)
}

type NSFWScores struct {
	Porn     float64 `bson:"porn"`
	Hentai   float64 `bson:"hentai"`
	Sexy     float64 `bson:"sexy"`
	Neutral  float64 `bson:"neutral"`
	Drawings float64 `bson:"drawings"`
}

type NSFWCacheDoc struct {
	MediaID string     `bson:"media_id"`
	Results NSFWScores `bson:"results"`
	SFW     bool       `bson:"sfw"`
}

type NSFWGroupConfig struct {
	ChatID       int64   `bson:"chat_id"`
	ToggleScan   bool    `bson:"toggle_scan"`
	ToggleNotify bool    `bson:"toggle_notify"`
	ScanAdmins   bool    `bson:"scan_admins"`
	FreeUsers    []int64 `bson:"free_users"`
}

func GetNSFWCache(mediaID string) (NSFWCacheDoc, bool) {
	ctx, cancel := dbCtx()
	defer cancel()
	var doc NSFWCacheDoc
	err := nsfwCacheDB.FindOne(ctx, bson.M{"media_id": mediaID}).Decode(&doc)
	return doc, err == nil
}

func SaveNSFWCache(doc NSFWCacheDoc) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := nsfwCacheDB.UpdateOne(ctx, bson.M{"media_id": doc.MediaID}, bson.M{"$set": doc}, options.UpdateOne().SetUpsert(true))
	return err
}

func SetNSFWOverride(mediaID string, sfw bool) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := nsfwCacheDB.UpdateOne(ctx, bson.M{"media_id": mediaID}, bson.M{"$set": bson.M{"sfw": sfw}}, options.UpdateOne().SetUpsert(true))
	return err
}

func GetNSFWGroupConfig(chatID int64) NSFWGroupConfig {
	key := fmt.Sprintf("db_nsfw_group:%d", chatID)
	if val, ok := config.Cache.Load(key); ok {
		if cfg, valid := val.(NSFWGroupConfig); valid {
			return cfg
		}
	}
	ctx, cancel := dbCtx()
	defer cancel()
	var cfg NSFWGroupConfig
	if err := nsfwGroupsDB.FindOne(ctx, bson.M{"chat_id": chatID}).Decode(&cfg); err != nil {
		cfg = NSFWGroupConfig{ChatID: chatID}
	}
	config.Cache.Store(key, cfg)
	return cfg
}

func SetNSFWGroupBool(chatID int64, field string, val bool) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := nsfwGroupsDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$set": bson.M{field: val}}, options.UpdateOne().SetUpsert(true))
	if err == nil {
		config.Cache.Delete(fmt.Sprintf("db_nsfw_group:%d", chatID))
	}
	return err
}

func AddNSFWFreeUser(chatID, userID int64) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := nsfwGroupsDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$addToSet": bson.M{"free_users": userID}}, options.UpdateOne().SetUpsert(true))
	if err == nil {
		config.Cache.Delete(fmt.Sprintf("db_nsfw_group:%d", chatID))
	}
	return err
}

func RemoveNSFWFreeUser(chatID, userID int64) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := nsfwGroupsDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$pull": bson.M{"free_users": userID}})
	if err == nil {
		config.Cache.Delete(fmt.Sprintf("db_nsfw_group:%d", chatID))
	}
	return err
}

func ClearNSFWFreeUsers(chatID int64) error {
	ctx, cancel := dbCtx()
	defer cancel()
	_, err := nsfwGroupsDB.UpdateOne(ctx, bson.M{"chat_id": chatID}, bson.M{"$set": bson.M{"free_users": []int64{}}})
	if err == nil {
		config.Cache.Delete(fmt.Sprintf("db_nsfw_group:%d", chatID))
	}
	return err
}
