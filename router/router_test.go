package router_test

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gin-gonic/gin"
	"github.com/johansundell/scribble/handlers"
	"github.com/johansundell/scribble/router"
	"github.com/johansundell/scribble/router/routertest"
	"github.com/johansundell/scribble/store"
	"github.com/johansundell/scribble/types"
)

func TestAuthCheck(t *testing.T) {
	gin.SetMode(gin.TestMode)

	settings := types.AppSettings{}
	tokens := routertest.Token("secret-token")

	tmpFile := filepath.Join(t.TempDir(), "test_router_auth.db")

	s, err := store.NewSQLite(tmpFile)
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer s.Close()

	h := mustNewHandler(t, s, false, fstest.MapFS{}, "test", "dev")

	r, err := router.NewRouter(router.Config{
		Handler:  h,
		LogSink:  &recordingSink{},
		Settings: settings,
		Tokens:   tokens,
		Assets:   fstest.MapFS{},
		Version:  "dev",
	})
	if err != nil {
		t.Fatalf("NewRouter failed: %v", err)
	}

	tests := []struct {
		name       string
		authHeader string
		body       string
		wantStatus int
	}{
		{
			name:       "Missing Auth Header",
			authHeader: "",
			body:       `{"test":"data"}`,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "Invalid Auth Header",
			authHeader: "wrong-token",
			body:       `{"test":"data"}`,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "Token Without Bearer",
			authHeader: "secret-token",
			body:       `{"test":"data"}`,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "Valid Bearer Auth Header",
			authHeader: "Bearer secret-token",
			body:       `{"test":"data"}`,
			wantStatus: http.StatusOK,
		},
		{
			name:       "Valid Auth With Invalid JSON",
			authHeader: "Bearer secret-token",
			body:       `{invalid`,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req, _ := http.NewRequest("POST", "/pong", bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			if tc.authHeader != "" {
				req.Header.Set("Authorization", tc.authHeader)
			}
			r.ServeHTTP(w, req)

			if w.Code != tc.wantStatus {
				t.Errorf("Expected status %d, got %d", tc.wantStatus, w.Code)
			}
		})
	}
}

func TestStartupAuthValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// No token validator and no OAuth, but default routes contain protected
	// routes (Pong, GetLogs): there is no static API token (#223).
	settings := types.AppSettings{}

	mockStore := tempStore(t)
	h := mustNewHandler(t, mockStore, false, fstest.MapFS{}, "test", "dev")

	_, err := router.NewRouter(router.Config{
		Handler:  h,
		LogSink:  &recordingSink{},
		Settings: settings,
	})
	if err == nil {
		t.Fatalf("Expected NewRouter to fail when protected routes exist without OAuth, got nil")
	}
	if !strings.Contains(err.Error(), "OAuth login must be configured") {
		t.Fatalf("Expected OAuth error, got: %v", err)
	}
}

func TestAuthMiddleware_FailClosed(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Standalone AuthMiddleware with empty token must return 500 and not panic
	mw := router.AuthMiddleware(nil, nil)
	handler := mw(func(c *gin.Context) error {
		return nil
	})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/protected", nil)

	err := handler(c)
	if err == nil {
		t.Fatalf("Expected error from AuthMiddleware with empty token, got nil")
	}

	// Verify WrapHandler turns it into 500 Internal Server Error
	wrapped := router.WrapHandler(handler)
	wrapped(c)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status 500, got %d", w.Code)
	}
}

