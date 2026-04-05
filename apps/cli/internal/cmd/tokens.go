package cmd

import (
	"fmt"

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

	rows := make([][]string, len(tokens))
	for idx, tok := range tokens {
		expires := "never"
		if tok.ExpiresAt != nil {
			expires = tok.ExpiresAt.Format("2006-01-02")
		}
		rows[idx] = []string{tok.ID, tok.Label, expires, tok.CreatedAt.Format("2006-01-02")}
	}
	fmt.Print(tui.RenderTable([]string{"ID", "LABEL", "EXPIRES", "CREATED"}, rows))
	return nil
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
