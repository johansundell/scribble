package scripts

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// instanceVPS is a fakeVPS with a main server on port 8082, and fakes of what
// install-instance.sh uses besides curl and systemctl. The folders under /etc
// are in etc.
type instanceVPS struct {
	*fakeVPS
	etc string
}

func newInstanceVPS(t *testing.T) *instanceVPS {
	t.Helper()
	v := &instanceVPS{fakeVPS: newFakeVPS(t), etc: t.TempDir()}
	for _, c := range []string{"openssl", "base32"} {
		if _, err := exec.LookPath(c); err != nil {
			t.Skipf("no %s", c)
		}
	}
	for _, dir := range []string{"systemd", "cron.d", "nginx/sites-available", "nginx/sites-enabled", "letsencrypt"} {
		if err := os.MkdirAll(filepath.Join(v.etc, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	v.fakeVPS.install("scribble", "PORT=127.0.0.1:8082\nSETUP_TOKEN=main-token\n")
	v.site("scribble", "server {\n    server_name notes.example.com\n        www.example.com; # not old.example.com\n}\n")

	v.command("id", `echo 0`)
	v.command("logger", `:`)
	v.command("journalctl", `echo "the log of $2"`)
	v.command("ss", `cat "$STATE/ss" 2>/dev/null || :`)
	// Like nginx, it refuses a site whose certificate is missing. It also
	// notes whether each reload saw a config that it had checked.
	v.command("nginx", `[ ! -e "$STATE/broken-nginx" ] || { echo "nginx: [emerg] broken" >&2; exit 1; }
cat "$NGINX_DIR"/sites-enabled/* > "$STATE/config"
for cert in $(sed -n 's/^ *ssl_certificate\(_key\)\{0,1\} *\(.*\);/\2/p' "$STATE/config"); do
	[ -e "$cert" ] || { echo "nginx: [emerg] cannot load certificate \"$cert\"" >&2; exit 1; }
done
[ "$1" != -T ] || cat "$STATE/config"`)
	// Like certbot, it needs the site to answer over HTTP first.
	v.command("certbot", `echo "$*" > "$STATE/certbot.log"
[ ! -e "$STATE/no-cert" ] || { echo "Challenge failed for domain" >&2; exit 1; }
grep -q acme-challenge "$NGINX_DIR/sites-enabled/scribble-"* || { echo "no HTTP site" >&2; exit 1; }
while [ "$1" != -d ]; do shift; done
mkdir -p "$LETSENCRYPT_DIR/live/$2"
touch "$LETSENCRYPT_DIR/live/$2/fullchain.pem" "$LETSENCRYPT_DIR/live/$2/privkey.pem"`)
	return v
}

// site adds an enabled nginx site.
func (v *instanceVPS) site(name, body string) {
	v.t.Helper()
	path := filepath.Join(v.etc, "nginx/sites-available", name)
	v.write(path, body)
	if err := os.Symlink(path, filepath.Join(v.etc, "nginx/sites-enabled", name)); err != nil {
		v.t.Fatal(err)
	}
}

// mark creates an empty file that makes a fake command fail.
func (v *instanceVPS) mark(name string) {
	v.t.Helper()
	v.write(filepath.Join(v.state, name), "")
}

// run runs install-instance.sh and returns its output and exit code.
func (v *instanceVPS) run(args ...string) (string, int) {
	v.t.Helper()
	cmd := exec.Command("bash", append([]string{"install-instance.sh"}, args...)...)
	cmd.Env = append(os.Environ(),
		"PATH="+v.bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"STATE="+v.state,
		"ROOT="+v.root,
		"SYSTEMD_DIR="+filepath.Join(v.etc, "systemd"),
		"CRON_DIR="+filepath.Join(v.etc, "cron.d"),
		"NGINX_DIR="+filepath.Join(v.etc, "nginx"),
		"LETSENCRYPT_DIR="+filepath.Join(v.etc, "letsencrypt"),
		"WEBROOT="+filepath.Join(v.etc, "certbot"),
		"HEALTH_TIMEOUT=1",
	)
	out, err := cmd.CombinedOutput()
	if _, exited := err.(*exec.ExitError); err != nil && !exited {
		v.t.Fatal(err)
	}
	return string(out), cmd.ProcessState.ExitCode()
}

func (v *instanceVPS) mustRun(args ...string) string {
	v.t.Helper()
	out, code := v.run(args...)
	if code != 0 {
		v.t.Fatalf("install-instance.sh %q exited with %d:\n%s", args, code, out)
	}
	return out
}

func (v *instanceVPS) read(path string) string {
	v.t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		v.t.Fatal(err)
	}
	return string(raw)
}

// files lists everything in the instances' folder and /etc, with the content
// of the files. The certificates are left out: a failed install keeps them.
func (v *instanceVPS) files() string {
	v.t.Helper()
	var b strings.Builder
	for _, root := range []string{v.root, v.etc} {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && (d.Name() == "letsencrypt" || d.Name() == "certbot") {
				return filepath.SkipDir
			}
			b.WriteString(path + "\n")
			if d.Type().IsRegular() {
				b.WriteString(v.read(path) + "\n")
			}
			return nil
		})
		if err != nil {
			v.t.Fatal(err)
		}
	}
	return b.String()
}

