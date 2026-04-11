package cmd

import (
	"fmt"
	"os"

	"github.com/charmbracelet/bubbles/table"
	"github.com/mattn/go-isatty"
	"github.com/mikekenway/strata/apps/cli/internal/api"
	"github.com/mikekenway/strata/apps/cli/internal/tui"
)

func ProjectsList(app *App) error {
	client, err := app.NewClient()
	if err != nil {
		return err
	}

	projects, err := client.ListProjects()
	if err != nil {
		return err
	}

	if len(projects) == 0 {
		fmt.Println(tui.Dim("No projects found"))
		return nil
	}

	if !isatty.IsTerminal(os.Stdout.Fd()) {
		rows := make([][]string, len(projects))
		for idx, proj := range projects {
			rows[idx] = []string{proj.Name, proj.ID}
		}
		fmt.Print(tui.RenderTable([]string{"NAME", "ID"}, rows))
		return nil
	}

	nameWidth := len("NAME")
	for _, proj := range projects {
		if len(proj.Name) > nameWidth {
			nameWidth = len(proj.Name)
		}
	}
	if nameWidth < 12 {
		nameWidth = 12
	}

	columns := []table.Column{
		{Title: "NAME", Width: nameWidth + 2},
		{Title: "ID", Width: 38},
	}
	rows := make([]table.Row, len(projects))
	for idx, proj := range projects {
		rows[idx] = table.Row{proj.Name, proj.ID}
	}

	return tui.RunInteractiveTable(columns, rows, 1, "ID")
}

func ProjectsCreate(app *App, name string) error {
	client, err := app.NewClient()
	if err != nil {
		return err
	}

	proj, err := client.CreateProject(name)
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

func PickProject(app *App, client *api.Client, flagValue string) (string, error) {
	if flagValue != "" {
		return flagValue, nil
	}

	projects, err := client.ListProjects()
	if err != nil {
		return "", err
	}
	if len(projects) == 0 {
		return "", fmt.Errorf("no projects found")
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
