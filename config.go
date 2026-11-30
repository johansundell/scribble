package main

import (
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/johansundell/scribble/types"
	"github.com/johansundell/scribble/utils"
	"github.com/joho/godotenv"
)

var settings types.AppSettings

// The login and setup pages' hints when WEB_LOGIN_HINT and WEB_SETUP_HINT
// are unset (#220).
const (
	defaultLoginHint = "Open your authenticator app and enter the 6-digit code for Scribble."
	defaultSetupHint = "Keep the secret private: anyone who has it can log in."
)

// setupToken picks the token that opens /totp-setup (#223): setup
// (SETUP_TOKEN), or else legacy (AUTH_TOKEN, its deprecated old name).
// warning is what to log about the choice, or "".
func setupToken(setup, legacy string) (token, warning string) {
	switch {
	case setup != "" && legacy != "":
		return setup, "SETUP_TOKEN and AUTH_TOKEN are both set; SETUP_TOKEN wins, remove AUTH_TOKEN"
	case legacy != "":
		return legacy, "AUTH_TOKEN is deprecated: rename it SETUP_TOKEN. It only opens /totp-setup; API clients log in with sn login"
	}
	return setup, ""
}

func loadSettings(filenames ...string) {
	// Load or reload .env file (Load preserves already set environment variables)
	if len(filenames) > 0 {
		if err := godotenv.Load(filenames...); err != nil {
			log.Println("No .env file found, using default/environment values")
		}
	} else {
		if err := godotenv.Load(); err != nil {
			if exe, exeErr := os.Executable(); exeErr == nil {
				envPath := filepath.Join(filepath.Dir(exe), ".env")
				if err = godotenv.Load(envPath); err != nil {
					log.Println("No .env file found, using default/environment values")
				}
			} else {
				log.Println("No .env file found, using default/environment values")
			}
		}
	}

	settings = types.AppSettings{}

	settings.Debug, _ = strconv.ParseBool(os.Getenv("DEBUG"))
	settings.Port = os.Getenv("PORT")
	if settings.Port == "" {
		settings.Port = ":8080"
	}
	settings.UseFileSystem, _ = strconv.ParseBool(os.Getenv("USE_FILE_SYSTEM"))

	timeoutStr := os.Getenv("TIMEOUT")
	if timeoutStr != "" {
		// TIMEOUT is whole seconds; an invalid value becomes 0, which Validate rejects.
		seconds, _ := strconv.Atoi(timeoutStr)
		settings.Timeout = time.Duration(seconds) * time.Second
	} else {
		settings.Timeout = 15 * time.Second
	}

	settings.Storage = strings.ToLower(strings.TrimSpace(os.Getenv("STORAGE")))
	if settings.Storage == "" {
		settings.Storage = types.StorageSQLite
	}
	settings.SqlitePath = os.Getenv("SQLITE_PATH")
	if settings.SqlitePath == "" {
		settings.SqlitePath = filepath.Join(utils.GetBinaryBasePath(), nameOfService+".db")
	}
	settings.BackupDir = os.Getenv("BACKUP_DIR")
	settings.BackupRetentionDays = 7
	if v := os.Getenv("RETENTION_DAYS"); v != "" {
		settings.BackupRetentionDays, _ = strconv.Atoi(v)
	}
	settings.SetupToken, settings.SetupTokenWarning = setupToken(os.Getenv("SETUP_TOKEN"), os.Getenv("AUTH_TOKEN"))

	settings.FileMaker.Host = os.Getenv("FMS_HOST")
	settings.FileMaker.Database = os.Getenv("FMS_DATABASE")
	settings.FileMaker.Username = os.Getenv("FMS_USERNAME")
	settings.FileMaker.Password = os.Getenv("FMS_PASSWORD")
	settings.FileMaker.Timeout = 10 * time.Second
	if v := os.Getenv("FMS_TIMEOUT"); v != "" {
		// An invalid value becomes 0, which Validate rejects.
		settings.FileMaker.Timeout, _ = time.ParseDuration(v)
	}
	settings.FileMaker.LogTable = os.Getenv("FMS_LOG_TABLE")
	if settings.FileMaker.LogTable == "" {
		settings.FileMaker.LogTable = "Logs"
	}
	settings.FileMaker.CreateLogTable, _ = strconv.ParseBool(os.Getenv("FMS_CREATE_LOG_TABLE"))
	settings.FileMaker.CAFile = os.Getenv("FMS_CA_FILE")
	settings.FileMaker.InsecureSkipVerify, _ = strconv.ParseBool(os.Getenv("FMS_INSECURE_SKIP_VERIFY"))

	settings.Replica.Mode = strings.ToLower(strings.TrimSpace(os.Getenv("NOTES_REPLICA")))
	settings.Replica.NotesTable = envOr("FMS_NOTES_TABLE", "Notes")
	settings.Replica.PendingTable = envOr("FMS_PENDING_TABLE", "PendingEdits")
	settings.Replica.InfoTable = envOr("FMS_INFO_TABLE", "ScribbleInfo")
	settings.Replica.CreateTables, _ = strconv.ParseBool(os.Getenv("FMS_CREATE_REPLICA_TABLES"))
	settings.Replica.Interval = 30 * time.Second
	if v := os.Getenv("NOTES_REPLICA_INTERVAL"); v != "" {
		// An invalid value becomes 0, which Validate rejects.
		settings.Replica.Interval, _ = time.ParseDuration(v)
	}

	settings.Web.TOTPSecret = strings.TrimSpace(os.Getenv("WEB_TOTP_SECRET"))
	settings.Web.LegacyPIN = os.Getenv("WEB_PIN") != ""
	settings.Web.SessionSecret = os.Getenv("SESSION_SECRET")
	settings.Web.LoginHint = hintEnv("WEB_LOGIN_HINT", defaultLoginHint)
	settings.Web.SetupHint = hintEnv("WEB_SETUP_HINT", defaultSetupHint)
	settings.Web.PublicDemo, _ = strconv.ParseBool(os.Getenv("PUBLIC_DEMO"))
	settings.Web.SessionTimeout = 168 * time.Hour
	if v := os.Getenv("WEB_SESSION_TIMEOUT"); v != "" {
		// An invalid value becomes 0, which Validate rejects.
		settings.Web.SessionTimeout, _ = time.ParseDuration(v)
	}
	settings.Web.CookieSecure = true
	if v, err := strconv.ParseBool(os.Getenv("COOKIE_SECURE")); err == nil {
		settings.Web.CookieSecure = v
	}
	for _, p := range strings.Split(os.Getenv("TRUSTED_PROXIES"), ",") {
		if p = strings.TrimSpace(p); p != "" {
			settings.TrustedProxies = append(settings.TrustedProxies, p)
		}
	}
}

// hintEnv returns the environment variable key without surrounding spaces,
// or def when it is unset. Set but empty gives "", which hides the hint.
func hintEnv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		return strings.TrimSpace(v)
	}
	return def
}

// envOr returns the environment variable key, or def when it is unset or
// empty.
func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