// env reads the settings of an instance's .env.
func (v *instanceVPS) env(name string) map[string]string {
	v.t.Helper()
	env := map[string]string{}
	for _, line := range strings.Split(v.read(filepath.Join(v.root, "scribble-"+name, ".env")), "\n") {
		if key, value, ok := strings.Cut(line, "="); ok && !strings.HasPrefix(line, "#") {
			env[key] = value
		}
	}
	return env
}

func TestInstallInstance(t *testing.T) {
	t.Parallel()
	v := newInstanceVPS(t)
	out := v.mustRun("isabel", "isabel.example.com")
	dir := filepath.Join(v.root, "scribble-isabel")

	// A copy of the main server's binary, not a link.
	v.wantFile("scribble-isabel/scribble-server", "old server")
	for name, want := range map[string]fs.FileMode{"": fs.ModeDir | 0o700, "scribble-server": 0o755, ".env": 0o600} {
		info, err := os.Lstat(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode() != want {
			t.Errorf("%q has mode %v, want %v", name, info.Mode(), want)
		}
	}

	env := v.env("isabel")
	for key, want := range map[string]string{
		"PORT":            `^127\.0\.0\.1:8083$`,
		"TRUSTED_PROXIES": `^127\.0\.0\.1$`,
		"SETUP_TOKEN":     `^[0-9a-f]{32}$`,
		"SESSION_SECRET":  `^[0-9a-f]{64}$`,
		"WEB_TOTP_SECRET": `^[A-Z2-7]{32}$`,
	} {
		if !regexp.MustCompile(want).MatchString(env[key]) {
			t.Errorf("%s is %q, want a match of %s", key, env[key], want)
		}
	}

	unit := v.read(filepath.Join(v.etc, "systemd/scribble-isabel.service"))
	wantLines(t, unit,
		"ExecStart="+dir+"/scribble-server", "WorkingDirectory="+dir, "Restart=always", "WantedBy=multi-user.target")
	wantLines(t, v.read(filepath.Join(v.state, "systemctl.log")),
		"daemon-reload", "enable --now scribble-isabel", "reload nginx")

	// /etc/cron.d needs the user, unlike a crontab.
	wantLines(t, v.read(filepath.Join(v.etc, "cron.d/scribble-isabel")),
		"0 3 * * * root cd "+dir+" && "+dir+"/scribble-server backup 2>&1 | logger -t scribble-isabel-backup")

	certbot := v.read(filepath.Join(v.state, "certbot.log"))
	for _, want := range []string{"-d isabel.example.com", "--non-interactive", "--deploy-hook systemctl reload nginx"} {
		if !strings.Contains(certbot, want) {
			t.Errorf("certbot ran with %q, want %q in it", certbot, want)
		}
	}

	v.wantLog("health.log", "http://127.0.0.1:8083/healthz", "https://isabel.example.com/healthz")
	wantLines(t, out,
		"Address:     https://isabel.example.com",
		"Setup token: "+env["SETUP_TOKEN"])
	for _, secret := range []string{"SESSION_SECRET", "WEB_TOTP_SECRET"} {
		if strings.Contains(out, env[secret]) {
			t.Errorf("the output shows %s", secret)
		}
	}
}

// The script holds its own copy of the nginx site, because it is copied to the
// VPS alone. It must stay the same as the example in docs/nginx.
func TestInstallInstanceNginxSiteMatchesDocs(t *testing.T) {
	t.Parallel()
	v := newInstanceVPS(t)
	v.mustRun("demo", "demo1.sudde.net")

	directives := func(conf string) string {
		var lines []string
		for _, line := range strings.Split(conf, "\n") {
			line, _, _ = strings.Cut(line, "#")
			if line = strings.TrimSpace(line); line != "" {
				lines = append(lines, line)
			}
		}
		return strings.Join(lines, "\n")
	}
	got := v.read(filepath.Join(v.etc, "nginx/sites-enabled/scribble-demo"))
	got = strings.ReplaceAll(got, filepath.Join(v.etc, "letsencrypt"), "/etc/letsencrypt")
	got = strings.ReplaceAll(got, filepath.Join(v.etc, "certbot"), "/var/www/certbot")
	want := v.read("../docs/nginx/demo1.sudde.net.conf")
	if directives(got) != directives(want) {
		t.Errorf("the site is\n%s\nwant\n%s", directives(got), directives(want))
	}
}

// Instances share the news and nothing else (ADR 19).
func TestInstallInstanceSharesOnlyTheNews(t *testing.T) {
	t.Parallel()
	v := newInstanceVPS(t)
	v.mustRun("anna", "anna.example.com")
	v.mustRun("anna-work", "work.example.com")

	a, b := v.env("anna"), v.env("anna-work")
	for _, key := range []string{"PORT", "SETUP_TOKEN", "SESSION_SECRET", "WEB_TOTP_SECRET"} {
		if a[key] == b[key] {
			t.Errorf("both instances have %s=%s", key, a[key])
		}
	}
	// Unset, so both use the server's default file (#349).
	for name, env := range map[string]map[string]string{"anna": a, "anna-work": b} {
		if v, ok := env["NEWS_FILE"]; ok {
			t.Errorf("%s has NEWS_FILE=%s, want the default", name, v)
		}
	}
	site := v.read(filepath.Join(v.etc, "nginx/sites-enabled/scribble-anna-work"))
	if !strings.Contains(site, "upstream scribble_anna_work {") {
		t.Errorf("no upstream of its own in the site:\n%s", site)
	}
}

func TestInstallInstancePort(t *testing.T) {
	t.Parallel()
	v := newInstanceVPS(t)
	// A stopped instance keeps its port, and other programs' ports are taken.
	v.fakeVPS.install("scribble-anna", "export PORT=\"127.0.0.1:8083\"\n")
	v.write(filepath.Join(v.state, "ss"), `LISTEN 0 4096 127.0.0.1:8082 0.0.0.0:*
LISTEN 0 4096 *:8084 *:*
LISTEN 0 4096 [::1]:8085 [::]:*
LISTEN 0 4096 127.0.0.53%lo:53 0.0.0.0:*
LISTEN 0 4096 127.0.0.1:18086 0.0.0.0:*
`)
	v.mustRun("isabel", "isabel.example.com")
	if got := v.env("isabel")["PORT"]; got != "127.0.0.1:8086" {
		t.Errorf("PORT is %s, want 127.0.0.1:8086", got)
	}
}

func TestInstallInstanceRefuses(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		args    []string
		prepare func(v *instanceVPS)
		want    string // in the output
	}{
		{"no arguments", nil, nil, "usage:"},
		{"no domain", []string{"isabel"}, nil, "usage:"},
		{"too many arguments", []string{"isabel", "isabel.example.com", "x"}, nil, "usage:"},
		{"empty name", []string{"", "isabel.example.com"}, nil, "invalid name"},
		{"name with a path", []string{"../x", "isabel.example.com"}, nil, "invalid name"},
		{"name in capitals", []string{"Isabel", "isabel.example.com"}, nil, "invalid name"},
		{"name with an underscore", []string{"isa_bel", "isabel.example.com"}, nil, "invalid name"},
		{"name that starts with a dash", []string{"-isabel", "isabel.example.com"}, nil, "invalid name"},
		{"name with a newline", []string{"isabel\nx", "isabel.example.com"}, nil, "invalid name"},
		{"long name", []string{strings.Repeat("a", 33), "isabel.example.com"}, nil, "invalid name"},
		// Its service would be the main server's.
		{"the main server's name", []string{"server", "isabel.example.com"}, nil, "main server"},
		{"domain without a dot", []string{"isabel", "localhost"}, nil, "invalid domain"},
		{"domain with a scheme", []string{"isabel", "https://isabel.example.com"}, nil, "invalid domain"},
		{"domain with a wildcard", []string{"isabel", "*.example.com"}, nil, "invalid domain"},
		{"domain with nginx syntax", []string{"isabel", "a.example.com;x"}, nil, "invalid domain"},
		{"an IP address", []string{"isabel", "192.0.2.1"}, nil, "invalid domain"},
		{"long domain", []string{"isabel", strings.Repeat("a.", 126) + "com"}, nil, "invalid domain"},

		{"folder exists", []string{"isabel", "isabel.example.com"}, func(v *instanceVPS) {
			v.fakeVPS.install("scribble-isabel", "PORT=:8083\n")
		}, "scribble-isabel already exists"},
		{"service exists", []string{"isabel", "isabel.example.com"}, func(v *instanceVPS) {
			v.write(filepath.Join(v.etc, "systemd/scribble-isabel.service"), "")
		}, "scribble-isabel.service already exists"},
		{"backup job exists", []string{"isabel", "isabel.example.com"}, func(v *instanceVPS) {
			v.write(filepath.Join(v.etc, "cron.d/scribble-isabel"), "")
		}, "cron.d/scribble-isabel already exists"},
		{"site exists", []string{"isabel", "isabel.example.com"}, func(v *instanceVPS) {
			v.write(filepath.Join(v.etc, "nginx/sites-available/scribble-isabel"), "")
		}, "sites-available/scribble-isabel already exists"},
		{"domain in use", []string{"isabel", "notes.example.com"}, nil, "nginx already serves notes.example.com"},
		{"domain in use on the next line", []string{"isabel", "www.example.com"}, nil, "nginx already serves www.example.com"},
		{"certificate that does not reload nginx", []string{"isabel", "isabel.example.com"}, func(v *instanceVPS) {
			if err := os.Mkdir(filepath.Join(v.etc, "letsencrypt/renewal"), 0o755); err != nil {
				v.t.Fatal(err)
			}
			v.write(filepath.Join(v.etc, "letsencrypt/renewal/isabel.example.com.conf"), "[renewalparams]\n")
		}, "certbot delete --cert-name isabel.example.com"},

		{"not root", []string{"isabel", "isabel.example.com"}, func(v *instanceVPS) {
			v.command("id", `echo 1000`)
		}, "sudo"},
		{"no main server", []string{"isabel", "isabel.example.com"}, func(v *instanceVPS) {
			if err := os.Remove(filepath.Join(v.root, "scribble/scribble-server")); err != nil {
				v.t.Fatal(err)
			}
		}, "no main server"},
		{"nginx is broken already", []string{"isabel", "isabel.example.com"}, func(v *instanceVPS) {
			v.mark("broken-nginx")
		}, "nginx: [emerg] broken"},
		{"ports can't be listed", []string{"isabel", "isabel.example.com"}, func(v *instanceVPS) {
			v.command("ss", `exit 1`)
		}, "ports"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			v := newInstanceVPS(t)
			if tc.prepare != nil {
				tc.prepare(v)
			}
			before := v.files()

			out, code := v.run(tc.args...)
			if code != 2 {
				t.Errorf("exit code %d, want 2", code)
			}
			if !strings.Contains(out, tc.want) {
				t.Errorf("no %q in the output:\n%s", tc.want, out)
			}
			if after := v.files(); after != before {
				t.Errorf("the files changed from\n%s\nto\n%s", before, after)
			}
			v.wantLog("systemctl.log")
			if _, err := os.Stat(filepath.Join(v.state, "certbot.log")); err == nil {
				t.Error("certbot ran")
			}
		})
	}
}

