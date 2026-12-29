package router_test

import (
	"context"
	"fmt"
	"maps"
	"math"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// styleNames are the styles of #270, in the dialog's order.
var styleNames = []string{
	"scribble", "rose", "bubblegum", "lavender", "ocean", "forest", "mint", "sunset",
	"honey", "paper", "newsprint", "terminal", "nordic", "coffee", "contrast",
}

// The Settings dialog (#270, #338) is on every app page, the login screen too.
func TestWebTheme_Dialog(t *testing.T) {
	e := newWebEnv(t)
	c := e.login(t)
	for _, req := range []*http.Request{get("/", c), get("/login")} {
		w := e.do(req)
		wantBody(t, w, http.StatusOK,
			// Hidden until theme.js shows it: without JavaScript it can't work.
			`data-settings-open aria-label="Settings" title="Settings" hidden>⚙️ <span class="settings-label">Settings</span></button>`,
			`<dialog id="settings"`, `>Settings</h2>`, `>Appearance</h3>`,
			`data-theme-choice="system"`, `data-theme-choice="light"`, `data-theme-choice="dark"`,
		)
		var got []string
		for _, m := range regexp.MustCompile(`data-style-choice="([^"]+)"`).FindAllStringSubmatch(w.Body.String(), -1) {
			got = append(got, m[1])
		}
		if !slices.Equal(got, styleNames) {
			t.Errorf("%s: the dialog lists %v, want %v", req.URL, got, styleNames)
		}
	}
}

// The dialog also picks the note editor (#301), once logged in.
func TestWebTheme_EditorChoice(t *testing.T) {
	e := newWebEnv(t)
	wantBody(t, e.do(get("/", e.login(t))), http.StatusOK, `data-editor-choice="live"`, `data-editor-choice="plain"`, ">Gen Z<", ">OG<")
	wantNot(t, e.do(get("/login")).Body.String(), "data-editor-choice")
}

// The dialog also has Bling (#334), once logged in. An edit link's pages have
// it on where a task can be ticked (#336), and no page without tasks to tick
// loads it.
func TestWebTheme_Bling(t *testing.T) {
	e := newWebEnv(t)
	n := e.note(t, "# List\n- [ ] a")
	const script = "/assets/js/bling.js"
	wantBody(t, e.do(get(notePath(n), e.login(t))), http.StatusOK, script, `data-bling-choice="off"`, `data-bling-choice="on"`, "reduced motion")
	wantBody(t, e.do(get(script)), http.StatusOK)
	link := "/e/" + e.shareEdit(t, n)
	for _, p := range []string{link, link + "/edit"} {
		wantBody(t, e.do(get(p)), http.StatusOK, script, `data-bling="on"`)
	}
	if _, err := e.store.ShareNote(context.Background(), n.ID, nil, ""); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"/login", "/s/" + e.shareToken(t, n), link + "/history"} {
		w := e.do(get(p))
		wantBody(t, w, http.StatusOK)
		wantNot(t, w.Body.String(), "bling")
	}
}

// live.js imports the CodeMirror file that is there. Browsers keep it, and it
// comes with its licence.
func TestWebLiveEditor_CodeMirror(t *testing.T) {
	e := newWebEnv(t)
	m := regexp.MustCompile(`from "\./(vendor/codemirror/codemirror-[0-9a-f]{12}\.js)"`).FindStringSubmatch(e.do(get("/assets/js/live.js")).Body.String())
	if m == nil {
		t.Fatal("live.js doesn't import CodeMirror by its hashed name")
	}
	w := e.do(get("/assets/js/" + m[1]))
	wantBody(t, w, http.StatusOK, "CodeMirror 6, MIT")
	if got := w.Header().Get("Cache-Control"); got != "public, max-age=604800" {
		t.Errorf("CodeMirror: Cache-Control = %q", got)
	}
	wantBody(t, e.do(get("/assets/js/vendor/codemirror/LICENSE")), http.StatusOK, "MIT License")
	for _, name := range []string{"live.js", "vendor/codemirror/codemirror-nope.js"} {
		if got := e.do(get("/assets/js/" + name)).Header().Get("Cache-Control"); got != "" {
			t.Errorf("%s: Cache-Control = %q, want none", name, got)
		}
	}
}

