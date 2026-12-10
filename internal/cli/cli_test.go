package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// failingWriter simulates an output stream that cannot be written to.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}

func TestRunHelp(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	var stdout, stderr strings.Builder
	code := Run([]string{"--help"}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	for _, want := range []string{"PANYX", "Find the fault. Cut through the noise.", "Usage:", "analyze <file>", "analyze -"} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("stdout = %q, want it to contain %q", stdout.String(), want)
		}
	}
	if strings.Contains(stdout.String(), "\x1b[") {
		t.Errorf("stdout = %q, want plain output when NO_COLOR is set", stdout.String())
	}
	if stderr.String() != "" {
		t.Errorf("stderr = %q, want empty", stderr.String())
	}
}

func TestRunColor(t *testing.T) {
	for _, tt := range []struct {
		name      string
		noColor   string
		wantColor bool
	}{
		{"enabled by default", "", true},
		{"disabled with NO_COLOR", "1", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("NO_COLOR", tt.noColor)

			var stdout, stderr strings.Builder
			if code := Run([]string{"--help"}, strings.NewReader(""), &stdout, &stderr); code != 0 {
				t.Fatalf("exit code = %d, want 0", code)
			}
			if got := strings.Contains(stdout.String(), "\x1b["); got != tt.wantColor {
				t.Errorf("help has ANSI color = %t, want %t", got, tt.wantColor)
			}
			if tt.wantColor {
				for _, want := range []string{
					"\x1b[1;36mPANYX\x1b[0m",
					"\x1b[35mFind the fault. Cut through the noise.\x1b[0m",
					"\x1b[32mpanyx analyze <file>\x1b[0m",
					"\x1b[33mAnalysis is not implemented yet.\x1b[0m",
				} {
					if !strings.Contains(stdout.String(), want) {
						t.Errorf("help missing styled text %q", want)
					}
				}
			}

			stdout.Reset()
			stderr.Reset()
			if code := Run([]string{"unknown"}, strings.NewReader(""), &stdout, &stderr); code != 2 {
				t.Fatalf("exit code = %d, want 2", code)
			}
			if got := strings.Contains(stderr.String(), "\x1b["); got != tt.wantColor {
				t.Errorf("error has ANSI color = %t, want %t", got, tt.wantColor)
			}
		})
	}
}

func TestRunHelpWriteError(t *testing.T) {
	var stderr strings.Builder
	code := Run([]string{"--help"}, strings.NewReader(""), failingWriter{}, &stderr)
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "write failed") {
		t.Errorf("stderr = %q, want write error", stderr.String())
	}
}

func TestRunUnknownCommand(t *testing.T) {
	var stdout, stderr strings.Builder
	code := Run([]string{"unknown"}, strings.NewReader(""), &stdout, &stderr)
	if code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
	if stdout.String() != "" {
		t.Errorf("stdout = %q, want empty", stdout.String())
	}
	if !strings.Contains(stderr.String(), "Unknown Command") {
		t.Errorf("stderr = %q, want unknown command error", stderr.String())
	}
}

func TestRunInvalidAnalyzeArguments(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{"missing input", []string{"analyze"}},
		{"empty input", []string{"analyze", ""}},
		{"extra input", []string{"analyze", "first.log", "second.log"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr strings.Builder
			code := Run(tt.args, strings.NewReader(""), &stdout, &stderr)
			if code != 2 {
				t.Errorf("exit code = %d, want 2", code)
			}
			if stdout.String() != "" {
				t.Errorf("stdout = %q, want empty", stdout.String())
			}
			if !strings.Contains(stderr.String(), "Usage:") || !strings.Contains(stderr.String(), "analyze") {
				t.Errorf("stderr = %q, want analyze usage", stderr.String())
			}
		})
	}
}

func TestRunMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.log")
	var stdout, stderr strings.Builder
	code := Run([]string{"analyze", path}, strings.NewReader(""), &stdout, &stderr)
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if stdout.String() != "" {
		t.Errorf("stdout = %q, want empty", stdout.String())
	}
	if !strings.Contains(stderr.String(), path) {
		t.Errorf("stderr = %q, want file error containing %q", stderr.String(), path)
	}
}

func TestRunAnalysisUnavailable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "panic.log")
	if err := os.WriteFile(path, []byte("panic: example\n"), 0600); err != nil {
		t.Fatal(err)
	}

	// Until analysis is implemented, neither input source should report success.
	for _, tt := range []struct {
		name  string
		input string
	}{
		{"file", path},
		{"stdin", "-"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr strings.Builder
			code := Run([]string{"analyze", tt.input}, strings.NewReader("panic: example\n"), &stdout, &stderr)
			if code != 1 {
				t.Errorf("exit code = %d, want 1", code)
			}
			if stdout.String() != "" {
				t.Errorf("stdout = %q, want empty", stdout.String())
			}
			if !strings.Contains(stderr.String(), "not implemented") {
				t.Errorf("stderr = %q, want analysis unavailable message", stderr.String())
			}
		})
	}
}
