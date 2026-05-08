package cli

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestRunArgumentMode(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantText   string
		wantBanner string
		wantErr    string
	}{
		{
			name:       "text only defaults to standard",
			args:       []string{"ascii-art", "hello"},
			wantText:   "hello",
			wantBanner: "banners/standard.txt",
		},
		{
			name:       "standard without extension",
			args:       []string{"ascii-art", "hello", "standard"},
			wantText:   "hello",
			wantBanner: "banners/standard.txt",
		},
		{
			name:       "standard with extension",
			args:       []string{"ascii-art", "hello", "standard.txt"},
			wantText:   "hello",
			wantBanner: "banners/standard.txt",
		},
		{
			name:       "shadow without extension",
			args:       []string{"ascii-art", "hello", "shadow"},
			wantText:   "hello",
			wantBanner: "banners/shadow.txt",
		},
		{
			name:       "shadow with extension",
			args:       []string{"ascii-art", "hello", "shadow.txt"},
			wantText:   "hello",
			wantBanner: "banners/shadow.txt",
		},
		{
			name:       "thinkertoy without extension",
			args:       []string{"ascii-art", "hello", "thinkertoy"},
			wantText:   "hello",
			wantBanner: "banners/thinkertoy.txt",
		},
		{
			name:       "thinkertoy with extension",
			args:       []string{"ascii-art", "hello", "thinkertoy.txt"},
			wantText:   "hello",
			wantBanner: "banners/thinkertoy.txt",
		},
		{
			name:    "missing text",
			args:    []string{"ascii-art"},
			wantErr: "missing string argument",
		},
		{
			name:    "empty args",
			args:    []string{},
			wantErr: "missing string argument",
		},
		{
			name:    "empty text",
			args:    []string{"ascii-art", ""},
			wantErr: "empty string is not valid",
		},
		{
			name:    "invalid banner name",
			args:    []string{"ascii-art", "hello", "unknown"},
			wantErr: "invalid banner file: unknown",
		},
		{
			name:    "numeric banner is invalid in argument mode",
			args:    []string{"ascii-art", "hello", "1"},
			wantErr: "invalid banner file: 1",
		},
		{
			name:    "too many arguments",
			args:    []string{"ascii-art", "hello", "standard", "extra"},
			wantErr: "only two arguments are allowed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotText, gotBanner, err := RunArgumentMode(tt.args)
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("expected error containing %q, got %q", tt.wantErr, err.Error())
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gotText != tt.wantText {
				t.Fatalf("text = %q, want %q", gotText, tt.wantText)
			}
			if gotBanner != tt.wantBanner {
				t.Fatalf("banner = %q, want %q", gotBanner, tt.wantBanner)
			}
		})
	}
}

func TestPickModeUsesArgumentMode(t *testing.T) {
	text, bannerPath, exit, err := PickMode([]string{"ascii-art", "hello", "shadow"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if exit {
		t.Fatal("exit = true, want false")
	}
	if text != "hello" {
		t.Fatalf("text = %q, want %q", text, "hello")
	}
	if bannerPath != "banners/shadow.txt" {
		t.Fatalf("bannerPath = %q, want %q", bannerPath, "banners/shadow.txt")
	}
}

func TestPickModeUsesInteractiveMode(t *testing.T) {
	oldStdin := os.Stdin
	oldStdout := os.Stdout
	t.Cleanup(func() {
		os.Stdin = oldStdin
		os.Stdout = oldStdout
	})

	stdinReader, stdinWriter, err := os.Pipe()
	if err != nil {
		t.Fatalf("create stdin pipe: %v", err)
	}
	t.Cleanup(func() {
		stdinReader.Close()
	})

	devNull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatalf("open dev null: %v", err)
	}
	t.Cleanup(func() {
		devNull.Close()
	})

	os.Stdin = stdinReader
	os.Stdout = devNull

	go func() {
		fmt.Fprintln(stdinWriter, "/exit")
		stdinWriter.Close()
	}()

	text, bannerPath, exit, err := PickMode([]string{"ascii-art"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !exit {
		t.Fatal("exit = false, want true")
	}
	if text != "" {
		t.Fatalf("text = %q, want empty", text)
	}
	if bannerPath != "" {
		t.Fatalf("bannerPath = %q, want empty", bannerPath)
	}
}
