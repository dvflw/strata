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
	case "auth":
		runAuth(app, args[1:])

	case "project":
		runProject(app, args[1:])

	case "env":
		runEnv(app, args[1:])

	case "secret":
		runSecret(app, args[1:])

	case "run":
		runRun(app, args[1:])

	case "config":
		runConfig(app, args[1:])

	case "help", "--help", "-h":
		printUsage()

	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", command)
		printUsage()
		os.Exit(1)
	}
}

func runAuth(app *cmd.App, args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: strata auth <login|logout|token>")
		os.Exit(1)
	}

	switch args[0] {
	case "login":
		if err := cmd.Login(app); err != nil {
			fatalf(err.Error())
		}

	case "logout":
		cmd.Logout(app)

	case "token":
		runAuthToken(app, args[1:])

	default:
		fatalf("unknown auth subcommand: %s", args[0])
	}
}

func runAuthToken(app *cmd.App, args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: strata auth token <create|ls|revoke>")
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

	case "ls":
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
		fatalf("unknown auth token subcommand: %s", args[0])
	}
}

func runProject(app *cmd.App, args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: strata project <ls|create|rm>")
		os.Exit(1)
	}

	switch args[0] {
	case "ls":
		if err := cmd.ProjectsList(app); err != nil {
			fatalf(err.Error())
		}

	case "create":
		name := flagValue(args, "--name")
		if name == "" && len(args) > 1 && !strings.HasPrefix(args[1], "--") {
			name = args[1]
		}
		if name == "" {
			fatalf("project name is required")
		}
		if err := cmd.ProjectsCreate(app, name); err != nil {
			fatalf(err.Error())
		}

	case "rm":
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
		fatalf("unknown project subcommand: %s", args[0])
	}
}

func runEnv(app *cmd.App, args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: strata env <list|create> --project <id>")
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
		fatalf("unknown env subcommand: %s", args[0])
	}
}

func runSecret(app *cmd.App, args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: strata secret <ls|get|set|rm> --env <id>")
		os.Exit(1)
	}

	envID := flagValue(args, "--env")

	switch args[0] {
	case "ls":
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

	case "rm":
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
		fatalf("unknown secret subcommand: %s", args[0])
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
		fatalf("no server configured — run: strata config server <url>")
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
		fmt.Fprintln(os.Stderr, "usage: strata config server <url>")
		os.Exit(1)
	}

	switch args[0] {
	case "server":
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
	sections := []tui.HelpSection{
		{
			Heading: "Auth",
			Commands: []tui.HelpCommand{
				{Name: "auth login", Desc: "Authorize the CLI with the server"},
				{Name: "auth logout", Desc: "Remove the stored session"},
				{Name: "auth token create --env <id>", Desc: "Mint a service token for an environment"},
				{Name: "auth token ls --env <id>", Desc: "List service tokens for an environment"},
				{Name: "auth token revoke <token-id>", Desc: "Revoke a service token"},
			},
		},
		{
			Heading: "Projects",
			Commands: []tui.HelpCommand{
				{Name: "project ls", Desc: "List projects"},
				{Name: "project create <name>", Desc: "Create a project"},
				{Name: "project rm <id>", Desc: "Delete a project"},
			},
		},
		{
			Heading: "Environments",
			Commands: []tui.HelpCommand{
				{Name: "env list --project <id>", Desc: "List environments in a project"},
				{Name: "env create --project <id> <name>", Desc: "Create an environment"},
			},
		},
		{
			Heading: "Secrets",
			Commands: []tui.HelpCommand{
				{Name: "secret ls --env <id> [--show]", Desc: "List secrets (pass --show to reveal values)"},
				{Name: "secret get --env <id> <key>", Desc: "Print a single secret value"},
				{Name: "secret set --env <id> --key <k> --value <v>", Desc: "Create or update a secret"},
				{Name: "secret rm --env <id> <key>", Desc: "Delete a secret"},
			},
		},
		{
			Heading: "Other",
			Commands: []tui.HelpCommand{
				{Name: "run --token <tok> --env <id> -- <cmd>", Desc: "Run a command with secrets injected as env vars"},
				{Name: "config server <url>", Desc: "Set the server URL"},
			},
		},
	}

	fmt.Print(tui.RenderHelp(
		"strata",
		"encrypted environment secret management",
		"Usage: strata <command> [options]",
		sections,
	))
}
