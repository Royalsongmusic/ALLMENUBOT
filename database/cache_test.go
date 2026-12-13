package database

import (
	"fmt"
	"testing"
	"time"

	"main/config"
)

func TestHotPathCacheHits(t *testing.T) {
	const chatID int64 = -100999888777
	const userID int64 = 123456789

	config.Cache.Store(fmt.Sprintf("db_group_extras:%d", chatID), GroupExtras{
		ChatID:  chatID,
		Chatbot: true,
	})
	if ext := GetGroupExtras(chatID); !ext.Chatbot || ext.ChatID != chatID {
		t.Fatalf("expected cached GroupExtras with Chatbot=true, got %+v", ext)
	}

	config.Cache.Store(fmt.Sprintf("db_locks:%d", chatID), map[string]bool{"url": true})
	if locks := GetLocks(chatID); !locks["url"] {
		t.Fatalf("expected cached locks[url]=true, got %+v", locks)
	}

	config.Cache.Store(fmt.Sprintf("db_blacklist:%d", chatID), BlacklistConfig{
		ChatID: chatID,
		Words:  []string{"spam"},
		Mode:   "delete",
	})
	if bl := GetBlacklist(chatID); len(bl.Words) != 1 || bl.Words[0] != "spam" {
		t.Fatalf("expected cached blacklist, got %+v", bl)
	}

	config.Cache.Store(fmt.Sprintf("db_flood:%d", chatID), FloodConfig{
		ChatID: chatID,
		Limit:  5,
		Mode:   "mute",
	})
	if fl := GetFloodConfig(chatID); fl.Limit != 5 || fl.Mode != "mute" {
		t.Fatalf("expected cached flood config, got %+v", fl)
	}

	config.Cache.Store(fmt.Sprintf("db_cleaner:%d", chatID), CleanerConfig{
		ChatID:  chatID,
		Enabled: true,
	})
	if cl := GetCleaner(chatID); !cl.Enabled {
		t.Fatalf("expected cached cleaner config, got %+v", cl)
	}

	config.Cache.Store(fmt.Sprintf("db_afk:%d", userID), AFKStatus{
		UserID: userID,
		Reason: "lunch",
		Since:  time.Now(),
	})
	if afk, ok := GetAFK(userID); !ok || afk.Reason != "lunch" {
		t.Fatalf("expected cached AFK status, got ok=%v %+v", ok, afk)
	}

	config.Cache.Store(fmt.Sprintf("db_elevated:%d", userID), "sudo")
	if role := GetElevatedRole(userID); role != "sudo" {
		t.Fatalf("expected cached elevated role sudo, got %q", role)
	}

	config.Cache.Store(fmt.Sprintf("db_karma_en:%d", chatID), true)
	if !IsKarmaEnabled(chatID) {
		t.Fatalf("expected cached IsKarmaEnabled=true")
	}

	config.Cache.Store(fmt.Sprintf("db_approved:%d:%d", chatID, userID), true)
	if !IsUserApproved(chatID, userID) {
		t.Fatalf("expected cached IsUserApproved=true")
	}

	config.Cache.Store(fmt.Sprintf("db_nsfw_group:%d", chatID), NSFWGroupConfig{
		ChatID:     chatID,
		ToggleScan: true,
	})
	if nsfw := GetNSFWGroupConfig(chatID); !nsfw.ToggleScan {
		t.Fatalf("expected cached NSFWGroupConfig.ToggleScan=true, got %+v", nsfw)
	}
}

func BenchmarkCachedGetGroupExtras(b *testing.B) {
	const chatID int64 = -100999888777
	config.Cache.Store(fmt.Sprintf("db_group_extras:%d", chatID), GroupExtras{ChatID: chatID, Chatbot: true})
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = GetGroupExtras(chatID)
	}
}

func BenchmarkCachedGetLocks(b *testing.B) {
	const chatID int64 = -100999888777
	config.Cache.Store(fmt.Sprintf("db_locks:%d", chatID), map[string]bool{"url": true})
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = GetLocks(chatID)
	}
}

func BenchmarkCachedGetAFK(b *testing.B) {
	const userID int64 = 123456789
	config.Cache.Store(fmt.Sprintf("db_afk:%d", userID), AFKStatus{UserID: userID, Reason: "test"})
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = GetAFK(userID)
	}
}