func TestGetRoutes(t *testing.T) {
	mockStore := tempStore(t)
	h := mustNewHandler(t, mockStore, false, fstest.MapFS{}, "test", "dev")

	routes := router.GetRoutes(h)
	if len(routes) == 0 {
		t.Fatal("Expected GetRoutes to return route definitions, got empty")
	}

	expectedRoutes := map[string]struct {
		method      string
		pattern     string
		useLogger   bool
		useAuth     bool
		web         bool
		useSession  bool
		allowCross  bool
		checkClient bool
		webOff      bool
	}{
		// The web app: on only with WEB_TOTP_SECRET, never request-logged. Login and
		// logout take posts from anywhere; every other web POST is origin-checked.
		"LoginPage":      {method: "GET", pattern: "/login", web: true},
		"Login":          {method: "POST", pattern: "/login", web: true, allowCross: true},
		"Logout":         {method: "POST", pattern: "/logout", web: true, allowCross: true},
		"TOTPSetupPage":  {method: "GET", pattern: "/totp-setup", web: true},
		"TOTPSetup":      {method: "POST", pattern: "/totp-setup", web: true},
		"AppManifest":    {method: "GET", pattern: "/manifest.webmanifest", web: true},
		"App":            {method: "GET", pattern: "/", web: true, useSession: true},
		"AppNote":        {method: "GET", pattern: "/note/:id", web: true, useSession: true},
		"AppTitle":       {method: "GET", pattern: "/title/*title", web: true, useSession: true},
		"AppEdit":        {method: "GET", pattern: "/note/:id/edit", web: true, useSession: true},
		"AppSave":        {method: "POST", pattern: "/note/:id/edit", web: true, useSession: true},
		"AppNew":         {method: "GET", pattern: "/new", web: true, useSession: true},
		"AppRenameForm":  {method: "GET", pattern: "/note/:id/rename", web: true, useSession: true},
		"AppRename":      {method: "POST", pattern: "/note/:id/rename", web: true, useSession: true},
		"AppDeleteForm":  {method: "GET", pattern: "/note/:id/delete", web: true, useSession: true},
		"AppDelete":      {method: "POST", pattern: "/note/:id/delete", web: true, useSession: true},
		"AppCreate":      {method: "POST", pattern: "/new", web: true, useSession: true},
		"AppPreview":     {method: "POST", pattern: "/preview", web: true, useSession: true},
		"AppShareForm":   {method: "GET", pattern: "/note/:id/share", web: true, useSession: true},
		"AppShare":       {method: "POST", pattern: "/note/:id/share", web: true, useSession: true},
		"AppSharedLinks": {method: "GET", pattern: "/shared", web: true, useSession: true},
		"AppStopSharing": {method: "POST", pattern: "/shared", web: true, useSession: true},
		"AppDeleted":     {method: "GET", pattern: "/deleted", web: true, useSession: true},
		"AppUndelete":    {method: "POST", pattern: "/deleted", web: true, useSession: true},
		"AppTick":        {method: "POST", pattern: "/note/:id/task", web: true, useSession: true},
		"AppHistory":     {method: "GET", pattern: "/note/:id/history", web: true, useSession: true},
		"AppRestore":     {method: "POST", pattern: "/note/:id/history", web: true, useSession: true},
		"AppExport":      {method: "GET", pattern: "/export-notes", web: true, useSession: true},
		"AppImport":      {method: "POST", pattern: "/import-notes", web: true, useSession: true},
		// A share link's public page: web, but no session.
		"Shared": {method: "GET", pattern: "/s/:token", web: true},
		// The help page (#229): public, like a share link.
		"Help": {method: "GET", pattern: "/help", web: true},
		// An edit link's pages (#195): no session either, and the save takes
		// its token, not a cookie, so it needs no same-origin check.
		"EditShared":            {method: "GET", pattern: "/e/:token", web: true},
		"EditSharedForm":        {method: "GET", pattern: "/e/:token/edit", web: true},
		"EditSharedSave":        {method: "POST", pattern: "/e/:token/edit", web: true, allowCross: true},
		"EditSharedPreview":     {method: "POST", pattern: "/e/:token/preview", web: true, allowCross: true},
		"EditSharedTick":        {method: "POST", pattern: "/e/:token/task", web: true, allowCross: true},
		"Image":                 {method: "GET", pattern: "/images/:file", web: true},
		"AppUploadImage":        {method: "POST", pattern: "/app/images", web: true, useSession: true},
		"EditSharedUploadImage": {method: "POST", pattern: "/e/:token/images", web: true, allowCross: true},
		"EditSharedHistory":     {method: "GET", pattern: "/e/:token/history", web: true},
		// With the web app off, the root goes to the health check.
		"RootToHealth": {method: "GET", pattern: "/", webOff: true},
		"Healthz":      {method: "GET", pattern: "/healthz", useLogger: false, useAuth: false},
		"Ping":         {method: "GET", pattern: "/ping/:argument", useLogger: true, useAuth: false},
		"Pong":         {method: "POST", pattern: "/pong", useLogger: true, useAuth: true},
		"GetLogs":      {method: "GET", pattern: "/logs/:from/:to", useLogger: false, useAuth: true},
		// Notes: authenticated, never request-logged (the log would copy every note body),
		// and closed to clients below the minimum API level.
		"ListNotes":     {method: "GET", pattern: "/notes", useLogger: false, useAuth: true, checkClient: true},
		"CreateNote":    {method: "POST", pattern: "/notes", useLogger: false, useAuth: true, checkClient: true},
		"GetNote":       {method: "GET", pattern: "/notes/:id", useLogger: false, useAuth: true, checkClient: true},
		"UpdateNote":    {method: "PUT", pattern: "/notes/:id", useLogger: false, useAuth: true, checkClient: true},
		"DeleteNote":    {method: "DELETE", pattern: "/notes/:id", useLogger: false, useAuth: true, checkClient: true},
		"NoteBacklinks": {method: "GET", pattern: "/notes/:id/backlinks", useLogger: false, useAuth: true, checkClient: true},
		"RenameNote":    {method: "POST", pattern: "/notes/:id/rename", useLogger: false, useAuth: true, checkClient: true},
		"AppPin":        {method: "POST", pattern: "/note/:id/pin", web: true, useSession: true},
		"AppRemindForm": {method: "GET", pattern: "/note/:id/remind", web: true, useSession: true},
		"AppRemind":     {method: "POST", pattern: "/note/:id/remind", web: true, useSession: true},
		"AppPush":       {method: "POST", pattern: "/push", web: true, useSession: true},
		"AppAutoLink":   {method: "POST", pattern: "/note/:id/autolink", web: true, useSession: true},
		"PinNote":       {method: "POST", pattern: "/notes/:id/pin", useLogger: false, useAuth: true, checkClient: true},
		"AutoLinkNote":  {method: "POST", pattern: "/notes/:id/autolink", useLogger: false, useAuth: true, checkClient: true},
		"NoteChanges":   {method: "GET", pattern: "/changes", useLogger: false, useAuth: true, checkClient: true},
		"ListProjects":  {method: "GET", pattern: "/projects", useLogger: false, useAuth: true, checkClient: true},
		// Note history (#55): the same rules.
		"NoteVersions":   {method: "GET", pattern: "/notes/:id/versions", useAuth: true, checkClient: true},
		"NoteVersion":    {method: "GET", pattern: "/notes/:id/versions/:rev", useAuth: true, checkClient: true},
		"RestoreVersion": {method: "POST", pattern: "/notes/:id/versions/:rev/restore", useAuth: true, checkClient: true},
		"DeletedNotes":   {method: "GET", pattern: "/notes/deleted", useAuth: true, checkClient: true},
		"UndeleteNote":   {method: "POST", pattern: "/notes/:id/undelete", useAuth: true, checkClient: true},
		// Export and import (#117): the same rules.
		"ExportNotes": {method: "GET", pattern: "/export", useAuth: true, checkClient: true},
		"ImportNotes": {method: "POST", pattern: "/import", useAuth: true, checkClient: true},
		"UploadImage": {method: "POST", pattern: "/images", useAuth: true, checkClient: true},
		"GetNews":     {method: "GET", pattern: "/news", useAuth: true, checkClient: true},
		"PutNews":     {method: "PUT", pattern: "/news", useAuth: true, checkClient: true},
		"DeleteNews":  {method: "DELETE", pattern: "/news", useAuth: true, checkClient: true},
		// Share links over the API (#142): the same rules.
		"GetShare":        {method: "GET", pattern: "/notes/:id/share", useAuth: true, checkClient: true},
		"ShareNote":       {method: "POST", pattern: "/notes/:id/share", useAuth: true, checkClient: true},
		"UnshareNote":     {method: "DELETE", pattern: "/notes/:id/share", useAuth: true, checkClient: true},
		"ShareEditNote":   {method: "POST", pattern: "/notes/:id/share/edit", useAuth: true, checkClient: true},
		"UnshareEditNote": {method: "DELETE", pattern: "/notes/:id/share/edit", useAuth: true, checkClient: true},
	}

	if len(routes) != len(expectedRoutes) {
		t.Errorf("Expected %d routes, got %d", len(expectedRoutes), len(routes))
	}

	for _, route := range routes {
		expected, exists := expectedRoutes[route.Name]
		if !exists {
			t.Errorf("Unexpected route %q", route.Name)
			continue
		}
		if route.Method != expected.method {
			t.Errorf("Route %q: expected method %q, got %q", route.Name, expected.method, route.Method)
		}
		if route.Pattern != expected.pattern {
			t.Errorf("Route %q: expected pattern %q, got %q", route.Name, expected.pattern, route.Pattern)
		}
		if route.UseLogger != expected.useLogger {
			t.Errorf("Route %q: expected UseLogger=%v, got %v", route.Name, expected.useLogger, route.UseLogger)
		}
		if route.UseAuth != expected.useAuth {
			t.Errorf("Route %q: expected UseAuth=%v, got %v", route.Name, expected.useAuth, route.UseAuth)
		}
		if route.Web != expected.web || route.UseSession != expected.useSession || route.AllowCrossOrigin != expected.allowCross {
			t.Errorf("Route %q: expected Web=%v UseSession=%v AllowCrossOrigin=%v, got %v %v %v", route.Name,
				expected.web, expected.useSession, expected.allowCross, route.Web, route.UseSession, route.AllowCrossOrigin)
		}
		if route.WebOff != expected.webOff {
			t.Errorf("Route %q: expected WebOff=%v, got %v", route.Name, expected.webOff, route.WebOff)
		}
		if route.CheckClient != expected.checkClient {
			t.Errorf("Route %q: expected CheckClient=%v, got %v", route.Name, expected.checkClient, route.CheckClient)
		}
		if route.HandlerFunc == nil {
			t.Errorf("Route %q: HandlerFunc should not be nil", route.Name)
		}
	}
}

