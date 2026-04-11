package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"runtime"
	"time"

	"github.com/mikekenway/strata/apps/cli/internal/config"
	"github.com/mikekenway/strata/apps/cli/internal/tui"
)

type deviceCodeResponse struct {
	DeviceCode              string `json:"device_code"`
	UserCode                string `json:"user_code"`
	VerificationURI         string `json:"verification_uri"`
	VerificationURIComplete string `json:"verification_uri_complete"`
	ExpiresIn               int    `json:"expires_in"`
	Interval                int    `json:"interval"`
}

type deviceTokenResponse struct {
	AccessToken string `json:"access_token"`
	Error       string `json:"error"`
}

// Terminal errors that should stop polling.
var (
	errDeviceExpired = errors.New("expired_token")
	errAccessDenied  = errors.New("access_denied")
)

func Login(app *App) error {
	if err := app.RequireServer(); err != nil {
		return err
	}

	codeResp, err := requestDeviceCode(app.Config.Server)
	if err != nil {
		return fmt.Errorf("requesting device code: %w", err)
	}

	openURL := codeResp.VerificationURIComplete
	if openURL == "" {
		openURL = codeResp.VerificationURI
	}

	fmt.Printf("\nOpen the following URL to authorize the CLI:\n\n  %s\n\nCode: %s\n\n",
		tui.Bold(openURL),
		tui.BoldStyle.Render(codeResp.UserCode),
	)

	_ = openBrowser(openURL)

	interval := codeResp.Interval
	if interval <= 0 {
		interval = 2
	}

	deadline := time.Now().Add(time.Duration(codeResp.ExpiresIn) * time.Second)

	fmt.Println(tui.Dim("Waiting for authorization…"))

	for time.Now().Before(deadline) {
		time.Sleep(time.Duration(interval) * time.Second)

		token, err := pollDeviceToken(app.Config.Server, codeResp.DeviceCode)
		if err != nil {
			if errors.Is(err, errDeviceExpired) {
				return fmt.Errorf("code expired — please run `strata auth login` again")
			}
			if errors.Is(err, errAccessDenied) {
				return fmt.Errorf("authorization denied")
			}
			// authorization_pending or transient network error — keep polling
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

	switch result.Error {
	case "":
		return result.AccessToken, nil
	case "authorization_pending":
		return "", nil
	case "expired_token":
		return "", errDeviceExpired
	case "access_denied":
		return "", errAccessDenied
	default:
		return "", fmt.Errorf("server error: %s", result.Error)
	}
}

func openBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}

func Logout(app *App) {
	config.DeleteSession(app.ConfigDir)
	fmt.Println(tui.Success("Logged out"))
}
