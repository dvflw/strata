package cmd

import (
	"fmt"

	"github.com/mikekenway/strata/apps/cli/internal/tui"
)

func SecretsList(app *App, envID string, show bool) error {
	client, err := app.NewClient()
	if err != nil {
		return err
	}

	secrets, err := client.ListSecrets(envID)
	if err != nil {
		return err
	}

	if len(secrets) == 0 {
		fmt.Println(tui.Dim("No secrets found"))
		return nil
	}

	rows := make([][]string, len(secrets))
	for idx, secret := range secrets {
		val := tui.MaskedValue
		if show {
			val = secret.Value
		}
		rows[idx] = []string{secret.Key, val, fmt.Sprintf("%d", secret.Version)}
	}
	fmt.Print(tui.RenderTable([]string{"KEY", "VALUE", "VERSION"}, rows))
	return nil
}

func SecretsGet(app *App, envID, key string) error {
	client, err := app.NewClient()
	if err != nil {
		return err
	}

	secret, err := client.GetSecret(envID, key)
	if err != nil {
		return err
	}

	fmt.Println(secret.Value)
	return nil
}

func SecretsSet(app *App, envID, key, value string) error {
	client, err := app.NewClient()
	if err != nil {
		return err
	}

	secret, err := client.SetSecret(envID, key, value)
	if err != nil {
		return err
	}

	fmt.Printf("%s Set %s (version %d)\n", tui.Success("✓"), tui.Bold(secret.Key), secret.Version)
	return nil
}

func SecretsDelete(app *App, envID, key string) error {
	client, err := app.NewClient()
	if err != nil {
		return err
	}

	if err := client.DeleteSecret(envID, key); err != nil {
		return err
	}

	fmt.Printf("%s Deleted secret %s\n", tui.Success("✓"), tui.Bold(key))
	return nil
}
