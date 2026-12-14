package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

var (
	ApiId    int32
	ApiHash  string
	LoggerId int64
	OwnerId  []int64
	MongoUri string

	StartImage string

	Token     string
	StartTime time.Time

	SupportChat    string
	SupportChannel string

	WebAppUrl string

	ChatbotApiUrl string
	ChatbotApiKey string
	ChatbotModel  string
)

func init() {
	godotenv.Load()
	StartTime = time.Now()
	isTest := strings.HasSuffix(os.Args[0], ".test")

	parseToInt64 := func(val string) int64 {
		if val == "" {
			return 0
		}
		parsed, err := strconv.ParseInt(val, 10, 64)
		if err != nil {
			panic(fmt.Sprintf("Error parsing int64: %v", err))
		}
		return parsed
	}

	ApiId = int32(Getenv("API_ID", "", parseToInt64))
	ApiHash = Getenv[string]("API_HASH", "", nil)
	Token = Getenv[string]("TOKEN", "", nil)

	StartImage = Getenv[string](
		"START_IMG_GIF",
		"https://files.catbox.moe/w7qaj7.jpg",
		nil,
	)

	LoggerId = Getenv("LOGGER_ID", "", parseToInt64)
	MongoUri = Getenv[string]("MONGO_DB_URI", "", nil)
	SupportChannel = Getenv[string]("SUPPORT_CHANNEL", "https://t.me/ll_ROYAL_ABOUT_ll", nil)
	SupportChat = Getenv[string]("SUPPORT_CHAT", "https://t.me/hot_dpz_stor", nil)
	WebAppUrl = Getenv[string]("WEB_APP_URL", "", nil)

	ChatbotApiUrl = Getenv[string]("CHATBOT_API_URL", "https://chatbot.riteshyt.in/api/chat", nil)
	ChatbotApiKey = Getenv[string]("CHATBOT_API_KEY", "ritesh-8179b3a5da99f300be2d50e1e9789729", nil)
	ChatbotModel = Getenv[string]("CHATBOT_MODEL", "openai", nil)

	OwnerId = Getenv("OWNER_ID", "", func(key string) []int64 {
		var ids []int64
		for _, k := range strings.Fields(key) {
			ids = append(ids, parseToInt64(k))
		}
		return ids
	})

	if isTest {
		if MongoUri == "" {
			MongoUri = "mongodb://localhost:27017"
		}
		return
	}

	if ApiId == 0 {
		PrintAndExit("API_ID variable is empty, please fill it")
	}
	if ApiHash == "" {
		PrintAndExit("API_HASH variable is empty, please fill it")
	}
	if Token == "" {
		PrintAndExit("TOKEN variable is empty, please fill it")
	}
	if MongoUri == "" {
		PrintAndExit("MONGO_DB_URI variable is empty, please fill it")
	}
	if LoggerId == 0 {
		PrintAndExit("LOGGER_ID variable is empty, please fill it")
	}
	if len(OwnerId) == 0 {
		PrintAndExit("OWNER_ID variable is empty, please fill it")
	}
}

func Getenv[T any](key, defaultValue string, convert func(string) T) T {
	value := defaultValue
	if envValue, exists := os.LookupEnv(key); exists {
		value = envValue
	}

	if convert != nil {
		return convert(value)
	}

	return any(value).(T)
}

func PrintAndExit(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(1)
}
