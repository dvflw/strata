package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/mikekenway/strata/apps/cli/internal/config"
	"github.com/mikekenway/strata/apps/cli/internal/tui"
)

type deviceCodeResponse struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURI string `json:"verification_uri"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
}

type deviceTokenResponse struct {
	AccessToken string `json:"access_token"`
	Error       string `json:"error"`
}

func Login(app *App) error {
	if err := app.RequireServer(); err != nil {
		return err
	}

	codeResp, err := requestDeviceCode(app.Config.Server)
	if err != nil {
		return fmt.Errorf("requesting device code: %w", err)
	}

	fmt.Printf("\nOpen the following URL to authenticate:\n\n  %s\n\nEnter code: %s\n\n",
		tui.Bold(codeResp.VerificationURI),
		tui.BoldStyle.Render(codeResp.UserCode),
	)

	interval := codeResp.Interval
	if interval <= 0 {
		interval = 5
	}

	deadline := time.Now().Add(time.Duration(codeResp.ExpiresIn) * time.Second)

	for time.Now().Before(deadline) {
		time.Sleep(time.Duration(interval) * time.Second)

		token, err := pollDeviceToken(app.Config.Server, codeResp.DeviceCode)
		if err != nil {
			continue
		}
		if token == "" {
			continue
		}

		if err := config.SaveSession(app.ConfigDir, token); err != nil {
			return fmt.Errorf("saving session: %w", err)
		}

		fmt.Println(tui.Success("Logged in successfully"))
		return nil
	}

	return fmt.Errorf("authentication timed out — please try again")
}

func requestDeviceCode(baseURL string) (*deviceCodeResponse, error) {
	resp, err := http.Post(baseURL+"/auth/device/code", "application/json", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("server returned %d", resp.StatusCode)
	}

	var result deviceCodeResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func pollDeviceToken(baseURL, deviceCode string) (string, error) {
	payload, _ := json.Marshal(map[string]string{"device_code": deviceCode})
	resp, err := http.Post(baseURL+"/auth/device/token", "application/json", bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result deviceTokenResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	if result.Error != "" {
		return "", nil
	}

	return result.AccessToken, nil
}

func Logout(app *App) {
	config.DeleteSession(app.ConfigDir)
	fmt.Println(tui.Success("Logged out"))
}
