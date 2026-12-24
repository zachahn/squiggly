package initcmd

import (
	"bufio"
	"errors"
	"fmt"

	"github.com/zachahn/squiggly/internal/config"
	"github.com/zachahn/squiggly/internal/prose"
)

var ErrReplacementNeedsTerminal = errors.New("the config contains a different system_prompt; replacing it requires confirmation, so stdin must be a terminal")

func ConfigurePrompt(opts Options) error {
	cfg, err := config.Load(opts.Path)
	if err != nil {
		return fmt.Errorf("%w\nRun `squiggly init` to create a valid config file.", err)
	}
	if cfg.SystemPrompt == prose.DefaultSystemPrompt {
		fmt.Fprintf(opts.Out, "The system prompt in %s is already current.\n", opts.Path)
		return nil
	}
	if cfg.HasCustomSystemPrompt() {
		if !opts.IsTerminal {
			return ErrReplacementNeedsTerminal
		}
		p := &prompter{in: bufio.NewReader(opts.In), out: opts.Out}
		replace, err := p.confirm(fmt.Sprintf("%s contains a different system_prompt. Replace it with the current default?", opts.Path))
		if err != nil {
			return err
		}
		if !replace {
			fmt.Fprintln(opts.Out, "The config file was left unchanged.")
			return nil
		}
	}
	cfg.SystemPrompt = prose.DefaultSystemPrompt
	if err := config.Write(opts.Path, cfg); err != nil {
		return err
	}
	fmt.Fprintf(opts.Out, "Wrote %s\n", opts.Path)
	return nil
}