func TestNewRouter_RequiresHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	_, err := router.NewRouter(router.Config{
		Version: "v1.0.0",
	})
	if err == nil {
		t.Fatalf("Expected NewRouter to fail when Handler is not provided, got nil")
	}
	expected := "handler must be provided"
	if err.Error() != expected {
		t.Errorf("Expected error %q, got %q", expected, err.Error())
	}
}

func TestStartupLogSinkValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	settings := types.AppSettings{}
	tokens := routertest.Token("secret-token")

	h := mustNewHandler(t, nil, false, fstest.MapFS{}, "test", "dev")

	_, err := router.NewRouter(router.Config{
		Handler:  h,
		LogSink:  nil,
		Settings: settings,
		Tokens:   tokens,
	})
	if err == nil {
		t.Fatalf("Expected NewRouter to fail when logged routes exist without a log sink, got nil")
	}
	expected := `log sink must be configured for logged route "Ping"`
	if err.Error() != expected {
		t.Errorf("Expected error %q, got %q", expected, err.Error())
	}
}

func TestNewRouter_EmbeddedModeNilAssetsReturnsError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockStore := tempStore(t)
	h := mustNewHandler(t, mockStore, false, fstest.MapFS{}, "test", "dev")

	_, err := router.NewRouter(router.Config{
		Handler: h,
		LogSink: &recordingSink{},
		Assets:  nil,
		Tokens:  routertest.Token("secret-token"), Settings: types.AppSettings{UseFileSystem: false},
		Version: "v1.0.0",
	})
	if err == nil {
		t.Fatalf("Expected NewRouter to fail when Assets is nil in embedded mode, got nil")
	}
	expected := "embedded assets filesystem is nil"
	if err.Error() != expected {
		t.Errorf("Expected error %q, got %q", expected, err.Error())
	}
}

