package cmd

import (
	"fmt"

	"github.com/mikekenway/strata/apps/cli/internal/api"
	"github.com/mikekenway/strata/apps/cli/internal/tui"
)

func ProjectsList(app *App, orgID string) error {
	client, err := app.NewClient()
	if err != nil {
		return err
	}

	projects, err := client.ListProjects(orgID)
	if err != nil {
		return err
	}

	if len(projects) == 0 {
		fmt.Println(tui.Dim("No projects found"))
		return nil
	}

	rows := make([][]string, len(projects))
	for idx, proj := range projects {
		rows[idx] = []string{proj.ID, proj.Name, proj.CreatedAt.Format("2006-01-02")}
	}
	fmt.Print(tui.RenderTable([]string{"ID", "NAME", "CREATED"}, rows))
	return nil
}

func ProjectsCreate(app *App, orgID, name string) error {
	client, err := app.NewClient()
	if err != nil {
		return err
	}

	proj, err := client.CreateProject(orgID, name)
	if err != nil {
		return err
	}

	fmt.Printf("%s Created project %s (%s)\n", tui.Success("✓"), tui.Bold(proj.Name), proj.ID)
	return nil
}

func ProjectsDelete(app *App, projectID string) error {
	client, err := app.NewClient()
	if err != nil {
		return err
	}

	if err := client.DeleteProject(projectID); err != nil {
		return err
	}

	fmt.Printf("%s Deleted project %s\n", tui.Success("✓"), projectID)
	return nil
}

func PickProject(app *App, client *api.Client, orgID, flagValue string) (string, error) {
	if flagValue != "" {
		return flagValue, nil
	}

	projects, err := client.ListProjects(orgID)
	if err != nil {
		return "", err
	}
	if len(projects) == 0 {
		return "", fmt.Errorf("no projects found in org %s", orgID)
	}

	items := make([]tui.PickerItem, len(projects))
	for idx, proj := range projects {
		items[idx] = tui.PickerItem{Label: proj.Name, Value: proj.ID}
	}

	chosen, err := tui.RunPicker("Select a project", items)
	if err != nil {
		return "", err
	}
	return chosen.Value, nil
}
