package cmd

import (
	"context"
	"fmt"
	"os"
	"os/exec"

	"github.com/mikekenway/strata/apps/cli/internal/api"
)

func Run(ctx context.Context, serviceToken, envID string, command []string) error {
	if len(command) == 0 {
		return fmt.Errorf("no command specified")
	}

	serverURL := os.Getenv("STRATA_SERVER")
	if serverURL == "" {
		return fmt.Errorf("STRATA_SERVER environment variable not set")
	}

	client := api.NewWithServiceToken(serverURL, serviceToken)

	secrets, err := client.ListSecrets(envID)
	if err != nil {
		return fmt.Errorf("fetching secrets: %w", err)
	}

	for _, secret := range secrets {
		if err := os.Setenv(secret.Key, secret.Value); err != nil {
			return fmt.Errorf("setting env var %s: %w", secret.Key, err)
		}
	}

	cmd := exec.CommandContext(ctx, command[0], command[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			os.Exit(exitErr.ExitCode())
		}
		return err
	}
	return nil
}

func RunCommand(ctx context.Context, client *api.Client, envID string, command []string) ([]string, error) {
	if len(command) == 0 {
		return nil, fmt.Errorf("no command specified")
	}

	secrets, err := client.ListSecrets(envID)
	if err != nil {
		return nil, fmt.Errorf("fetching secrets: %w", err)
	}

	env := os.Environ()
	for _, secret := range secrets {
		env = append(env, secret.Key+"="+secret.Value)
	}

	cmd := exec.CommandContext(ctx, command[0], command[1:]...)
	cmd.Env = env

	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	lines := splitLines(string(out))
	return lines, nil
}

func splitLines(s string) []string {
	var lines []string
	start := 0
	for idx := 0; idx < len(s); idx++ {
		if s[idx] == '\n' {
			lines = append(lines, s[start:idx])
			start = idx + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}
