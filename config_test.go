package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/johansundell/scribble/types"
	"github.com/johansundell/scribble/utils"
)

func unsetEnv(keys ...string) func() {
	orig := make(map[string]string)
	has := make(map[string]bool)
	for _, k := range keys {
		if v, ok := os.LookupEnv(k); ok {
			orig[k] = v
			has[k] = true
		}
		os.Unsetenv(k)
	}
	return func() {
		for _, k := range keys {
			if has[k] {
				os.Setenv(k, orig[k])
			} else {
				os.Unsetenv(k)
			}
		}
	}
}

func TestLoadSettings(t *testing.T) {
	defer unsetEnv("PORT", "DEBUG")()

	// Create a temporary env file
	tmpEnv, err := os.CreateTemp("", ".env.*")
	if err != nil {
		t.Fatalf("Failed to create temp env file: %v", err)
	}
	defer os.Remove(tmpEnv.Name())

	_, err = tmpEnv.WriteString("PORT=:9999\nDEBUG=false\n")
	if err != nil {
		t.Fatalf("Failed to write to temp env file: %v", err)
	}
	tmpEnv.Close()

	loadSettings(tmpEnv.Name())

	if settings.Port != ":9999" {
		t.Errorf("expected settings.Port :9999, got %s", settings.Port)
	}
	if settings.Debug != false {
		t.Errorf("expected settings.Debug false, got %v", settings.Debug)
	}

	// Restore original settings
	loadSettings()
}

func TestLoadSettings_Precedence(t *testing.T) {
	t.Setenv("PORT", ":8888") // Real environment

	tmpEnv, err := os.CreateTemp("", ".env.*")
	if err != nil {
		t.Fatalf("Failed to create temp env file: %v", err)
	}
	defer os.Remove(tmpEnv.Name())

	_, err = tmpEnv.WriteString("PORT=:9999\n") // .env file
	if err != nil {
		t.Fatalf("Failed to write to temp env file: %v", err)
	}
	tmpEnv.Close()

	loadSettings(tmpEnv.Name())

	if settings.Port != ":8888" {
		t.Errorf("expected settings.Port :8888 (real env wins), got %s", settings.Port)
	}
}

// SETUP_TOKEN opens /totp-setup; AUTH_TOKEN is its deprecated old name
// (#223). SETUP_TOKEN wins when both are set.
func TestSetupToken(t *testing.T) {
	tests := []struct {
		name, setup, legacy, want, warning string
	}{
		{"neither", "", "", "", ""},
		{"SETUP_TOKEN", "new", "", "new", ""},
		{"AUTH_TOKEN", "", "old", "old", "AUTH_TOKEN is deprecated"},
		{"both", "new", "old", "new", "SETUP_TOKEN wins"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, warning := setupToken(tc.setup, tc.legacy)
			if got != tc.want {
				t.Errorf("token = %q, want %q", got, tc.want)
			}
			if tc.warning == "" && warning != "" || !strings.Contains(warning, tc.warning) {
				t.Errorf("warning = %q, want one with %q", warning, tc.warning)
			}
		})
	}
}

func TestLoadSettings_SetupTokenFromEnv(t *testing.T) {
	defer loadSettings() // after the environment is restored
	defer unsetEnv("AUTH_TOKEN", "SETUP_TOKEN")()
	os.Setenv("SETUP_TOKEN", "new")
	os.Setenv("AUTH_TOKEN", "old")

	loadSettings(filepath.Join(t.TempDir(), "none.env"))
	if settings.SetupToken != "new" || settings.SetupTokenWarning == "" {
		t.Errorf("SetupToken = %q, warning %q; want new and a warning", settings.SetupToken, settings.SetupTokenWarning)
	}
}

func TestLoadSettings_NoDefaultSetupToken(t *testing.T) {
	defer unsetEnv("AUTH_TOKEN", "SETUP_TOKEN", "PORT")()

	tmpEnv, err := os.CreateTemp("", ".env.*")
	if err != nil {
		t.Fatalf("Failed to create temp env file: %v", err)
	}
	defer os.Remove(tmpEnv.Name())

	_, err = tmpEnv.WriteString("PORT=:9999\n")
	if err != nil {
		t.Fatalf("Failed to write to temp env file: %v", err)
	}
	tmpEnv.Close()

	loadSettings(tmpEnv.Name())

	if settings.SetupToken != "" {
		t.Errorf("expected empty settings.SetupToken, got %q", settings.SetupToken)
	}

	// Restore original settings
	loadSettings()
}

