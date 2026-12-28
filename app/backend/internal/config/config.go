package config

import (
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/go-rod/rod/lib/launcher"
)

// Config holds all runtime settings, overridable via environment variables.
type Config struct {
	Addr             string // HTTP listen address
	DownloadDir      string // raiz onde os mangás são salvos
	BrowserBin       string // caminho do Chromium (vazio = rod baixa o seu)
	Headless         bool
	UserAgent        string        // força um UA (vazio = descobre o do navegador)
	MaxWorkers       int           // downloads de capítulos em paralelo
	DataDir          string        // onde fica o banco do histórico (SQLite)
	ChapterDelay     time.Duration // espera base entre capítulos (throttle anti rate-limit)
	BatchSize        int           // capítulos por lote antes da pausa longa
	BatchPause       time.Duration // pausa longa entre lotes
	HistoryRetention time.Duration // poda jobs finalizados mais velhos no boot (0 = nunca)
}

// Load builds a Config from defaults + environment overrides.
func Load() Config {
	home, _ := os.UserHomeDir()
	c := Config{
		Addr:             env("MM_ADDR", "127.0.0.1:8080"),
		DownloadDir:      env("MM_DOWNLOAD_DIR", filepath.Join(home, "Downloads")),
		BrowserBin:       env("MM_BROWSER_BIN", defaultBrowserBin()),
		Headless:         env("MM_HEADLESS", "true") != "false",
		UserAgent:        os.Getenv("MM_USER_AGENT"),
		MaxWorkers:       2,
		DataDir:          env("MM_DATA_DIR", filepath.Join(home, ".meumanga")),
		ChapterDelay:     time.Duration(envInt("MM_CHAPTER_DELAY_MS", 8000)) * time.Millisecond,
		BatchSize:        envInt("MM_BATCH_SIZE", 5),
		BatchPause:       time.Duration(envInt("MM_BATCH_PAUSE_MS", 90000)) * time.Millisecond,
		HistoryRetention: time.Duration(envInt("MM_HISTORY_RETENTION_DAYS", 30)) * 24 * time.Hour,
	}
	return c
}

// envInt lê um inteiro de uma variável de ambiente, com fallback.
func envInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

// defaultBrowserBin usa o Chrome/Edge/Brave/Chromium já instalado, se houver;
// vazio faz o rod baixar o Chromium dele na primeira vez.
func defaultBrowserBin() string {
	if p, ok := launcher.LookPath(); ok {
		return p
	}
	return ""
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
