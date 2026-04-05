package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/mikekenway/strata/apps/cli/internal/cmd"
	"github.com/mikekenway/strata/apps/cli/internal/tui"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	app, err := cmd.NewApp()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", tui.Error("error: "+err.Error()))
		os.Exit(1)
	}

	args := os.Args[1:]
	command := args[0]

	switch command {
	case "login":
		if err := cmd.Login(app); err != nil {
			fatalf(err.Error())
		}

	case "logout":
		cmd.Logout(app)

	case "projects":
		runProjects(app, args[1:])

	case "environments":
		runEnvironments(app, args[1:])

	case "secrets":
		runSecrets(app, args[1:])

	case "tokens":
		runTokens(app, args[1:])

	case "run":
		runRun(app, args[1:])

	case "config":
		runConfig(app, args[1:])

	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", command)
		printUsage()
		os.Exit(1)
	}
}

func runProjects(app *cmd.App, args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: strata projects <list|create|delete> --org <id>")
		os.Exit(1)
	}

	orgID := flagValue(args, "--org")

	switch args[0] {
	case "list":
		if orgID == "" {
			fatalf("--org is required")
		}
		if err := cmd.ProjectsList(app, orgID); err != nil {
			fatalf(err.Error())
		}

	case "create":
		if orgID == "" {
			fatalf("--org is required")
		}
		name := flagValue(args, "--name")
		if name == "" && len(args) > 1 && !strings.HasPrefix(args[1], "--") {
			name = args[1]
		}
		if name == "" {
			fatalf("project name is required")
		}
		if err := cmd.ProjectsCreate(app, orgID, name); err != nil {
			fatalf(err.Error())
		}

	case "delete":
		projectID := flagValue(args, "--project")
		if projectID == "" && len(args) > 1 && !strings.HasPrefix(args[1], "--") {
			projectID = args[1]
		}
		if projectID == "" {
			fatalf("project id is required")
		}
		if err := cmd.ProjectsDelete(app, projectID); err != nil {
			fatalf(err.Error())
		}

	default:
		fatalf("unknown projects subcommand: %s", args[0])
	}
}

func runEnvironments(app *cmd.App, args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: strata environments <list|create> --project <id>")
		os.Exit(1)
	}

	projectID := flagValue(args, "--project")

	switch args[0] {
	case "list":
		if projectID == "" {
			fatalf("--project is required")
		}
		if err := cmd.EnvironmentsList(app, projectID); err != nil {
			fatalf(err.Error())
		}

	case "create":
		if projectID == "" {
			fatalf("--project is required")
		}
		name := flagValue(args, "--name")
		if name == "" && len(args) > 1 && !strings.HasPrefix(args[1], "--") {
			name = args[1]
		}
		if name == "" {
			fatalf("environment name is required")
		}
		if err := cmd.EnvironmentsCreate(app, projectID, name); err != nil {
			fatalf(err.Error())
		}

	default:
		fatalf("unknown environments subcommand: %s", args[0])
	}
}

func runSecrets(app *cmd.App, args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: strata secrets <list|get|set|delete> --env <id>")
		os.Exit(1)
	}

	envID := flagValue(args, "--env")

	switch args[0] {
	case "list":
		if envID == "" {
			fatalf("--env is required")
		}
		show := hasFlag(args, "--show")
		if err := cmd.SecretsList(app, envID, show); err != nil {
			fatalf(err.Error())
		}

	case "get":
		if envID == "" {
			fatalf("--env is required")
		}
		key := flagValue(args, "--key")
		if key == "" && len(args) > 1 && !strings.HasPrefix(args[1], "--") {
			key = args[1]
		}
		if key == "" {
			fatalf("secret key is required")
		}
		if err := cmd.SecretsGet(app, envID, key); err != nil {
			fatalf(err.Error())
		}

	case "set":
		if envID == "" {
			fatalf("--env is required")
		}
		key := flagValue(args, "--key")
		value := flagValue(args, "--value")
		if key == "" || value == "" {
			fatalf("--key and --value are required")
		}
		if err := cmd.SecretsSet(app, envID, key, value); err != nil {
			fatalf(err.Error())
		}

	case "delete":
		if envID == "" {
			fatalf("--env is required")
		}
		key := flagValue(args, "--key")
		if key == "" && len(args) > 1 && !strings.HasPrefix(args[1], "--") {
			key = args[1]
		}
		if key == "" {
			fatalf("secret key is required")
		}
		if err := cmd.SecretsDelete(app, envID, key); err != nil {
			fatalf(err.Error())
		}

	default:
		fatalf("unknown secrets subcommand: %s", args[0])
	}
}

