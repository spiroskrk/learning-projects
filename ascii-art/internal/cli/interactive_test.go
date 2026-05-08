package cli

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestRunInteractiveValidBannerChoices(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantBanner string
	}{
		{
			name:       "standard",
			input:      "hello\n1\n",
			wantBanner: "banners/standard.txt",
		},
		{
			name:       "shadow",
			input:      "hello\n2\n",
			wantBanner: "banners/shadow.txt",
		},
		{
			name:       "thinkertoy",
			input:      "hello\n3\n",
			wantBanner: "banners/thinkertoy.txt",
		},
		{
			name:       "trims banner whitespace",
			input:      "hello\n 2 \n",
			wantBanner: "banners/shadow.txt",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer

			gotText, gotBanner, exit, err := runInteractive(strings.NewReader(tt.input), &out)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if exit {
				t.Fatal("exit = true, want false")
			}
			if gotText != "hello" {
				t.Fatalf("text = %q, want %q", gotText, "hello")
			}
			if gotBanner != tt.wantBanner {
				t.Fatalf("banner = %q, want %q", gotBanner, tt.wantBanner)
			}
			if !strings.Contains(out.String(), "Choose the number of the desired banner:") {
				t.Fatalf("expected banner menu in output, got %q", out.String())
			}
		})
	}
}

func TestRunInteractiveRetriesEmptyText(t *testing.T) {
	var out bytes.Buffer

	text, bannerPath, exit, err := runInteractive(strings.NewReader("\nhello\n1\n"), &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if exit {
		t.Fatal("exit = true, want false")
	}
	if text != "hello" {
		t.Fatalf("text = %q, want %q", text, "hello")
	}
	if bannerPath != "banners/standard.txt" {
		t.Fatalf("bannerPath = %q, want %q", bannerPath, "banners/standard.txt")
	}
	if !strings.Contains(out.String(), "No valid string input") {
		t.Fatalf("expected empty text warning in output, got %q", out.String())
	}
}

func TestRunInteractiveAcceptsWhitespaceText(t *testing.T) {
	var out bytes.Buffer

	text, bannerPath, exit, err := runInteractive(strings.NewReader("   \n1\n"), &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if exit {
		t.Fatal("exit = true, want false")
	}
	if text != "   " {
		t.Fatalf("text = %q, want three spaces", text)
	}
	if bannerPath != "banners/standard.txt" {
		t.Fatalf("bannerPath = %q, want %q", bannerPath, "banners/standard.txt")
	}
}

func TestRunInteractiveRetriesInvalidBannerChoices(t *testing.T) {
	var out bytes.Buffer

	text, bannerPath, exit, err := runInteractive(strings.NewReader("hello\n9\nabc\n\n2\n"), &out)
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

	const wantWarnings = 3
	if gotWarnings := strings.Count(out.String(), "Invalid banner choice"); gotWarnings != wantWarnings {
		t.Fatalf("invalid banner warnings = %d, want %d; output %q", gotWarnings, wantWarnings, out.String())
	}
}

func TestRunInteractiveExitAtTextPrompt(t *testing.T) {
	var out bytes.Buffer

	text, bannerPath, exit, err := runInteractive(strings.NewReader("/exit\n"), &out)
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

func TestRunInteractiveExitAtBannerPrompt(t *testing.T) {
	var out bytes.Buffer

	text, bannerPath, exit, err := runInteractive(strings.NewReader("hello\n/exit\n"), &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !exit {
		t.Fatal("exit = false, want true")
	}
	if text != "" {
		t.Fatalf("text = %q, want empty when exiting from banner prompt", text)
	}
	if bannerPath != "" {
		t.Fatalf("bannerPath = %q, want empty", bannerPath)
	}
}

func TestRunInteractivePreservesEscapedNewlineText(t *testing.T) {
	var out bytes.Buffer

	text, bannerPath, exit, err := runInteractive(strings.NewReader("Hello\\nThere\n1\n"), &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if exit {
		t.Fatal("exit = true, want false")
	}
	if text != "Hello\\nThere" {
		t.Fatalf("text = %q, want %q", text, "Hello\\nThere")
	}
	if bannerPath != "banners/standard.txt" {
		t.Fatalf("bannerPath = %q, want %q", bannerPath, "banners/standard.txt")
	}
}

func TestRunInteractiveReturnsErrorOnEOFBeforeText(t *testing.T) {
	var out bytes.Buffer

	text, bannerPath, exit, err := runInteractive(strings.NewReader(""), &out)
	if err == nil {
		t.Fatal("expected EOF error, got nil")
	}
	if !errors.Is(err, io.EOF) {
		t.Fatalf("err = %v, want EOF", err)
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

func TestRunInteractiveReturnsErrorOnEOFBeforeBanner(t *testing.T) {
	var out bytes.Buffer

	text, bannerPath, exit, err := runInteractive(strings.NewReader("hello\n"), &out)
	if err == nil {
		t.Fatal("expected EOF error, got nil")
	}
	if !errors.Is(err, io.EOF) {
		t.Fatalf("err = %v, want EOF", err)
	}
	if !exit {
		t.Fatal("exit = false, want true")
	}
	if text != "" {
		t.Fatalf("text = %q, want empty after banner EOF", text)
	}
	if bannerPath != "" {
		t.Fatalf("bannerPath = %q, want empty", bannerPath)
	}
}
