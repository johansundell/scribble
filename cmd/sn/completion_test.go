package main

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestCmdCompletion(t *testing.T) {
	cases := map[string]struct {
		args    []string
		wantErr string
	}{
		"default bash":      {nil, ""},
		"explicit bash":     {[]string{"bash"}, ""},
		"unsupported shell": {[]string{"zsh"}, `unsupported shell "zsh" (supported: bash)`},
		"unsupported fish":  {[]string{"fish"}, `unsupported shell "fish" (supported: bash)`},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			err := cmdCompletion(&out, tc.args)
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("got error %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !strings.Contains(out.String(), "complete -F _sn sn") {
				t.Errorf("expected bash completion script, got %q", out.String())
			}
		})
	}
}

func TestRunCompletionWithoutToken(t *testing.T) {
	// completion must work without SCRIBBLE_TOKEN set (e.g. when sourced in .bashrc).
	orig := os.Getenv("SCRIBBLE_TOKEN")
	defer os.Setenv("SCRIBBLE_TOKEN", orig)
	os.Unsetenv("SCRIBBLE_TOKEN")

	var buf bytes.Buffer
	if err := runWith(&buf, []string{"completion"}); err != nil {
		t.Fatalf("run(completion) failed without token: %v", err)
	}
	if !strings.Contains(buf.String(), "complete -F _sn sn") {
		t.Errorf("expected bash completion script, got %q", buf.String())
	}

	buf.Reset()
	if err := runWith(&buf, []string{"completion", "bash"}); err != nil {
		t.Fatalf("run(completion, bash) failed without token: %v", err)
	}
	if err := runWith(&buf, []string{"completion", "unknown"}); err == nil {
		t.Fatal("run(completion, unknown) should have failed")
	}
}

