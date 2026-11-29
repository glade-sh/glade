package gladecli

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/cliui"
)

func TestRunCompletionShells(t *testing.T) {
	tests := []struct {
		shell string
		want  []string
	}{
		{"bash", []string{"# bash completion for glade", "complete -F _glade_completion glade"}},
		{" ZSH ", []string{"#compdef glade", "_describe -t commands 'glade commands' commands", "'*:file:_files'"}},
		{"fish", []string{"complete -c glade"}},
	}
	for _, tt := range tests {
		var buf bytes.Buffer
		if err := runCompletion([]string{tt.shell}, &buf); err != nil {
			t.Fatalf("%q: %v", tt.shell, err)
		}
		for _, want := range tt.want {
			if !strings.Contains(buf.String(), want) {
				t.Errorf("%q output missing %q", tt.shell, want)
			}
		}
		for _, name := range cliui.CommandNames() {
			if !strings.Contains(buf.String(), name) {
				t.Errorf("%q output missing command %q", tt.shell, name)
				break
			}
		}
	}
}

func TestRunCompletionRejectsBadArguments(t *testing.T) {
	var buf bytes.Buffer
	if err := runCompletion(nil, &buf); err == nil || !strings.Contains(err.Error(), "usage: glade completion") {
		t.Fatalf("no args: %v", err)
	}
	if err := runCompletion([]string{"bash", "zsh"}, &buf); err == nil {
		t.Fatal("two args must fail")
	}
	if err := runCompletion([]string{"powershell"}, &buf); err == nil || !strings.Contains(err.Error(), `unsupported completion shell "powershell"`) {
		t.Fatalf("unknown shell: %v", err)
	}
}

type completionFailWriter struct{ n int }

func (w *completionFailWriter) Write(p []byte) (int, error) {
	if w.n <= 0 {
		return 0, errors.New("write failed")
	}
	w.n--
	return len(p), nil
}

func TestCompletionWritersPropagateWriteErrors(t *testing.T) {
	writers := map[string]func(*completionFailWriter) error{
		"bash": func(w *completionFailWriter) error { return writeBashCompletion(w) },
		"zsh":  func(w *completionFailWriter) error { return writeZshCompletion(w) },
		"fish": func(w *completionFailWriter) error { return writeFishCompletion(w) },
	}
	for name, fn := range writers {
		var total int
		for n := 0; n < 4000; n++ {
			if err := fn(&completionFailWriter{n: n}); err == nil {
				total = n
				break
			}
		}
		if total == 0 {
			t.Fatalf("%s: write errors not propagated", name)
		}
		// Failing at every write position must surface an error.
		for n := 0; n < total; n++ {
			if err := fn(&completionFailWriter{n: n}); err == nil {
				t.Fatalf("%s: write failure at position %d was swallowed", name, n)
			}
		}
	}
}
