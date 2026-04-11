package cmd

import (
	"fmt"
	"os"

	"github.com/charmbracelet/bubbles/table"
	"github.com/mattn/go-isatty"
	"github.com/mikekenway/strata/apps/cli/internal/tui"
)

func TokensCreate(app *App, envID, label string) error {
	client, err := app.NewClient()
	if err != nil {
		return err
	}

	token, err := client.CreateServiceToken(envID, label)
	if err != nil {
		return err
	}

	fmt.Println(tui.ErrorStyle.Render("Warning: this token will not be shown again. Store it securely."))
	fmt.Printf("\nToken ID: %s\nLabel:    %s\nToken:    %s\n\n",
		token.ID,
		token.Label,
		tui.BoldStyle.Render(token.Token),
	)
	return nil
}

func TokensList(app *App, envID string) error {
	client, err := app.NewClient()
	if err != nil {
		return err
	}

	tokens, err := client.ListServiceTokens(envID)
	if err != nil {
		return err
	}

	if len(tokens) == 0 {
		fmt.Println(tui.Dim("No service tokens found"))
		return nil
	}

	if !isatty.IsTerminal(os.Stdout.Fd()) {
		rows := make([][]string, len(tokens))
		for idx, tok := range tokens {
			expires := "never"
			if tok.ExpiresAt != nil {
				expires = tok.ExpiresAt.Format("2006-01-02")
			}
			rows[idx] = []string{tok.Label, expires, tok.ID}
		}
		fmt.Print(tui.RenderTable([]string{"LABEL", "EXPIRES", "ID"}, rows))
		return nil
	}

	labelWidth := len("LABEL")
	for _, tok := range tokens {
		if len(tok.Label) > labelWidth {
			labelWidth = len(tok.Label)
		}
	}
	if labelWidth < 12 {
		labelWidth = 12
	}

	columns := []table.Column{
		{Title: "LABEL", Width: labelWidth + 2},
		{Title: "EXPIRES", Width: 12},
		{Title: "ID", Width: 38},
	}
	rows := make([]table.Row, len(tokens))
	for idx, tok := range tokens {
		expires := "never"
		if tok.ExpiresAt != nil {
			expires = tok.ExpiresAt.Format("2006-01-02")
		}
		rows[idx] = table.Row{tok.Label, expires, tok.ID}
	}

	return tui.RunInteractiveTable(columns, rows, 2, "ID")
}

func TokensRevoke(app *App, tokenID string) error {
	client, err := app.NewClient()
	if err != nil {
		return err
	}

	if err := client.RevokeServiceToken(tokenID); err != nil {
		return err
	}

	fmt.Printf("%s Revoked token %s\n", tui.Success("✓"), tokenID)
	return nil
}