func TestBashCompletionSyntaxAndBehavior(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash not found in PATH")
	}

	var scriptBuf bytes.Buffer
	if err := cmdCompletion(&scriptBuf, nil); err != nil {
		t.Fatal(err)
	}
	script := scriptBuf.String()

	// Verify syntax using bash -n
	syntaxCheck := exec.Command("bash", "-n")
	syntaxCheck.Stdin = strings.NewReader(script)
	if out, err := syntaxCheck.CombinedOutput(); err != nil {
		t.Fatalf("bash completion syntax error: %v\nOutput: %s", err, string(out))
	}

	// Test shell execution and completion behaviors inside bash
	bashTest := `
` + script + `

# Verify registration
complete -p sn >/dev/null 2>&1 || { echo "registration failed"; exit 1; }

# Mock sn for completion callbacks
sn() {
    if [[ "$1" == "ls" ]]; then
        echo "Groceries"
        echo "Shopping List"
        echo "📌 Work Notes"
        echo "-todo"
    elif [[ "$1" == "deleted" ]]; then
        echo "2026-10-20 12:00  30  Old Plans"
        echo "2026-10-19 09:30  7  Old Plans"
        echo "2026-10-18 08:15  12  Recipes"
        echo "2026-10-17 08:15  5  -done"
    elif [[ "$1" == "projects" ]]; then
        echo "home"
        echo "work"
    fi
}

# Helper to run _sn with COMP_WORDS and COMP_CWORD
run_comp() {
    COMP_WORDS=("$@")
    COMP_CWORD=$(( ${#COMP_WORDS[@]} - 1 ))
    _sn
}

# 1. Complete top-level subcommands
run_comp "sn" "sh"
if [[ "${COMPREPLY[*]}" != "show share" ]]; then
    echo "subcommand completion failed: expected 'show share', got '${COMPREPLY[*]}'"
    exit 2
fi

# 2. Complete titles (unquoted, with space escaping)
run_comp "sn" "show" "Shop"
if [[ "${COMPREPLY[*]}" != 'Shopping\ List' ]]; then
    echo "title completion failed: expected 'Shopping\\ List', got '${COMPREPLY[*]}'"
    exit 3
fi

# 3. Complete titles (case-insensitive)
run_comp "sn" "show" "groc"
if [[ "${COMPREPLY[*]}" != 'Groceries' ]]; then
    echo "case-insensitive title completion failed: expected 'Groceries', got '${COMPREPLY[*]}'"
    exit 4
fi

# 4. Complete titles with quotes
run_comp "sn" "edit" '"Shop'
if [[ "${COMPREPLY[*]}" != 'Shopping List' ]]; then
    echo "quoted title completion failed: expected 'Shopping List', got '${COMPREPLY[*]}'"
    exit 5
fi

# 5. Complete projects
run_comp "sn" "projects" "ho"
if [[ "${COMPREPLY[*]}" != 'home' ]]; then
    echo "project completion failed: expected 'home', got '${COMPREPLY[*]}'"
    exit 6
fi

# 6. Complete projects with hash
run_comp "sn" "projects" "#ho"
if [[ "${COMPREPLY[*]}" != '#home' ]]; then
    echo "project with hash completion failed: expected '#home', got '${COMPREPLY[*]}'"
    exit 7
fi

# 7. Complete completion shell argument
run_comp "sn" "completion" "ba"
if [[ "${COMPREPLY[*]}" != 'bash' ]]; then
    echo "completion shell argument failed: expected 'bash', got '${COMPREPLY[*]}'"
    exit 8
fi

# 8. Complete help command argument
run_comp "sn" "help" "ed"
if [[ "${COMPREPLY[*]}" != 'edit' ]]; then
    echo "help argument failed: expected 'edit', got '${COMPREPLY[*]}'"
    exit 9
fi

# 9. Flags before the title are skipped
run_comp "sn" "restore" "-y" "Shop"
if [[ "${COMPREPLY[*]}" != 'Shopping\ List' ]]; then
    echo "title after -y failed: expected 'Shopping\\ List', got '${COMPREPLY[*]}'"
    exit 10
fi
run_comp "sn" "show" "-r" "3" "groc"
if [[ "${COMPREPLY[*]}" != 'Groceries' ]]; then
    echo "title after -r 3 failed: expected 'Groceries', got '${COMPREPLY[*]}'"
    exit 11
fi

# 10. No titles for the value of -r, a flag being typed, or a later argument
for words in "show -r G" "show -" "restore Groceries G"; do
    run_comp sn $words
    if [[ ${#COMPREPLY[@]} -ne 0 ]]; then
        echo "expected no completion for '$words', got '${COMPREPLY[*]}'"
        exit 12
    fi
done

# 11. After --, a word starting with - is a title
run_comp "sn" "show" "--" "-t"
if [[ "${COMPREPLY[*]}" != '-todo' ]]; then
    echo "title after -- failed: expected '-todo', got '${COMPREPLY[*]}'"
    exit 13
fi

# 12. Commands without flags take a title that starts with -
run_comp "sn" "edit" "-t"
if [[ "${COMPREPLY[*]}" != '-todo' ]]; then
    echo "edit title starting with - failed: expected '-todo', got '${COMPREPLY[*]}'"
    exit 15
fi

# 13. -r=3 arrives as -r, =, 3
run_comp "sn" "show" "-r" "=" "3" "groc"
if [[ "${COMPREPLY[*]}" != 'Groceries' ]]; then
    echo "title after -r=3 failed: expected 'Groceries', got '${COMPREPLY[*]}'"
    exit 16
fi

# 14. undelete completes deleted titles, once each
run_comp "sn" "undelete" "old"
if [[ "${COMPREPLY[*]}" != 'Old\ Plans' ]]; then
    echo "undelete completion failed: expected 'Old\\ Plans', got '${COMPREPLY[*]}'"
    exit 14
fi
run_comp "sn" "undelete" "3"
if [[ ${#COMPREPLY[@]} -ne 0 ]]; then
    echo "undelete offered an ID: got '${COMPREPLY[*]}'"
    exit 23
fi
run_comp "sn" "undelete" "--" "-d"
if [[ "${COMPREPLY[*]}" != '-done' ]]; then
    echo "title after undelete -- failed: expected '-done', got '${COMPREPLY[*]}'"
    exit 24
fi
COMPREPLY=()
run_comp "sn" "undelete" "--id" ""
if [[ ${#COMPREPLY[@]} -ne 0 ]]; then
    echo "undelete --id offered titles: got '${COMPREPLY[*]}'"
    exit 25
fi

# 15. a pinned note completes without its pin mark, also for pin and unpin
run_comp "sn" "unpin" "wor"
if [[ "${COMPREPLY[*]}" != 'Work\ Notes' ]]; then
    echo "pinned title completion failed: expected 'Work\\ Notes', got '${COMPREPLY[*]}'"
    exit 17
fi

# 16. cat completes as a command, and titles after it as for show
run_comp "sn" "ca"
if [[ "${COMPREPLY[*]}" != 'cat' ]]; then
    echo "cat completion failed: expected 'cat', got '${COMPREPLY[*]}'"
    exit 20
fi
run_comp "sn" "cat" "-r" "3" "groc"
if [[ "${COMPREPLY[*]}" != 'Groceries' ]]; then
    echo "title after cat -r 3 failed: expected 'Groceries', got '${COMPREPLY[*]}'"
    exit 21
fi
run_comp "sn" "cat" "--" "-t"
if [[ "${COMPREPLY[*]}" != '-todo' ]]; then
    echo "title after cat -- failed: expected '-todo', got '${COMPREPLY[*]}'"
    exit 22
fi

# 17. appendcode completes as a command, and titles after it
run_comp "sn" "appendc"
if [[ "${COMPREPLY[*]}" != 'appendcode' ]]; then
    echo "appendcode completion failed: expected 'appendcode', got '${COMPREPLY[*]}'"
    exit 18
fi
run_comp "sn" "appendcode" "groc"
if [[ "${COMPREPLY[*]}" != 'Groceries' ]]; then
    echo "title after appendcode failed: expected 'Groceries', got '${COMPREPLY[*]}'"
    exit 19
fi

# 18. news completes its flag
run_comp "sn" "news" "--"
if [[ "${COMPREPLY[*]}" != '--clear' ]]; then
    echo "news completion failed: expected '--clear', got '${COMPREPLY[*]}'"
    exit 26
fi

# 19. share completes titles, flags and expiries; --expires=7d arrives as
# --expires, =, 7d
while IFS='|' read -r words want; do
    COMPREPLY=()
    eval "run_comp sn share $words"
    if [[ "${COMPREPLY[*]}" != "$want" ]]; then
        echo "'share $words' failed: expected '$want', got '${COMPREPLY[*]}'"
        exit 27
    fi
done <<'EOF'
groc|Groceries
--edit groc|Groceries
--expires 7d groc|Groceries
--expires = 7d groc|Groceries
-- -t|-todo
Groceries G|
-|--expires --edit --stop
Groceries --e|--expires --edit
--expires ''|1h 1d 7d 30d never
Groceries --expires 1|1h 1d
Groceries --expires =|1h 1d 7d 30d never
Groceries --expires = n|never
EOF
[[ $? -eq 0 ]] || exit 27
`

	cmd := exec.Command("bash", "-c", bashTest)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("bash completion behavior test failed: %v\nOutput: %s", err, string(out))
	}
}
