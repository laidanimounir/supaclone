package assets

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type FunctionClient struct {
	BaseURL     string
	AccessToken string
	HTTPClient  *http.Client
}

type EdgeFunction struct {
	Slug       string `json:"slug"`
	Name       string `json:"name"`
	Version    int    `json:"version"`
	Status     string `json:"status"`
	CreatedAt  string `json:"created_at"`
}

type FunctionContent struct {
	Slug    string
	Content string
}

type FunctionMigrateResult struct {
	FunctionsDeployed int
	Errors            []string
}

func NewFunctionClient(projectRef, accessToken string) *FunctionClient {
	return &FunctionClient{
		BaseURL:     fmt.Sprintf("https://api.supabase.com/v1/projects/%s", projectRef),
		AccessToken: accessToken,
		HTTPClient:  &http.Client{},
	}
}

func (c *FunctionClient) doRequest(method, path string, body io.Reader) (*http.Response, error) {
	url := c.BaseURL + path
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.AccessToken)
	req.Header.Set("Content-Type", "application/json")

	return c.HTTPClient.Do(req)
}

func (c *FunctionClient) ListFunctions() ([]EdgeFunction, error) {
	resp, err := c.doRequest("GET", "/functions", nil)
	if err != nil {
		return nil, fmt.Errorf("cannot list functions: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error %d listing functions: %s", resp.StatusCode, string(body))
	}

	var functions []EdgeFunction
	if err := json.NewDecoder(resp.Body).Decode(&functions); err != nil {
		return nil, fmt.Errorf("cannot parse functions: %w", err)
	}

	return functions, nil
}

func (c *FunctionClient) GetFunction(slug string) (*FunctionContent, error) {
	path := fmt.Sprintf("/functions/%s", slug)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, fmt.Errorf("cannot get function %s: %w", slug, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	var fc FunctionContent
	if err := json.NewDecoder(resp.Body).Decode(&fc); err != nil {
		return nil, fmt.Errorf("cannot parse function content: %w", err)
	}

	return &fc, nil
}

func (c *FunctionClient) DeployFunction(slug string, content string, verifyJWT bool) error {
	payload := map[string]interface{}{
		"slug":       slug,
		"name":       slug,
		"body":       content,
		"verify_jwt": verifyJWT,
	}

	data, _ := json.Marshal(payload)
	resp, err := c.doRequest("POST", "/functions", bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("cannot deploy function %s: %w", slug, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error %d deploying %s: %s", resp.StatusCode, slug, string(body))
	}

	return nil
}

func MigrateFunctions(sourceClient, destClient *FunctionClient) (*FunctionMigrateResult, error) {
	result := &FunctionMigrateResult{}

	functions, err := sourceClient.ListFunctions()
	if err != nil {
		return result, fmt.Errorf("source function list failed: %w", err)
	}

	for _, fn := range functions {
		fc, err := sourceClient.GetFunction(fn.Slug)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("function %s: %v", fn.Slug, err))
			continue
		}

		if err := destClient.DeployFunction(fn.Slug, fc.Content, true); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("deploy %s: %v", fn.Slug, err))
			continue
		}

		result.FunctionsDeployed++
	}

	return result, nil
}

func (r FunctionMigrateResult) Summary() string {
	return fmt.Sprintf("%d functions deployed", r.FunctionsDeployed)
}
