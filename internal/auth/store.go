package auth

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Credential struct {
	Email       string `json:"email"`
	AccessToken string `json:"access_token"`
	AccountName string `json:"account_name"`
}

type Store struct {
	path string
}

func NewStore() (*Store, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("cannot find user config dir: %w", err)
	}

	dir := filepath.Join(configDir, "supaclone")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("cannot create config dir: %w", err)
	}

	return &Store{path: filepath.Join(dir, "credentials.json")}, nil
}

func (s *Store) Save(cred Credential) error {
	creds, err := s.loadAll()
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	existing := -1
	for i, c := range creds {
		if c.AccountName == cred.AccountName {
			existing = i
			break
		}
	}
	if existing >= 0 {
		creds[existing] = cred
	} else {
		creds = append(creds, cred)
	}

	data, err := json.MarshalIndent(creds, "", "  ")
	if err != nil {
		return fmt.Errorf("cannot marshal credentials: %w", err)
	}

	if err := os.WriteFile(s.path, data, 0600); err != nil {
		return fmt.Errorf("cannot write credentials: %w", err)
	}

	return nil
}

func (s *Store) Load(accountName string) (*Credential, error) {
	creds, err := s.loadAll()
	if err != nil {
		return nil, err
	}

	for _, c := range creds {
		if c.AccountName == accountName {
			return &c, nil
		}
	}

	return nil, fmt.Errorf("no credentials found for account %q", accountName)
}

func (s *Store) List() ([]Credential, error) {
	return s.loadAll()
}

func (s *Store) Delete(accountName string) error {
	creds, err := s.loadAll()
	if err != nil {
		return err
	}

	filtered := make([]Credential, 0, len(creds))
	for _, c := range creds {
		if c.AccountName != accountName {
			filtered = append(filtered, c)
		}
	}

	data, err := json.MarshalIndent(filtered, "", "  ")
	if err != nil {
		return fmt.Errorf("cannot marshal credentials: %w", err)
	}

	if err := os.WriteFile(s.path, data, 0600); err != nil {
		return fmt.Errorf("cannot write credentials: %w", err)
	}

	return nil
}

func (s *Store) loadAll() ([]Credential, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return nil, err
	}

	var creds []Credential
	if err := json.Unmarshal(data, &creds); err != nil {
		return nil, fmt.Errorf("cannot parse credentials: %w", err)
	}

	return creds, nil
}

func (s *Store) Path() string {
	return s.path
}
