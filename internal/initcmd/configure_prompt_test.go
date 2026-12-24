package initcmd

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zachahn/squiggly/internal/config"
	"github.com/zachahn/squiggly/internal/prose"
)

func TestConfigurePrompt(t *testing.T) {
	cases := map[string]struct {
		prompt     string
		input      string
		isTerminal bool
		wantPrompt string
		wantOutput string
		wantErr    error
	}{
		"absent":              {"", "", false, prose.DefaultSystemPrompt, "Wrote ", nil},
		"current":             {prose.DefaultSystemPrompt, "", false, prose.DefaultSystemPrompt, "already current", nil},
		"custom confirmed":    {"custom", "y\n", true, prose.DefaultSystemPrompt, "Wrote ", nil},
		"custom declined":     {"custom", "n\n", true, "custom", "left unchanged", nil},
		"custom, no terminal": {"custom", "", false, "custom", "", ErrReplacementNeedsTerminal},
	}
	for label, tc := range cases {
		t.Run(label, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.toml")
			want := config.Config{Platform: "ollama", BaseURL: "http://x", APIKey: "k", Model: "m", MaxSteps: 7, RequestTimeoutSeconds: 45, SystemPrompt: tc.prompt}
			if err := config.Write(path, &want); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			err := ConfigurePrompt(Options{In: strings.NewReader(tc.input), Out: &out, IsTerminal: tc.isTerminal, Path: path})
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v", err)
			}
			if !strings.Contains(out.String(), tc.wantOutput) {
				t.Errorf("output = %q", out.String())
			}
			got, err := config.Load(path)
			if err != nil {
				t.Fatal(err)
			}
			want.SystemPrompt = tc.wantPrompt
			if *got != want {
				t.Fatalf("cfg = %+v, want %+v", got, want)
			}
		})
	}
}

func TestConfigurePromptWithoutConfigSuggestsInit(t *testing.T) {
	err := ConfigurePrompt(Options{In: strings.NewReader(""), Out: &bytes.Buffer{}, Path: filepath.Join(t.TempDir(), "config.toml")})
	if !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), "squiggly init") {
		t.Fatalf("err = %v", err)
	}
}