// Two runs at the same time could pick the same port.
func TestInstallInstanceRefusesSecondRun(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("flock"); err != nil {
		t.Skip("no flock")
	}
	v := newInstanceVPS(t)
	// certbot starts the second run in the middle of the first.
	v.command("certbot", `bash install-instance.sh anna anna.example.com; echo "second run: $?"; exit 1`)
	out, _ := v.run("isabel", "isabel.example.com")
	wantLines(t, out, "another install-instance.sh is running", "second run: 2")
}

// Both scripts are copied to the VPS alone, so each has its own port_of. They
// must read .env the same way.
func TestPortOfIsTheSame(t *testing.T) {
	t.Parallel()
	portOf := regexp.MustCompile(`(?ms)^port_of\(\) \{\n.*?^\}$`)
	var bodies []string
	for _, script := range []string{"deploy.sh", "install-instance.sh"} {
		raw, err := os.ReadFile(script)
		if err != nil {
			t.Fatal(err)
		}
		body := portOf.FindString(string(raw))
		if body == "" {
			t.Fatalf("no port_of in %s", script)
		}
		bodies = append(bodies, body)
	}
	if bodies[0] != bodies[1] {
		t.Errorf("port_of differs:\n%s\n%s", bodies[0], bodies[1])
	}
}

