package browser

import (
	"fmt"
	"log/slog"
	"os/exec"
)

type Opener interface {
	Open(target string) error
}

type CommandOpener struct {
	command string
	logger  *slog.Logger
}

func NewCommandOpener(command string, logger *slog.Logger) *CommandOpener {
	if logger == nil {
		logger = slog.Default()
	}

	return &CommandOpener{
		command: command,
		logger:  logger,
	}
}

func (o *CommandOpener) Open(target string) error {
	cmd := exec.Command(o.command, target)

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("could not launch browser: %w", err)
	}

	go func() {
		if err := cmd.Wait(); err != nil {
			o.logger.Warn(
				"browser process exited with error",
				"command", o.command,
				"error", err,
			)
		}
	}()

	return nil
}
