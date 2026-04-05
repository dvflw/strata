package cmd

import (
	"fmt"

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

	rows := make([][]string, len(envs))
	for idx, env := range envs {
		rows[idx] = []string{env.ID, env.Name, env.CreatedAt.Format("2006-01-02")}
	}
	fmt.Print(tui.RenderTable([]string{"ID", "NAME", "CREATED"}, rows))
	return nil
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
