package types

import (
	"fmt"
	"strings"
	"time"

	"github.com/johansundell/scribble/auth"
)

// Storage backends selectable with STORAGE.
const (
	StorageSQLite    = "sqlite"
	StorageFileMaker = "filemaker"
)

// StorageBackends lists every valid STORAGE value. The service must have a
// constructor for each (see openStore); a test checks that they match.
var StorageBackends = []string{StorageSQLite, StorageFileMaker}

// FileMakerSettings configures STORAGE=filemaker (FMS_* variables).
type FileMakerSettings struct {
	Host     string        `json:"host"`
	Database string        `json:"database"`
	Username string        `json:"username"`
	Password string        `json:"password"`
	Timeout  time.Duration `json:"timeout"`
	LogTable string        `json:"logTable"`
	// CreateLogTable lets startup create LogTable when it doesn't exist
	// (FMS_CREATE_LOG_TABLE, #113).
	CreateLogTable     bool   `json:"createLogTable"`
	CAFile             string `json:"caFile"`
	InsecureSkipVerify bool   `json:"insecureSkipVerify"`
}

// NOTES_REPLICA values: the FileMaker replica of the notes (#66).
const ReplicaFileMaker = "filemaker"

// ReplicaSettings configures the FileMaker replica of the notes
// (NOTES_REPLICA). It connects with the FMS_* settings.
type ReplicaSettings struct {
	Mode         string        `json:"mode"`         // NOTES_REPLICA; empty is off
	NotesTable   string        `json:"notesTable"`   // FMS_NOTES_TABLE
	PendingTable string        `json:"pendingTable"` // FMS_PENDING_TABLE
	InfoTable    string        `json:"infoTable"`    // FMS_INFO_TABLE
	Interval     time.Duration `json:"interval"`     // NOTES_REPLICA_INTERVAL
	// CreateTables lets the sync create the tables that don't exist
	// (FMS_CREATE_REPLICA_TABLES, #185, ADR 14).
	CreateTables bool `json:"createTables"`
}

// Enabled reports whether the replica is turned on.
func (r ReplicaSettings) Enabled() bool { return r.Mode != "" }

// WebSettings configures the web app at /. An empty TOTPSecret turns it
// off.
type WebSettings struct {
	// TOTPSecret is the base32 secret authenticator apps make login codes
	// from (ADR 13).
	TOTPSecret     string        `json:"totpSecret"`     // WEB_TOTP_SECRET
	SessionSecret  string        `json:"sessionSecret"`  // SESSION_SECRET
	SessionTimeout time.Duration `json:"sessionTimeout"` // WEB_SESSION_TIMEOUT
	CookieSecure   bool          `json:"cookieSecure"`   // COOKIE_SECURE
	// LoginHint is plain text shown under the login code field (#168), and
	// SetupHint under the setup page's heading (#220); "" shows nothing.
	LoginHint string `json:"loginHint"` // WEB_LOGIN_HINT
	SetupHint string `json:"setupHint"` // WEB_SETUP_HINT
	// PublicDemo shows the TOTP secret on the login screen and turns off
	// the lock of web login for everyone, for a public demo (#175).
	PublicDemo bool `json:"publicDemo"` // PUBLIC_DEMO
	// LegacyPIN reports that WEB_PIN, which #172 replaced, is still set.
	LegacyPIN bool `json:"-"`
}

// Enabled reports whether the web app is turned on.
func (w WebSettings) Enabled() bool { return w.TOTPSecret != "" }

// minSessionSecret is the shortest SESSION_SECRET accepted.
const minSessionSecret = 32

type AppSettings struct {
	Debug               bool              `json:"debug"`
	Port                string            `json:"port"`
	UseFileSystem       bool              `json:"useFileSystem"`
	Timeout             time.Duration     `json:"timeout"` // TIMEOUT, in whole seconds
	Storage             string            `json:"storage"`
	SetupToken          string            `json:"setupToken"` // SETUP_TOKEN, or AUTH_TOKEN, its old name: opens /totp-setup only (#223)
	SetupTokenWarning   string            `json:"-"`          // logged at startup when AUTH_TOKEN is used
	SqlitePath          string            `json:"sqlitePath"`
	BackupDir           string            `json:"backupDir"`
	BackupRetentionDays int               `json:"backupRetentionDays"`
	FileMaker           FileMakerSettings `json:"filemaker"`
	Replica             ReplicaSettings   `json:"replica"`
	Web                 WebSettings       `json:"web"`
	TrustedProxies      []string          `json:"trustedProxies"` // TRUSTED_PROXIES; empty trusts no proxy
}