// A name in a comment, or a part of another name, is not in use.
func TestInstallInstanceSimilarDomains(t *testing.T) {
	t.Parallel()
	for _, domain := range []string{"old.example.com", "example.com", "my.notes.example.com"} {
		t.Run(domain, func(t *testing.T) {
			t.Parallel()
			newInstanceVPS(t).mustRun("isabel", domain)
		})
	}
}

// A lost SSH connection or a kill in the middle removes what was added too.
func TestInstallInstanceInterrupted(t *testing.T) {
	t.Parallel()
	for _, signal := range []string{"HUP", "INT", "TERM"} {
		t.Run(signal, func(t *testing.T) {
			t.Parallel()
			v := newInstanceVPS(t)
			before := v.files()
			// certbot's parent is the script.
			v.command("certbot", `kill -`+signal+` $PPID`)

			out, code := v.run("isabel", "isabel.example.com")
			if code == 0 {
				t.Errorf("the install succeeded:\n%s", out)
			}
			if after := v.files(); after != before {
				t.Errorf("the files changed from\n%s\nto\n%s", before, after)
			}
		})
	}
}

// Each failed step says what failed and removes what the run added, so the
// same command works once the cause is fixed.
func TestInstallInstanceFailsAndRetries(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		marker string
		want   []string // in the output
	}{
		{"service does not start", "norestart---now", []string{"start the service scribble-isabel", "the log of scribble-isabel"}},
		{"service does not answer", "down-8083", []string{"wait for http://127.0.0.1:8083/healthz", "the log of scribble-isabel"}},
		{"nginx does not reload", "norestart-nginx", []string{"reload nginx"}},
		{"no certificate", "no-cert", []string{"get a certificate for isabel.example.com", "Challenge failed for domain", "DNS"}},
		{"HTTPS does not answer", "down-", []string{"wait for https://isabel.example.com/healthz", "certbot delete --cert-name isabel.example.com"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			v := newInstanceVPS(t)
			before := v.files()
			v.mark(tc.marker)

			out, code := v.run("isabel", "isabel.example.com")
			if code != 1 {
				t.Errorf("exit code %d, want 1", code)
			}
			for _, want := range append(tc.want, "FAILED: ", "run the same command again") {
				if !strings.Contains(out, want) {
					t.Errorf("no %q in the output:\n%s", want, out)
				}
			}
			if strings.Contains(out, "Setup token") {
				t.Errorf("the output shows a setup token:\n%s", out)
			}
			if after := v.files(); after != before {
				t.Errorf("the files changed from\n%s\nto\n%s", before, after)
			}
			wantLines(t, v.read(filepath.Join(v.state, "systemctl.log")), "disable --now scribble-isabel")

			if err := os.Remove(filepath.Join(v.state, tc.marker)); err != nil {
				t.Fatal(err)
			}
			v.mustRun("isabel", "isabel.example.com")
		})
	}
}