func TestLoadSettings_SqlitePath(t *testing.T) {
	testPath := func(t *testing.T, content string) string {
		defer unsetEnv("SQLITE_PATH")()
		tmpEnv, err := os.CreateTemp("", ".env.*")
		if err != nil {
			t.Fatalf("Failed to create temp env file: %v", err)
		}
		defer os.Remove(tmpEnv.Name())

		if _, err := tmpEnv.WriteString(content); err != nil {
			t.Fatalf("Failed to write to temp env file: %v", err)
		}
		tmpEnv.Close()

		loadSettings(tmpEnv.Name())
		return settings.SqlitePath
	}

	t.Run("custom sqlite path", func(t *testing.T) {
		tmpDir := t.TempDir()
		customPath := filepath.Join(tmpDir, "app.db")
		got := testPath(t, "SQLITE_PATH="+customPath+"\n")
		if got != customPath {
			t.Errorf("expected settings.SqlitePath %q, got %q", customPath, got)
		}
	})

	t.Run("default sqlite path when unset", func(t *testing.T) {
		got := testPath(t, "DEBUG=true\n")
		expected := filepath.Join(utils.GetBinaryBasePath(), nameOfService+".db")
		if got != expected {
			t.Errorf("expected default settings.SqlitePath %q, got %q", expected, got)
		}
	})
}

func TestLoadSettings_Storage(t *testing.T) {
	loadWith := func(t *testing.T, content string) string {
		defer unsetEnv("STORAGE")()
		tmpEnv, err := os.CreateTemp("", ".env.*")
		if err != nil {
			t.Fatalf("Failed to create temp env file: %v", err)
		}
		defer os.Remove(tmpEnv.Name())
		if _, err := tmpEnv.WriteString(content); err != nil {
			t.Fatalf("Failed to write to temp env file: %v", err)
		}
		tmpEnv.Close()

		loadSettings(tmpEnv.Name())
		return settings.Storage
	}
	defer loadSettings()

	if got := loadWith(t, "PORT=:9999\n"); got != types.StorageSQLite {
		t.Errorf("expected default storage %q, got %q", types.StorageSQLite, got)
	}
	if got := loadWith(t, "STORAGE= FileMaker \n"); got != types.StorageFileMaker {
		t.Errorf("expected STORAGE to be trimmed and lower-cased to %q, got %q", types.StorageFileMaker, got)
	}
	if got := loadWith(t, "STORAGE=postgres\n"); got != "postgres" {
		t.Errorf("expected unknown storage to be kept for validation, got %q", got)
	}
	if err := settings.Validate(); err == nil {
		t.Error("expected Validate to reject an unknown STORAGE")
	}
}

func TestLoadSettings_FileMaker(t *testing.T) {
	load := func(t *testing.T, content string) types.FileMakerSettings {
		defer unsetEnv("FMS_HOST", "FMS_DATABASE", "FMS_USERNAME", "FMS_PASSWORD", "FMS_TIMEOUT", "FMS_LOG_TABLE", "FMS_CA_FILE", "FMS_INSECURE_SKIP_VERIFY", "FMS_CREATE_LOG_TABLE", "STORAGE")()
		tmpEnv, err := os.CreateTemp("", ".env.*")
		if err != nil {
			t.Fatalf("Failed to create temp env file: %v", err)
		}
		defer os.Remove(tmpEnv.Name())
		tmpEnv.WriteString(content)
		tmpEnv.Close()
		loadSettings(tmpEnv.Name())
		return settings.FileMaker
	}
	defer loadSettings()

	fm := load(t, "PORT=:9999\n")
	if fm.Timeout != 10*time.Second || fm.LogTable != "Logs" || fm.InsecureSkipVerify || fm.CreateLogTable {
		t.Errorf("unexpected defaults: %+v", fm)
	}

	fm = load(t, "STORAGE=filemaker\nFMS_HOST=https://fms.example.com\nFMS_DATABASE=Logging\nFMS_USERNAME=u\nFMS_PASSWORD=p\nFMS_TIMEOUT=3s\nFMS_LOG_TABLE=ServiceLogs\nFMS_CA_FILE=/etc/ca.pem\nFMS_INSECURE_SKIP_VERIFY=true\nFMS_CREATE_LOG_TABLE=true\n")
	want := types.FileMakerSettings{Host: "https://fms.example.com", Database: "Logging", Username: "u", Password: "p", Timeout: 3 * time.Second, LogTable: "ServiceLogs", CAFile: "/etc/ca.pem", InsecureSkipVerify: true, CreateLogTable: true}
	if fm != want {
		t.Errorf("expected %+v, got %+v", want, fm)
	}
	if err := settings.Validate(); err != nil {
		t.Errorf("expected loaded FileMaker settings to validate, got %v", err)
	}

	if fm = load(t, "FMS_TIMEOUT=soon\n"); fm.Timeout != 0 {
		t.Errorf("expected an invalid FMS_TIMEOUT to become 0 for Validate to reject, got %v", fm.Timeout)
	}
}