func TestNewRouter_FileSystemModeNilAssetsSucceeds(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockStore := tempStore(t)
	h := mustNewHandler(t, mockStore, false, fstest.MapFS{}, "test", "dev")

	r, err := router.NewRouter(router.Config{
		Handler: h,
		LogSink: &recordingSink{},
		Assets:  nil,
		Tokens:  routertest.Token("secret-token"), Settings: types.AppSettings{UseFileSystem: true},
		Version: "v1.0.0",
	})
	if err != nil {
		t.Fatalf("Expected NewRouter to succeed in filesystem mode without embedded assets, got: %v", err)
	}
	if r == nil {
		t.Fatal("Expected non-nil router")
	}
}

// TestNewRouter_Healthz checks that /healthz answers without a token, which
// scripts/deploy.sh relies on after a restart.
func TestNewRouter_Healthz(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := mustNewHandler(t, tempStore(t), false, fstest.MapFS{}, "test", "v1.2.3")
	r, err := router.NewRouter(router.Config{
		Handler: h,
		LogSink: &recordingSink{},
		Tokens:  routertest.Token("secret-token"), Settings: types.AppSettings{UseFileSystem: true},
		Version: "v1.2.3",
	})
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/healthz", nil)
	req.Header.Set("Accept", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d: %s", w.Code, w.Body.String())
	}
	for _, want := range []string{`"dbStatus":"OK"`, `"version":"v1.2.3"`} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("Expected body to contain %s, got %s", want, w.Body.String())
		}
	}
}