// The app pages, the login screen and /help follow the saved style and
// theme; both are set before the stylesheets load, so another look never
// flashes.
func TestWebTheme_SavedLook(t *testing.T) {
	e := newWebEnv(t)
	c := e.login(t)
	for _, req := range []*http.Request{get("/", c), get("/login"), get("/help")} {
		w := e.do(req)
		wantBody(t, w, http.StatusOK, `<script src="/assets/js/theme.js" defer></script>`, `<meta name="theme-color"`)
		body := w.Body.String()
		at := -1
		// styles.css must come after app.css, to win over it.
		for _, s := range []string{`localStorage.getItem("theme")`, `localStorage.getItem("style")`, `/assets/css/app.css`, `/assets/css/styles.css`} {
			i := strings.Index(body, s)
			if i <= at {
				t.Errorf("%s: %s is missing or out of order", req.URL, s)
			}
			at = i
		}
	}
	wantNot(t, e.do(get("/help")).Body.String(), "data-settings-open", `id="settings"`)
}

// The link-gone page keeps the default look, whatever is saved: it has no
// link to take a style from.
func TestWebTheme_LinkGoneKeepsTheDefault(t *testing.T) {
	e := newWebEnv(t)
	w := e.do(get("/s/nope"))
	wantBody(t, w, http.StatusNotFound, "/assets/css/app.css")
	wantNot(t, w.Body.String(), "styles.css", "theme.js", "localStorage", "data-style")
}

func TestWebTheme_Shortcut(t *testing.T) {
	e := newWebEnv(t)
	wantBody(t, e.do(get("/", e.login(t))), http.StatusOK,
		"<kbd data-alt>Alt</kbd>+<kbd>T</kbd>, or <kbd>t</kbd>",
	)
}

// cssTokens are the custom properties set in the first rule of css whose
// selector matches re.
func cssTokens(t *testing.T, css, re string) map[string]string {
	t.Helper()
	m := regexp.MustCompile(re + `\s*\{([^}]*)\}`).FindStringSubmatch(css)
	if m == nil {
		t.Fatalf("the stylesheet lacks %s", re)
	}
	set := map[string]string{}
	for _, d := range regexp.MustCompile(`(--[\w-]+)\s*:\s*([^;]+);`).FindAllStringSubmatch(m[1], -1) {
		set[d[1]] = d[2]
	}
	return set
}

func (e *webEnv) css(t *testing.T, name string) string {
	t.Helper()
	w := e.do(get("/assets/css/" + name))
	if w.Code != http.StatusOK {
		t.Fatalf("GET %s = %d, want 200", name, w.Code)
	}
	return w.Body.String()
}

// app.css sets every colour token in each theme: light by default, dark
// from the system unless light is pinned, and dark when dark is pinned. The
// two dark lists are the same.
func TestWebTheme_CSSTokens(t *testing.T) {
	css := newWebEnv(t).css(t, "app.css")
	light := cssTokens(t, css, `(?m)^:root`)
	if len(light) == 0 {
		t.Fatal(":root sets no tokens")
	}
	system := cssTokens(t, css, `@media \(prefers-color-scheme: dark\)\s*\{\s*:root:not\(\[data-theme="light"\]\)`)
	pinned := cssTokens(t, css, `(?m)^:root\[data-theme="dark"\]`)
	if !slices.Equal(slices.Sorted(maps.Keys(system)), slices.Sorted(maps.Keys(light))) {
		t.Errorf("system dark sets %v, want the tokens of :root %v", system, light)
	}
	if !maps.Equal(pinned, system) {
		t.Errorf("pinned dark %v differs from system dark %v", pinned, system)
	}
	// A pinned theme sets color-scheme, which picks the browser's own
	// controls and the light-dark() colours in styles.css.
	for _, theme := range []string{"light", "dark"} {
		if !regexp.MustCompile(`(?m)^:root\[data-theme="` + theme + `"\]\s*\{[^}]*color-scheme:\s*` + theme + `;`).MatchString(css) {
			t.Errorf(`app.css lacks :root[data-theme=%q] { color-scheme: %s; }`, theme, theme)
		}
	}
}

