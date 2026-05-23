package assets

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type AuthClient struct {
	BaseURL     string
	AccessToken string
	HTTPClient  *http.Client
}

type User struct {
	ID          string                 `json:"id"`
	Email       string                 `json:"email"`
	Phone       string                 `json:"phone"`
	Role        string                 `json:"role"`
	UserMetaData map[string]interface{} `json:"user_metadata"`
	AppMetaData  map[string]interface{} `json:"app_metadata"`
	ConfirmedAt string                 `json:"confirmed_at"`
	CreatedAt   string                 `json:"created_at"`
}

type AuthMigrateResult struct {
	UsersMigrated int
	Skipped       int
	Errors        []string
}

func NewAuthClient(projectRef, accessToken string) *AuthClient {
	return &AuthClient{
		BaseURL:     fmt.Sprintf("https://api.supabase.com/v1/projects/%s", projectRef),
		AccessToken: accessToken,
		HTTPClient:  &http.Client{},
	}
}

func (c *AuthClient) doRequest(method, path string, body io.Reader) (*http.Response, error) {
	url := c.BaseURL + path
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.AccessToken)
	req.Header.Set("Content-Type", "application/json")

	return c.HTTPClient.Do(req)
}

func (c *AuthClient) ListUsers() ([]User, error) {
	var allUsers []User
	page := 1

	for {
		path := fmt.Sprintf("/auth/v1/admin/users?page=%d&per_page=100", page)
		resp, err := c.doRequest("GET", path, nil)
		if err != nil {
			return nil, fmt.Errorf("cannot list users: %w", err)
		}

		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("API error %d listing users: %s", resp.StatusCode, string(body))
		}

		var users []User
		if err := json.Unmarshal(body, &users); err != nil {
			return nil, fmt.Errorf("cannot parse users: %w", err)
		}

		allUsers = append(allUsers, users...)

		if len(users) < 100 {
			break
		}
		page++
	}

	return allUsers, nil
}

func (c *AuthClient) CreateUser(email, password string, metadata map[string]interface{}) error {
	payload := map[string]interface{}{
		"email":         email,
		"password":      password,
		"user_metadata": metadata,
	}

	data, _ := json.Marshal(payload)
	resp, err := c.doRequest("POST", "/auth/v1/admin/users", nil)
	if err != nil {
		return fmt.Errorf("cannot create user %s: %w", email, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error %d creating user %s: %s", resp.StatusCode, email, string(body))
	}

	_ = data
	return nil
}

func MigrateAuthUsers(sourceClient, destClient *AuthClient, tempPassword string) (*AuthMigrateResult, error) {
	result := &AuthMigrateResult{}

	users, err := sourceClient.ListUsers()
	if err != nil {
		return result, fmt.Errorf("source user list failed: %w", err)
	}

	for _, user := range users {
		if user.Email == "" {
			result.Skipped++
			continue
		}

		password := tempPassword
		if password == "" {
			password = fmt.Sprintf("supaclone-temp-%s", user.ID[:8])
		}

		if err := destClient.CreateUser(user.Email, password, user.UserMetaData); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("user %s: %v", user.Email, err))
			continue
		}

		result.UsersMigrated++
	}

	return result, nil
}

func (r AuthMigrateResult) Summary() string {
	summary := fmt.Sprintf("%d accounts copied", r.UsersMigrated)
	if r.Skipped > 0 {
		summary += fmt.Sprintf(", %d skipped", r.Skipped)
	}
	summary += " (passwords cannot be migrated — users must reset)"
	return summary
}