type testLogEntry struct {
	level   string
	message string
}

type testLogger struct {
	entries  []testLogEntry
	messages []string
}

func (tl *testLogger) Infof(format string, v ...interface{}) {
	msg := fmt.Sprintf(format, v...)
	tl.entries = append(tl.entries, testLogEntry{level: "INFO", message: msg})
	tl.messages = append(tl.messages, msg)
}

func (tl *testLogger) Warningf(format string, v ...interface{}) {
	msg := fmt.Sprintf(format, v...)
	tl.entries = append(tl.entries, testLogEntry{level: "WARN", message: msg})
	tl.messages = append(tl.messages, msg)
}

func (tl *testLogger) Errorf(format string, v ...interface{}) {
	msg := fmt.Sprintf(format, v...)
	tl.entries = append(tl.entries, testLogEntry{level: "ERROR", message: msg})
	tl.messages = append(tl.messages, msg)
}

func TestNewRouter_InjectedLogger(t *testing.T) {
	gin.SetMode(gin.TestMode)

	settings := types.AppSettings{}
	tokens := routertest.Token("secret-token")

	tmpFile := filepath.Join(t.TempDir(), "test_router_logger.db")
	s, err := store.NewSQLite(tmpFile)
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer s.Close()

	h := mustNewHandler(t, s, false, fstest.MapFS{}, "test", "dev")

	tl := &testLogger{}
	sink := &recordingSink{}
	r, err := router.NewRouter(router.Config{
		Handler:  h,
		LogSink:  sink,
		Settings: settings,
		Tokens:   tokens,
		Assets:   fstest.MapFS{},
		Version:  "dev",
		Logger:   tl,
	})
	if err != nil {
		t.Fatalf("NewRouter failed: %v", err)
	}

	// An authorized logged request is handed to the sink.
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/pong", bytes.NewBufferString(`{"test":"data"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer secret-token")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
	if len(sink.entries) != 1 || sink.entries[0].Method != "POST" || sink.entries[0].Status != http.StatusOK || !strings.HasSuffix(sink.entries[0].Endpoint, "/pong") {
		t.Fatalf("Expected one POST /pong 200 entry in the sink, got %+v", sink.entries)
	}

	// A rejected request is reported through the injected logger.
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/pong", bytes.NewBufferString(`{}`))
	r.ServeHTTP(w, req)

	found := false
	for _, entry := range tl.entries {
		if entry.level == "WARN" && strings.Contains(entry.message, "unauthorized request: POST /pong") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Expected the injected logger to receive the 401 warning, got %v", tl.messages)
	}
}

