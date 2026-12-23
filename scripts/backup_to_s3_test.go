package scripts

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// runBackupToS3 runs backup-to-s3.sh on a root with the given folders, and an
// aws that writes down its arguments and fails for a destination that holds
// "broken". It returns the aws calls, the output and the exit code.
func runBackupToS3(t *testing.T, root string, dirs []string, args ...string) (calls []string, out string, code int) {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("the script runs on the Linux VPS")
	}
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	for _, d := range dirs {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	bin := t.TempDir()
	log := filepath.Join(bin, "aws.log")
	fake := "#!/bin/sh\necho \"$*\" >> \"$AWS_LOG\"\ncase \"$4\" in *broken*) exit 1 ;; esac\n"
	if err := os.WriteFile(filepath.Join(bin, "aws"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", append([]string{"backup-to-s3.sh"}, args...)...)
	cmd.Env = append(os.Environ(),
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"AWS_LOG="+log,
		"ROOT="+root,
	)
	raw, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(log); err == nil {
		calls = strings.Split(strings.TrimSpace(string(b)), "\n")
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return calls, string(raw), code
}

func syncCall(root, name string) string {
	return "s3 sync " + filepath.Join(root, name, "backups") + " s3://my-bucket/" + name +
		"/ --exclude * --include scribble_*.db.gz --no-progress"
}

func TestBackupToS3EveryInstance(t *testing.T) {
	root := t.TempDir()
	calls, out, code := runBackupToS3(t, root,
		[]string{"scribble/backups", "scribble-demo", "scribble-isabel/backups", "other/backups"}, "my-bucket")
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, out)
	}
	want := []string{syncCall(root, "scribble"), syncCall(root, "scribble-isabel")}
	if !slices.Equal(calls, want) {
		t.Errorf("aws calls:\n%q\nwant:\n%q", calls, want)
	}
}

func TestBackupToS3OneFails(t *testing.T) {
	root := t.TempDir()
	calls, out, code := runBackupToS3(t, root,
		[]string{"scribble/backups", "scribble-broken/backups", "scribble-isabel/backups"}, "my-bucket")
	if code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
	if len(calls) != 3 {
		t.Errorf("aws calls: %q, want all three servers", calls)
	}
	wantLines(t, out, "scribble: ok", "scribble-broken: FAILED", "scribble-isabel: ok")
}

func TestBackupToS3NothingToCopy(t *testing.T) {
	calls, out, code := runBackupToS3(t, t.TempDir(), []string{"scribble"}, "my-bucket")
	if code != 1 || len(calls) != 0 || !strings.Contains(out, "no backups folder") {
		t.Errorf("exit %d, calls %q\n%s", code, calls, out)
	}
}

func TestBackupToS3RefusesBadArguments(t *testing.T) {
	for _, args := range [][]string{nil, {""}, {"s3://my-bucket"}, {"my-bucket/path"}, {"my-bucket", "more"}} {
		calls, out, code := runBackupToS3(t, t.TempDir(), []string{"scribble/backups"}, args...)
		if code != 2 || len(calls) != 0 || !strings.Contains(out, "usage:") {
			t.Errorf("%q: exit %d, calls %q\n%s", args, code, calls, out)
		}
	}
}
