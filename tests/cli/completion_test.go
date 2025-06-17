package cli_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

func TestBashCompletion(t *testing.T) {
	r := run("completion", "bash")
	if r.code != cli.OK || !strings.Contains(r.out, "complete -o filenames -F _hoistwright hoistwright") {
		t.Fatalf("%+v", r)
	}
	for _, want := range []string{"rtt)", "simulate)", "--template", "--control", "--svg", "= explain ]", "traction waiting zoning",
		`car) opts="--depth --json --list --load --units --width"`} {
		if !strings.Contains(r.out, want) {
			t.Errorf("missing %q", want)
		}
	}
	// on Windows bash may be the WSL launcher, which cannot read this path
	bash, err := exec.LookPath("bash")
	if err != nil || runtime.GOOS == "windows" {
		t.Skip("no bash to check the script with")
	}
	path := filepath.Join(t.TempDir(), "hoistwright.bash")
	if err := os.WriteFile(path, []byte(r.out), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(bash, "-n", path).CombinedOutput(); err != nil {
		t.Errorf("bash -n: %v\n%s", err, out)
	}
}

func TestZshCompletion(t *testing.T) {
	r := run("completion", "zsh")
	if r.code != cli.OK || !strings.HasPrefix(r.out, "#compdef hoistwright") {
		t.Fatalf("%+v", r)
	}
	for _, want := range []string{"_describe command cmds", "'--seed[", "explain) _values topic", "*:file:_files"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(r.out, "[the drawing's") {
		t.Error("an apostrophe left inside a zsh option")
	}
}

func TestCompletionMistakes(t *testing.T) {
	for _, args := range [][]string{{"completion"}, {"completion", "fish"}, {"completion", "bash", "zsh"}} {
		if r := run(args...); r.code != cli.Usage {
			t.Fatalf("%v: %+v", args, r)
		}
	}
}