func runTokens(app *cmd.App, args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: strata tokens <create|list|revoke> --env <id>")
		os.Exit(1)
	}

	envID := flagValue(args, "--env")

	switch args[0] {
	case "create":
		if envID == "" {
			fatalf("--env is required")
		}
		label := flagValue(args, "--label")
		if label == "" {
			label = "cli"
		}
		if err := cmd.TokensCreate(app, envID, label); err != nil {
			fatalf(err.Error())
		}

	case "list":
		if envID == "" {
			fatalf("--env is required")
		}
		if err := cmd.TokensList(app, envID); err != nil {
			fatalf(err.Error())
		}

	case "revoke":
		tokenID := flagValue(args, "--token")
		if tokenID == "" && len(args) > 1 && !strings.HasPrefix(args[1], "--") {
			tokenID = args[1]
		}
		if tokenID == "" {
			fatalf("token id is required")
		}
		if err := cmd.TokensRevoke(app, tokenID); err != nil {
			fatalf(err.Error())
		}

	default:
		fatalf("unknown tokens subcommand: %s", args[0])
	}
}

func runRun(app *cmd.App, args []string) {
	token := flagValue(args, "--token")
	envID := flagValue(args, "--env")

	if token == "" {
		fatalf("--token is required")
	}
	if envID == "" {
		fatalf("--env is required")
	}

	command := argsAfterSeparator(args)
	if len(command) == 0 {
		fatalf("no command specified after --")
	}

	if app.Config.Server == "" {
		fatalf("no server configured — run: strata config set-server <url>")
	}

	if err := os.Setenv("STRATA_SERVER", app.Config.Server); err != nil {
		fatalf("setting STRATA_SERVER: %s", err.Error())
	}

	if err := cmd.Run(context.Background(), token, envID, command); err != nil {
		fatalf(err.Error())
	}
}

func runConfig(app *cmd.App, args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: strata config <set-server> <value>")
		os.Exit(1)
	}

	switch args[0] {
	case "set-server":
		if len(args) < 2 {
			fatalf("server URL is required")
		}
		app.Config.Server = args[1]
		if err := app.SaveConfig(); err != nil {
			fatalf("saving config: %s", err.Error())
		}
		fmt.Printf("%s Server set to %s\n", tui.Success("✓"), args[1])

	default:
		fatalf("unknown config subcommand: %s", args[0])
	}
}

func flagValue(args []string, name string) string {
	for idx, arg := range args {
		if arg == name && idx+1 < len(args) {
			return args[idx+1]
		}
		if strings.HasPrefix(arg, name+"=") {
			return strings.TrimPrefix(arg, name+"=")
		}
	}
	return ""
}

func hasFlag(args []string, name string) bool {
	for _, arg := range args {
		if arg == name {
			return true
		}
	}
	return false
}

func argsAfterSeparator(args []string) []string {
	for idx, arg := range args {
		if arg == "--" {
			return args[idx+1:]
		}
	}
	return nil
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, tui.Error("error: ")+format+"\n", args...)
	os.Exit(1)
}

func printUsage() {
	fmt.Print(`strata - secrets management CLI

Usage:
  strata <command> [options]

Commands:
  login                          Authenticate with the server
  logout                         Remove stored session
  config set-server <url>        Set the server URL

  projects list --org <id>
  projects create --org <id> <name>
  projects delete <id>

  environments list --project <id>
  environments create --project <id> <name>

  secrets list --env <id> [--show]
  secrets get --env <id> <key>
  secrets set --env <id> --key <key> --value <value>
  secrets delete --env <id> <key>

  tokens create --env <id> [--label <label>]
  tokens list --env <id>
  tokens revoke <id>

  run --token <service-token> --env <id> -- <command> [args...]
`)
}