// styleColours are a style's colours in light ([0]) and dark ([1]), with the
// code colours all styles share. In styles.css each colour is one
// light-dark() pair, so system dark and pinned dark can't differ.
func styleColours(t *testing.T, appCSS, stylesCSS, style string) [2]map[string]string {
	t.Helper()
	light := cssTokens(t, appCSS, `(?m)^:root`)
	dark := cssTokens(t, appCSS, `(?m)^:root\[data-theme="dark"\]`)
	set := cssTokens(t, stylesCSS, `(?m)^:root\[data-style="`+style+`"\],\n\[data-style="`+style+`"\]`)
	pair := regexp.MustCompile(`^light-dark\((#[0-9a-f]{6}), (#[0-9a-f]{6})\)$`)
	want := []string{"--font", "--radius"}
	for name := range light {
		if strings.HasPrefix(name, "--code-") {
			continue
		}
		want = append(want, name)
		m := pair.FindStringSubmatch(set[name])
		if m == nil {
			t.Fatalf("%s: %s is %q, want light-dark(#rrggbb, #rrggbb)", style, name, set[name])
		}
		light[name], dark[name] = m[1], m[2]
	}
	slices.Sort(want)
	if got := slices.Sorted(maps.Keys(set)); !slices.Equal(got, want) {
		t.Errorf("%s sets %v, want %v", style, got, want)
	}
	return [2]map[string]string{light, dark}
}

// Scribble's colours in styles.css, for its preview, are app.css's.
func TestWebStyles_ScribbleIsTheDefault(t *testing.T) {
	e := newWebEnv(t)
	app := e.css(t, "app.css")
	got := styleColours(t, app, e.css(t, "styles.css"), "scribble")
	want := [2]map[string]string{cssTokens(t, app, `(?m)^:root`), cssTokens(t, app, `(?m)^:root\[data-theme="dark"\]`)}
	for i, theme := range []string{"light", "dark"} {
		if !maps.Equal(got[i], want[i]) {
			t.Errorf("%s: %v, want app.css's %v", theme, got[i], want[i])
		}
	}
}

// Every style meets WCAG AA (4.5:1) in light and dark, code colours too, and
// High contrast meets AAA (7:1) for its own colours.
func TestWebStyles_Contrast(t *testing.T) {
	e := newWebEnv(t)
	app, styles := e.css(t, "app.css"), e.css(t, "styles.css")
	// Each background, and the text shown on it.
	on := map[string][]string{
		"--bg":               {"--text", "--muted", "--accent", "--error"},
		"--surface":          {"--text", "--muted", "--accent", "--error"},
		"--hover":            {"--text"},
		"--accent":           {"--accent-text"},
		"--alert-bg":         {"--alert-text"},
		"--code-deleted-bg":  {"--code-deleted"},
		"--code-inserted-bg": {"--code-inserted"},
	}
	for name := range cssTokens(t, app, `(?m)^:root`) {
		if strings.HasPrefix(name, "--code-") && !strings.HasSuffix(name, "-bg") && on[name+"-bg"] == nil {
			// Code is shown on the surface (#332). It must be readable on the
			// page's background too, so a rule can change without new colours.
			on["--bg"] = append(on["--bg"], name)
			on["--surface"] = append(on["--surface"], name)
		}
	}
	for _, style := range styleNames {
		for i, colours := range styleColours(t, app, styles, style) {
			for bg, texts := range on {
				for _, text := range texts {
					want := 4.5
					if style == "contrast" && !strings.HasPrefix(text, "--code-") {
						want = 7
					}
					if got := contrast(t, colours[text], colours[bg]); got < want {
						t.Errorf("%s %s: %s %s on %s %s is %.2f:1, want %v:1", style, []string{"light", "dark"}[i],
							text, colours[text], bg, colours[bg], got, want)
					}
				}
			}
		}
	}
}