func TestLoadSettings_Replica(t *testing.T) {
	load := func(t *testing.T, content string) types.ReplicaSettings {
		defer unsetEnv("NOTES_REPLICA", "FMS_NOTES_TABLE", "FMS_PENDING_TABLE", "FMS_INFO_TABLE", "NOTES_REPLICA_INTERVAL", "FMS_CREATE_REPLICA_TABLES")()
		tmpEnv, err := os.CreateTemp("", ".env.*")
		if err != nil {
			t.Fatalf("Failed to create temp env file: %v", err)
		}
		defer os.Remove(tmpEnv.Name())
		tmpEnv.WriteString(content)
		tmpEnv.Close()
		loadSettings(tmpEnv.Name())
		return settings.Replica
	}
	defer loadSettings()

	want := types.ReplicaSettings{NotesTable: "Notes", PendingTable: "PendingEdits", InfoTable: "ScribbleInfo", Interval: 30 * time.Second}
	if r := load(t, "PORT=:9999\n"); r != want {
		t.Errorf("defaults: expected %+v, got %+v", want, r)
	}
	want = types.ReplicaSettings{Mode: "filemaker", NotesTable: "N", PendingTable: "P", InfoTable: "I", Interval: time.Minute, CreateTables: true}
	if r := load(t, "NOTES_REPLICA= FileMaker \nFMS_NOTES_TABLE=N\nFMS_PENDING_TABLE=P\nFMS_INFO_TABLE=I\nNOTES_REPLICA_INTERVAL=1m\nFMS_CREATE_REPLICA_TABLES=true\n"); r != want {
		t.Errorf("expected %+v, got %+v", want, r)
	}
	if r := load(t, "NOTES_REPLICA_INTERVAL=often\n"); r.Interval != 0 {
		t.Errorf("expected an invalid NOTES_REPLICA_INTERVAL to become 0 for Validate to reject, got %v", r.Interval)
	}
}

func TestLoadSettings_Timeout(t *testing.T) {
	load := func(content string) time.Duration {
		defer unsetEnv("TIMEOUT")()
		tmpEnv, err := os.CreateTemp("", ".env.*")
		if err != nil {
			t.Fatalf("Failed to create temp env file: %v", err)
		}
		defer os.Remove(tmpEnv.Name())
		tmpEnv.WriteString(content)
		tmpEnv.Close()
		loadSettings(tmpEnv.Name())
		return settings.Timeout
	}
	defer loadSettings()

	if got := load("PORT=:9999\n"); got != 15*time.Second {
		t.Errorf("expected default TIMEOUT 15s, got %v", got)
	}
	if got := load("TIMEOUT=20\n"); got != 20*time.Second {
		t.Errorf("expected TIMEOUT=20 to mean 20s, got %v", got)
	}
	if got := load("TIMEOUT=soon\n"); got != 0 {
		t.Errorf("expected an invalid TIMEOUT to become 0 for Validate to reject, got %v", got)
	}
}

