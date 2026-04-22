package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Headless   bool
	TimeoutMS  float64
	MaxResults int
}

func Load() Config {
	_ = godotenv.Load()

	headless := true
	if strings.ToLower(os.Getenv("HEADLESS")) == "false" {
		headless = false
	}

	timeout, _ := strconv.ParseFloat(os.Getenv("TIMEOUT"), 64)
	if timeout == 0 {
		timeout = 30000
	}

	maxResults, _ := strconv.Atoi(os.Getenv("MAX_RESULTS"))
	if maxResults == 0 {
		maxResults = 60
	}

	return Config{
		Headless:   headless,
		TimeoutMS:  timeout,
		MaxResults: maxResults,
	}
}
