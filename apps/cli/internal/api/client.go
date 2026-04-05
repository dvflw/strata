package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	baseURL    string
	authScheme string
	authToken  string
	http       *http.Client
}

type Organization struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Project struct {
	ID        string    `json:"id"`
	OrgID     string    `json:"org_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Environment struct {
	ID        string    `json:"id"`
	ProjectID string    `json:"project_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type Secret struct {
	ID            string    `json:"id"`
	EnvironmentID string    `json:"environment_id"`
	Key           string    `json:"key"`
	Value         string    `json:"value"`
	Version       int       `json:"version"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type ServiceToken struct {
	ID            string     `json:"id"`
	EnvironmentID string     `json:"environment_id"`
	Label         string     `json:"label"`
	ExpiresAt     *time.Time `json:"expires_at"`
	CreatedAt     time.Time  `json:"created_at"`
}

type ServiceTokenResponse struct {
	ServiceToken
	Token string `json:"token"`
}

func New(baseURL, token string) *Client {
	return &Client{
		baseURL:    baseURL,
		authScheme: "Bearer",
		authToken:  token,
		http:       &http.Client{Timeout: 30 * time.Second},
	}
}

func NewWithServiceToken(baseURL, serviceToken string) *Client {
	return &Client{
		baseURL:    baseURL,
		authScheme: "ServiceToken",
		authToken:  serviceToken,
		http:       &http.Client{Timeout: 30 * time.Second},
	}
}

type apiError struct {
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (c *Client) do(method, path string, body any, out any) error {
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, c.baseURL+path, bodyReader)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", c.authScheme+" "+c.authToken)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode >= 400 {
		var apiErr apiError
		if jsonErr := json.Unmarshal(respBody, &apiErr); jsonErr == nil && apiErr.Error.Message != "" {
			return fmt.Errorf("%s", apiErr.Error.Message)
		}
		return fmt.Errorf("server returned %d", resp.StatusCode)
	}

	if out == nil || resp.StatusCode == http.StatusNoContent {
		return nil
	}

	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(respBody, &envelope); err != nil {
		return err
	}

	return json.Unmarshal(envelope.Data, out)
}

func (c *Client) ListOrganizations() ([]Organization, error) {
	var orgs []Organization
	return orgs, c.do("GET", "/orgs", nil, &orgs)
}

func (c *Client) CreateOrganization(name string) (Organization, error) {
	var org Organization
	return org, c.do("POST", "/orgs", map[string]string{"name": name}, &org)
}

func (c *Client) ListProjects(orgID string) ([]Project, error) {
	var projects []Project
	return projects, c.do("GET", "/orgs/"+orgID+"/projects", nil, &projects)
}

func (c *Client) CreateProject(orgID, name string) (Project, error) {
	var project Project
	return project, c.do("POST", "/orgs/"+orgID+"/projects", map[string]string{"name": name}, &project)
}

func (c *Client) DeleteProject(projectID string) error {
	return c.do("DELETE", "/projects/"+projectID, nil, nil)
}

func (c *Client) ListEnvironments(projectID string) ([]Environment, error) {
	var envs []Environment
	return envs, c.do("GET", "/projects/"+projectID+"/environments", nil, &envs)
}

func (c *Client) CreateEnvironment(projectID, name string) (Environment, error) {
	var env Environment
	return env, c.do("POST", "/projects/"+projectID+"/environments", map[string]string{"name": name}, &env)
}

func (c *Client) ListSecrets(envID string) ([]Secret, error) {
	var secrets []Secret
	return secrets, c.do("GET", "/environments/"+envID+"/secrets", nil, &secrets)
}

func (c *Client) GetSecret(envID, key string) (Secret, error) {
	var secret Secret
	return secret, c.do("GET", "/environments/"+envID+"/secrets/"+key, nil, &secret)
}

func (c *Client) SetSecret(envID, key, value string) (Secret, error) {
	var secret Secret
	return secret, c.do("POST", "/environments/"+envID+"/secrets", map[string]string{"key": key, "value": value}, &secret)
}

func (c *Client) DeleteSecret(envID, key string) error {
	return c.do("DELETE", "/environments/"+envID+"/secrets/"+key, nil, nil)
}

func (c *Client) CreateServiceToken(envID, label string) (ServiceTokenResponse, error) {
	var token ServiceTokenResponse
	return token, c.do("POST", "/environments/"+envID+"/tokens", map[string]string{"label": label}, &token)
}

func (c *Client) ListServiceTokens(envID string) ([]ServiceToken, error) {
	var tokens []ServiceToken
	return tokens, c.do("GET", "/environments/"+envID+"/tokens", nil, &tokens)
}

func (c *Client) RevokeServiceToken(tokenID string) error {
	return c.do("DELETE", "/tokens/"+tokenID, nil, nil)
}