// contrast is the WCAG contrast ratio of two #rrggbb colours.
func contrast(t *testing.T, a, b string) float64 {
	t.Helper()
	lum := func(hex string) float64 {
		n, err := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
		if err != nil || len(hex) != 7 {
			t.Fatalf("colour %q is not #rrggbb", hex)
		}
		channel := func(v uint64) float64 {
			c := float64(v&0xff) / 255
			if c <= 0.04045 {
				return c / 12.92
			}
			return math.Pow((c+0.055)/1.055, 2.4)
		}
		return 0.2126*channel(n>>16) + 0.7152*channel(n>>8) + 0.0722*channel(n)
	}
	la, lb := lum(a), lum(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

func TestContrast(t *testing.T) {
	for _, tc := range []struct {
		a, b, want string
	}{
		{"#000000", "#ffffff", "21.00"},
		{"#777777", "#ffffff", "4.48"},
	} {
		if got := fmt.Sprintf("%.2f", contrast(t, tc.a, tc.b)); got != tc.want {
			t.Errorf("contrast(%s, %s) = %s, want %s", tc.a, tc.b, got, tc.want)
		}
	}
}

// The rounded font is served by Scribble, with its licence, and only the
// active style asks for it: a preview uses the device's own font.
func TestWebStyles_RoundedFont(t *testing.T) {
	e := newWebEnv(t)
	css := e.css(t, "styles.css")
	urls := regexp.MustCompile(`url\("([^"]+)"\)`).FindAllStringSubmatch(css, -1)
	if len(urls) == 0 {
		t.Fatal("styles.css has no font")
	}
	for _, u := range urls {
		if !strings.HasPrefix(u[1], "/assets/fonts/nunito/") {
			t.Errorf("font %s is not Scribble's own", u[1])
		}
		w := e.do(get(u[1]))
		if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "font/woff2" {
			t.Errorf("GET %s = %d %s, want 200 font/woff2", u[1], w.Code, w.Header().Get("Content-Type"))
		}
		// Kept by the browser, so the font doesn't load anew on every page.
		if got := w.Header().Get("Cache-Control"); got != "public, max-age=604800" {
			t.Errorf("GET %s: Cache-Control = %q", u[1], got)
		}
	}
	wantBody(t, e.do(get("/assets/fonts/nunito/LICENSE")), http.StatusOK, "SIL Open Font License")
	if got := e.do(get("/assets/css/app.css")).Header().Get("Cache-Control"); got != "" {
		t.Errorf("app.css: Cache-Control = %q, want none", got)
	}
	if got := e.do(get("/assets/fonts/nunito/nope.woff2")).Header().Get("Cache-Control"); got != "" {
		t.Errorf("missing font: Cache-Control = %q, want none", got)
	}
	rules := regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(css, "")
	users := regexp.MustCompile(`([^{}]*)\{[^{}]*--font: "Nunito"`).FindAllStringSubmatch(rules, -1)
	if len(users) == 0 {
		t.Error("no style uses Nunito")
	}
	// Every style with the rounded font asks for it once it is active.
	for _, style := range styleNames {
		set := cssTokens(t, css, `(?m)^:root\[data-style="`+style+`"\],\n\[data-style="`+style+`"\]`)
		asks := slices.ContainsFunc(users, func(m []string) bool { return strings.Contains(m[1], `:root[data-style="`+style+`"]`) })
		if rounded := set["--font"] == "var(--font-rounded)"; rounded != asks {
			t.Errorf("%s: rounded font %v, but asks for Nunito %v", style, rounded, asks)
		}
	}
	for _, m := range users {
		for sel := range strings.SplitSeq(m[1], ",") {
			if s := strings.TrimSpace(sel); !strings.Contains(s, `:root[data-style="`) {
				t.Errorf("%q uses Nunito outside the active style", s)
			}
		}
	}
}