// Validate verifies required settings and returns an error when configuration is invalid.
func (s AppSettings) Validate() error {
	if s.Port == "" {
		return fmt.Errorf("PORT must be set")
	}
	if s.Timeout <= 0 {
		return fmt.Errorf("TIMEOUT must be > 0")
	}
	switch s.Storage {
	case StorageSQLite:
	case "mysql":
		return fmt.Errorf("STORAGE=mysql was removed in v2.7.0; use sqlite")
	case StorageFileMaker:
		if err := s.FileMaker.validateConnection("STORAGE=filemaker"); err != nil {
			return err
		}
		if s.FileMaker.LogTable == "" {
			return fmt.Errorf("FMS_LOG_TABLE must not be empty")
		}
	default:
		return fmt.Errorf("STORAGE must be one of %s, got %q", strings.Join(StorageBackends, ", "), s.Storage)
	}
	if err := s.validateReplica(); err != nil {
		return err
	}
	return s.validateWeb()
}

// validateConnection checks the FMS_* connection settings, which when
// names the setting that needs them.
func (fm FileMakerSettings) validateConnection(when string) error {
	if fm.Host == "" || fm.Database == "" || fm.Username == "" || fm.Password == "" {
		return fmt.Errorf("FMS_HOST, FMS_DATABASE, FMS_USERNAME and FMS_PASSWORD must be set when %s", when)
	}
	// Basic auth is sent with every request, so plain HTTP would leak the password.
	if !strings.HasPrefix(fm.Host, "https://") {
		return fmt.Errorf("FMS_HOST must start with https://, got %q", fm.Host)
	}
	if fm.Timeout <= 0 {
		return fmt.Errorf("FMS_TIMEOUT must be a positive duration such as 10s")
	}
	return nil
}

func (s AppSettings) validateReplica() error {
	r := s.Replica
	switch r.Mode {
	case "":
		return nil
	case ReplicaFileMaker:
	default:
		return fmt.Errorf("NOTES_REPLICA must be %s or empty, got %q", ReplicaFileMaker, r.Mode)
	}
	if s.Storage != StorageSQLite {
		return fmt.Errorf("NOTES_REPLICA=filemaker needs STORAGE=sqlite, because SQLite is the master of the notes; got STORAGE=%s", s.Storage)
	}
	if err := s.FileMaker.validateConnection("NOTES_REPLICA=filemaker"); err != nil {
		return err
	}
	if r.NotesTable == "" || r.PendingTable == "" || r.InfoTable == "" {
		return fmt.Errorf("FMS_NOTES_TABLE, FMS_PENDING_TABLE and FMS_INFO_TABLE must not be empty")
	}
	if r.Interval <= 0 {
		return fmt.Errorf("NOTES_REPLICA_INTERVAL must be a positive duration such as 30s")
	}
	return nil
}

// validateWeb checks the web app settings when WEB_TOTP_SECRET is set. The
// messages never include a secret, since they end up in the service log.
func (s AppSettings) validateWeb() error {
	w := s.Web
	if !w.Enabled() {
		return nil
	}
	if _, err := auth.DecodeSecret(w.TOTPSecret); err != nil {
		return fmt.Errorf("WEB_TOTP_SECRET is %v; generate one with: head -c 20 /dev/urandom | base32", err)
	}
	if w.SessionSecret == "" {
		return fmt.Errorf("SESSION_SECRET must be set when WEB_TOTP_SECRET is set; generate one with: openssl rand -base64 33")
	}
	if len(w.SessionSecret) < minSessionSecret {
		return fmt.Errorf("SESSION_SECRET must be at least %d characters; generate one with: openssl rand -base64 33", minSessionSecret)
	}
	if w.SessionSecret == s.SetupToken {
		return fmt.Errorf("SESSION_SECRET must not be the same as SETUP_TOKEN")
	}
	if w.SessionTimeout <= 0 {
		return fmt.Errorf("WEB_SESSION_TIMEOUT must be a positive duration such as 168h")
	}
	return nil
}