func TestAuthMiddleware_InjectedLoggerOnEmptyToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tl := &testLogger{}
	mw := router.AuthMiddleware(nil, tl)
	handler := mw(func(c *gin.Context) error { return nil })

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/protected", nil)

	err := handler(c)
	if err == nil {
		t.Fatalf("Expected error from AuthMiddleware with empty token, got nil")
	}

	if len(tl.entries) == 0 {
		t.Errorf("Expected injected logger to log warning on empty token")
	} else if tl.entries[0].level != "WARN" || !strings.Contains(tl.entries[0].message, "OAuth login is off") {
		t.Errorf("Expected warning message, got %v", tl.entries[0])
	}
}

func TestAuthMiddleware_Logs401OnMissingHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tl := &testLogger{}
	mw := router.AuthMiddleware(routertest.Token("secret-token"), tl)
	handler := mw(func(c *gin.Context) error { return nil })

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/protected", nil)

	wrapped := router.WrapHandler(handler)
	wrapped(c)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", w.Code)
	}

	if len(tl.entries) != 1 {
		t.Fatalf("Expected 1 log entry, got %d", len(tl.entries))
	}
	entry := tl.entries[0]
	if entry.level != "WARN" {
		t.Errorf("Expected log level WARN, got %q", entry.level)
	}
	if !strings.Contains(entry.message, "unauthorized request: GET /protected") ||
		!strings.Contains(entry.message, "missing authorization header") {
		t.Errorf("Expected unauthorized log message with method, path, and reason, got %q", entry.message)
	}
}

func TestAuthMiddleware_Logs401OnInvalidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tl := &testLogger{}
	mw := router.AuthMiddleware(routertest.Token("secret-token"), tl)
	handler := mw(func(c *gin.Context) error { return nil })

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/admin", nil)
	c.Request.Header.Set("Authorization", "Bearer super-secret-wrong-token")

	wrapped := router.WrapHandler(handler)
	wrapped(c)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", w.Code)
	}

	if len(tl.entries) != 1 {
		t.Fatalf("Expected 1 log entry, got %d", len(tl.entries))
	}
	entry := tl.entries[0]
	if entry.level != "WARN" {
		t.Errorf("Expected log level WARN, got %q", entry.level)
	}
	if !strings.Contains(entry.message, "unauthorized request: POST /admin") ||
		!strings.Contains(entry.message, "invalid authorization token") {
		t.Errorf("Expected unauthorized log message with method, path, and reason, got %q", entry.message)
	}
	if strings.Contains(entry.message, "super-secret-wrong-token") || strings.Contains(entry.message, "secret-token") {
		t.Errorf("Log message should not contain token values, got %q", entry.message)
	}
}

// tempStore is an empty SQLite store in a temporary directory, for tests
// that don't care about storage.
func tempStore(t *testing.T) *store.SQLStore {
	t.Helper()
	s, err := store.NewSQLite(filepath.Join(t.TempDir(), "scribble.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

// recordingSink collects the entries the logger middleware hands off.
type recordingSink struct {
	entries []types.UsageLog
}

func (r *recordingSink) Enqueue(e types.UsageLog) {
	r.entries = append(r.entries, e)
}

func TestLoggerMiddleware_RejectsOversizedBody(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rs := &recordingSink{}
	tl := &testLogger{}
	called := false
	handler := router.LoggerMiddleware(rs, tl)(func(c *gin.Context) error {
		called = true
		return nil
	})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/big", bytes.NewReader(make([]byte, 1<<20+1)))

	router.WrapHandler(handler)(c)

	if w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("Expected status %d, got %d", http.StatusRequestEntityTooLarge, w.Code)
	}
	if called {
		t.Error("Expected handler not to be called for an oversized body")
	}
	if len(rs.entries) != 0 {
		t.Errorf("Expected oversized request not to be logged, got %d entries", len(rs.entries))
	}
	if len(tl.entries) != 1 || tl.entries[0].level != "WARN" {
		t.Errorf("Expected one WARN log entry, got %v", tl.entries)
	}
}

func TestLoggerMiddleware_AcceptsBodyAtLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rs := &recordingSink{}
	var got int
	handler := router.LoggerMiddleware(rs, &testLogger{})(func(c *gin.Context) error {
		b, err := io.ReadAll(c.Request.Body)
		if err != nil {
			return err
		}
		got = len(b)
		c.Status(http.StatusOK)
		return nil
	})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/limit", bytes.NewReader(make([]byte, 1<<20)))

	router.WrapHandler(handler)(c)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}
	if got != 1<<20 {
		t.Errorf("Expected handler to read %d bytes, got %d", 1<<20, got)
	}
}

