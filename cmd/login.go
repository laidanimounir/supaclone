package cmd

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/mounir/supaclone/internal/auth"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var (
	loginAccountName string

	successStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("46")).Bold(true)
	infoStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("12"))
	dimStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Authenticate with a Supabase account via browser OAuth",
	Long: `Authenticate with a Supabase account via browser-based OAuth.

The tool opens your browser to the Supabase dashboard. After signing in,
your credentials are saved securely to ~/.config/supaclone/credentials.json
with strict file permissions (0600).

You can authenticate multiple accounts by using the --account flag.`,
	Example: `  supaclone login
  supaclone login --account source
  supaclone login --account dest`,
	RunE: runLogin,
}

func init() {
	rootCmd.AddCommand(loginCmd)
	loginCmd.Flags().StringVarP(&loginAccountName, "account", "a", "default", "Label for this account (e.g., source, dest)")
}

func runLogin(cmd *cobra.Command, args []string) error {
	fmt.Println("")
	fmt.Println(successStyle.Render("supaclone login"))

	store, err := auth.NewStore()
	if err != nil {
		return fmt.Errorf("cannot initialize credential store: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	result, err := auth.StartOAuthFlow(ctx)
	if err != nil {
		return fmt.Errorf("OAuth flow failed: %w", err)
	}

	cred := auth.Credential{
		Email:       result.Email,
		AccessToken: result.AccessToken,
		AccountName: loginAccountName,
	}

	if err := store.Save(cred); err != nil {
		return fmt.Errorf("cannot save credentials: %w", err)
	}

	fmt.Println("")
	fmt.Printf("  %s Authenticated as %s\n", successStyle.Render("✓"), infoStyle.Render(result.Email))
	fmt.Printf("  %s Token saved to %s\n", dimStyle.Render("  "), dimStyle.Render(store.Path()))
	fmt.Println("")

	return nil
}

var accountsCmd = &cobra.Command{
	Use:   "accounts",
	Short: "List authenticated Supabase accounts",
	RunE:  runAccounts,
}

func init() {
	rootCmd.AddCommand(accountsCmd)
}

func runAccounts(cmd *cobra.Command, args []string) error {
	store, err := auth.NewStore()
	if err != nil {
		return err
	}

	creds, err := store.List()
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println(infoStyle.Render("No accounts authenticated. Run `supaclone login` first."))
			return nil
		}
		return err
	}

	if len(creds) == 0 {
		fmt.Println(infoStyle.Render("No accounts authenticated. Run `supaclone login` first."))
		return nil
	}

	fmt.Println("")
	fmt.Println(successStyle.Render("Authenticated accounts:"))
	fmt.Println("")
	for _, c := range creds {
		fmt.Printf("  %s  %s", successStyle.Render("◆"), infoStyle.Render(c.AccountName))
		if c.Email != "" {
			fmt.Printf("  %s", dimStyle.Render("("+c.Email+")"))
		}
		fmt.Println("")
	}
	fmt.Println("")

	return nil
}

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Remove saved credentials for an account",
	RunE:  runLogout,
}

func init() {
	rootCmd.AddCommand(logoutCmd)
	logoutCmd.Flags().StringVarP(&loginAccountName, "account", "a", "default", "Account label to remove")
}

func runLogout(cmd *cobra.Command, args []string) error {
	store, err := auth.NewStore()
	if err != nil {
		return err
	}

	if err := store.Delete(loginAccountName); err != nil {
		return err
	}

	fmt.Println("")
	fmt.Printf("  %s Removed credentials for account %q\n", successStyle.Render("✓"), loginAccountName)
	fmt.Println("")

	return nil
}
