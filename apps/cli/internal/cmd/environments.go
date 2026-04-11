package cmd

import (
	"fmt"
	"os"

	"github.com/charmbracelet/bubbles/table"
	"github.com/mattn/go-isatty"
	"github.com/mikekenway/strata/apps/cli/internal/api"
	"github.com/mikekenway/strata/apps/cli/internal/tui"
)

func EnvironmentsList(app *App, projectID string) error {
	client, err := app.NewClient()
	if err != nil {
		return err
	}

	envs, err := client.ListEnvironments(projectID)
	if err != nil {
		return err
	}

	if len(envs) == 0 {
		fmt.Println(tui.Dim("No environments found"))
		return nil
	}

	if !isatty.IsTerminal(os.Stdout.Fd()) {
		rows := make([][]string, len(envs))
		for idx, env := range envs {
			rows[idx] = []string{env.Name, env.ID}
		}
		fmt.Print(tui.RenderTable([]string{"NAME", "ID"}, rows))
		return nil
	}

	nameWidth := len("NAME")
	for _, env := range envs {
		if len(env.Name) > nameWidth {
			nameWidth = len(env.Name)
		}
	}
	if nameWidth < 12 {
		nameWidth = 12
	}

	columns := []table.Column{
		{Title: "NAME", Width: nameWidth + 2},
		{Title: "ID", Width: 38},
	}
	rows := make([]table.Row, len(envs))
	for idx, env := range envs {
		rows[idx] = table.Row{env.Name, env.ID}
	}

	return tui.RunInteractiveTable(columns, rows, 1, "ID")
}

func EnvironmentsCreate(app *App, projectID, name string) error {
	client, err := app.NewClient()
	if err != nil {
		return err
	}

	env, err := client.CreateEnvironment(projectID, name)
	if err != nil {
		return err
	}

	fmt.Printf("%s Created environment %s (%s)\n", tui.Success("✓"), tui.Bold(env.Name), env.ID)
	return nil
}

func PickEnvironment(app *App, client *api.Client, projectID, flagValue string) (string, error) {
	if flagValue != "" {
		return flagValue, nil
	}

	envs, err := client.ListEnvironments(projectID)
	if err != nil {
		return "", err
	}
	if len(envs) == 0 {
		return "", fmt.Errorf("no environments found in project %s", projectID)
	}

	items := make([]tui.PickerItem, len(envs))
	for idx, env := range envs {
		items[idx] = tui.PickerItem{Label: env.Name, Value: env.ID}
	}

	chosen, err := tui.RunPicker("Select an environment", items)
	if err != nil {
		return "", err
	}
	return chosen.Value, nil
}