func TestLoggerMiddleware_CapturesWriteString(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rs := &recordingSink{}
	handler := router.LoggerMiddleware(rs, &testLogger{})(func(c *gin.Context) error {
		c.Status(http.StatusOK)
		_, err := c.Writer.WriteString(`{"via":"WriteString"}`)
		return err
	})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/write-string", nil)

	router.WrapHandler(handler)(c)

	if len(rs.entries) != 1 || string(rs.entries[0].Response) != `{"via":"WriteString"}` {
		t.Errorf("Expected logged response %q, got %+v", `{"via":"WriteString"}`, rs.entries)
	}
	if w.Body.String() != `{"via":"WriteString"}` {
		t.Errorf("Expected client response %q, got %q", `{"via":"WriteString"}`, w.Body.String())
	}
}

func mustNewHandler(t *testing.T, s *store.SQLStore, useFileSystem bool, embedded fs.FS, name, version string) *handlers.Handler {
	t.Helper()
	h, err := handlers.NewHandler(s, useFileSystem, embedded, name, version)
	if err != nil {
		t.Fatalf("NewHandler failed: %v", err)
	}
	return h
}

func TestNewRouter_Debug(t *testing.T) {
	gin.SetMode(gin.TestMode)

	newRouter := func(debug bool) (*gin.Engine, *testLogger) {
		t.Helper()
		tl := &testLogger{}
		r, err := router.NewRouter(router.Config{
			Handler: mustNewHandler(t, tempStore(t), false, fstest.MapFS{}, "test", "dev"),
			LogSink: &recordingSink{},
			Tokens:  routertest.Token("secret-token"), Settings: types.AppSettings{Debug: debug},
			Assets: fstest.MapFS{},
			Logger: tl,
		})
		if err != nil {
			t.Fatalf("NewRouter failed: %v", err)
		}
		return r, tl
	}

	t.Run("on", func(t *testing.T) {
		r, tl := newRouter(true)

		var routes int
		for _, e := range tl.entries {
			if strings.HasPrefix(e.message, "route ") {
				routes++
			}
		}
		// Web routes are skipped without an authenticator (WEB_TOTP_SECRET unset).
		want := 0
		for _, route := range router.GetRoutes(mustNewHandler(t, tempStore(t), false, fstest.MapFS{}, "test", "dev")) {
			if !route.Web {
				want++
			}
		}
		if routes != want {
			t.Errorf("Expected %d route lines, got %d: %v", want, routes, tl.messages)
		}
		found := false
		for _, m := range tl.messages {
			if strings.Contains(m, "route POST /pong (Pong) auth=true logged=true") {
				found = true
			}
		}
		if !found {
			t.Errorf("Expected a route line for Pong, got %v", tl.messages)
		}

		before := len(tl.entries)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", "/ping/hello?token=abc", nil))
		access := tl.entries[before:]
		if len(access) != 1 || access[0].level != "INFO" || !strings.HasPrefix(access[0].message, "GET /ping/hello 200 ") {
			t.Fatalf("Expected one access log line for GET /ping/hello 200, got %v", access)
		}
		if strings.Contains(access[0].message, "token=abc") {
			t.Errorf("Access log must not include the query string, got %q", access[0].message)
		}
	})

	t.Run("off", func(t *testing.T) {
		r, tl := newRouter(false)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", "/ping/hello", nil))
		if len(tl.entries) != 0 {
			t.Errorf("Expected no debug logging, got %v", tl.messages)
		}
	})
}
