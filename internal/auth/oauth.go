package auth

import (
	"context"
	"fmt"
	"net"
	"net/http"
)

type OAuthResult struct {
	Email       string
	AccessToken string
}

func StartOAuthFlow(ctx context.Context) (*OAuthResult, error) {
	port := 7777
	callbackPath := "/callback"

	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return nil, fmt.Errorf("cannot start local callback server on port %d: %w", port, err)
	}
	defer listener.Close()

	resultCh := make(chan *OAuthResult, 1)
	errCh := make(chan error, 1)

	mux := http.NewServeMux()
	mux.HandleFunc(callbackPath, func(w http.ResponseWriter, r *http.Request) {
		token := r.URL.Query().Get("access_token")
		email := r.URL.Query().Get("email")
		if token == "" {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("missing access_token"))
			errCh <- fmt.Errorf("OAuth callback missing access_token")
			return
		}

		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(`<html><body><h1>supaclone</h1><p>Authentication successful! You may close this window.</p></body></html>`))
		resultCh <- &OAuthResult{
			Email:       email,
			AccessToken: token,
		}
	})

	server := &http.Server{Handler: mux}
	go func() {
		if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()
	defer server.Shutdown(ctx)

	fmt.Printf("\n→ Opening browser for Supabase authentication...\n")
	fmt.Printf("→ If your browser doesn't open, visit:\n")
	fmt.Printf("→ https://supabase.com/dashboard/sign-in\n")
	fmt.Printf("→ Waiting for OAuth callback on http://localhost:%d%s ...\n", port, callbackPath)

	select {
	case result := <-resultCh:
		return result, nil
	case err := <-errCh:
		return nil, err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