func TestLoadSettings_Web(t *testing.T) {
	load := func(content string) types.AppSettings {
		defer unsetEnv("WEB_PIN", "WEB_TOTP_SECRET", "SESSION_SECRET", "WEB_SESSION_TIMEOUT", "TRUSTED_PROXIES", "COOKIE_SECURE", "WEB_LOGIN_HINT", "WEB_SETUP_HINT", "PUBLIC_DEMO")()
		tmpEnv, err := os.CreateTemp("", ".env.*")
		if err != nil {
			t.Fatalf("Failed to create temp env file: %v", err)
		}
		defer os.Remove(tmpEnv.Name())
		tmpEnv.WriteString(content)
		tmpEnv.Close()
		loadSettings(tmpEnv.Name())
		return settings
	}
	defer loadSettings()

	got := load("PORT=:9999\n")
	if got.Web.TOTPSecret != "" || got.Web.LegacyPIN || got.Web.SessionTimeout != 168*time.Hour || !got.Web.CookieSecure || len(got.TrustedProxies) != 0 {
		t.Errorf("defaults: Web = %+v, TrustedProxies = %q", got.Web, got.TrustedProxies)
	}
	if got.Web.PublicDemo {
		t.Error("PUBLIC_DEMO defaults to true")
	}

	got = load("WEB_TOTP_SECRET=GEZDGNBVGY3TQOJQ\nSESSION_SECRET=s3cret\nWEB_SESSION_TIMEOUT=12h\nTRUSTED_PROXIES= 127.0.0.1, 10.0.0.0/8 ,\nCOOKIE_SECURE=false\n")
	if got.Web.TOTPSecret != "GEZDGNBVGY3TQOJQ" || got.Web.SessionSecret != "s3cret" || got.Web.SessionTimeout != 12*time.Hour || got.Web.CookieSecure {
		t.Errorf("loaded Web = %+v", got.Web)
	}
	if len(got.TrustedProxies) != 2 || got.TrustedProxies[0] != "127.0.0.1" || got.TrustedProxies[1] != "10.0.0.0/8" {
		t.Errorf("TrustedProxies = %q", got.TrustedProxies)
	}

	// WEB_PIN (before #172) no longer turns the web app on, but is noticed
	// so the service can say why the web app is off.
	if got := load("WEB_PIN=123456\n"); got.Web.Enabled() || !got.Web.LegacyPIN {
		t.Errorf("WEB_PIN alone: Web = %+v, want off with LegacyPIN", got.Web)
	}
	if got := load("WEB_SESSION_TIMEOUT=soon\n"); got.Web.SessionTimeout != 0 {
		t.Errorf("expected an invalid WEB_SESSION_TIMEOUT to become 0 for Validate to reject, got %v", got.Web.SessionTimeout)
	}
	if got := load("COOKIE_SECURE=nope\n"); !got.Web.CookieSecure {
		t.Error("expected an invalid COOKIE_SECURE to keep the safe default true")
	}
	if got := load("WEB_LOGIN_HINT=\"  Demo: log in with code 123456.  \"\n"); got.Web.LoginHint != "Demo: log in with code 123456." {
		t.Errorf("WEB_LOGIN_HINT: LoginHint = %q, want it trimmed", got.Web.LoginHint)
	}
	if got := load("WEB_LOGIN_HINT=\"   \"\n"); got.Web.LoginHint != "" {
		t.Errorf("a blank WEB_LOGIN_HINT: LoginHint = %q, want none", got.Web.LoginHint)
	}
	// Unset gives the default text, set gives that value and set but
	// empty hides the hint (#220).
	for _, tc := range []struct {
		env, want string
	}{
		{"PORT=:9999\n", defaultSetupHint},
		{"WEB_SETUP_HINT=\" Ask the admin for the token. \"\n", "Ask the admin for the token."},
		{"WEB_SETUP_HINT=\n", ""},
	} {
		if got := load(tc.env); got.Web.SetupHint != tc.want {
			t.Errorf("%q: SetupHint = %q, want %q", tc.env, got.Web.SetupHint, tc.want)
		}
	}
	if got := load("PORT=:9999\n"); got.Web.LoginHint != defaultLoginHint {
		t.Errorf("no WEB_LOGIN_HINT: LoginHint = %q, want the default %q", got.Web.LoginHint, defaultLoginHint)
	}
	if got := load("WEB_LOGIN_HINT=\n"); got.Web.LoginHint != "" {
		t.Errorf("an empty WEB_LOGIN_HINT: LoginHint = %q, want none", got.Web.LoginHint)
	}
	// A public demo keeps the login hint (#220).
	if got := load("PUBLIC_DEMO=true\n"); got.Web.LoginHint != defaultLoginHint {
		t.Errorf("PUBLIC_DEMO=true: LoginHint = %q, want the default", got.Web.LoginHint)
	}
	if got := load("PUBLIC_DEMO=true\n"); !got.Web.PublicDemo {
		t.Error("PUBLIC_DEMO=true: PublicDemo = false")
	}
	if got := load("PUBLIC_DEMO=nope\n"); got.Web.PublicDemo {
		t.Error("an invalid PUBLIC_DEMO turned the public demo on")
	}
}
