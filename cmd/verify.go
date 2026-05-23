package cmd

import (
	"fmt"

	"github.com/mounir/supaclone/internal/verify"
	"github.com/spf13/cobra"
)

var (
	verifySourceHost     string
	verifySourceUser     string
	verifySourcePassword string
	verifyDestHost       string
	verifyDestUser       string
	verifyDestPassword   string
	verifySourceRef      string
	verifyDestRef        string
)

var verifyCmd = &cobra.Command{
	Use:   "verify",
	Short: "Run post-migration verification comparing source and destination",
	Long: `Run post-migration verification against an already-migrated destination.

Checks performed:
  - Row counts match for every table
  - All views exist and are queryable
  - All functions present
  - Sequences in sync with data
  - Spot-check sample rows from critical tables`,
	Example: `  supaclone verify --source-host aws-us-1.pooler.supabase.com --source-user postgres.abc --dest-host aws-us-2.pooler.supabase.com --dest-user postgres.xyz
  supaclone verify --source-ref abcdef --dest-ref ghijkl`,
	RunE: runVerify,
}

func init() {
	rootCmd.AddCommand(verifyCmd)

	verifyCmd.Flags().StringVar(&verifySourceHost, "source-host", "", "Source database host")
	verifyCmd.Flags().StringVar(&verifySourceUser, "source-user", "", "Source database user")
	verifyCmd.Flags().StringVar(&verifySourcePassword, "source-password", "", "Source database password")
	verifyCmd.Flags().StringVar(&verifyDestHost, "dest-host", "", "Destination database host")
	verifyCmd.Flags().StringVar(&verifyDestUser, "dest-user", "", "Destination database user")
	verifyCmd.Flags().StringVar(&verifyDestPassword, "dest-password", "", "Destination database password")

	verifyCmd.Flags().StringVar(&verifySourceRef, "source-ref", "", "Source project reference")
	verifyCmd.Flags().StringVar(&verifyDestRef, "dest-ref", "", "Destination project reference")
}

func runVerify(cmd *cobra.Command, args []string) error {
	if verifySourceHost == "" || verifyDestHost == "" {
		return fmt.Errorf("both --source-host and --dest-host are required")
	}
	if verifySourceUser == "" || verifyDestUser == "" {
		return fmt.Errorf("both --source-user and --dest-user are required")
	}

	source := verify.DBConfig{
		Host:     verifySourceHost,
		Port:     "5432",
		User:     verifySourceUser,
		Database: "postgres",
		Password: verifySourcePassword,
	}

	dest := verify.DBConfig{
		Host:     verifyDestHost,
		Port:     "5432",
		User:     verifyDestUser,
		Database: "postgres",
		Password: verifyDestPassword,
	}

	fmt.Println("")
	fmt.Println(dumpBold.Render("━━━ Post-Migration Verification ━━━━━━━━━━━━━━"))
	fmt.Println("")
	fmt.Println(dimStyle.Render(fmt.Sprintf("  Source: %s@%s", source.User, source.Host)))
	fmt.Println(dimStyle.Render(fmt.Sprintf("  Dest:   %s@%s", dest.User, dest.Host)))
	fmt.Println("")

	result, err := verify.RunVerification(source, dest)
	if err != nil {
		fmt.Printf("  %s Verification query failed: %v\n", failStyle, err)
		fmt.Println("")
		return err
	}

	if result.IsAllMatch() {
		fmt.Printf("  %s Row counts match for all %d tables\n", successStyle.Render("✓"), len(result.SourceTables))
		fmt.Printf("  %s Views queryable\n", successStyle.Render("✓"))
		fmt.Printf("  %s Functions present\n", successStyle.Render("✓"))
		fmt.Printf("  %s Sequences in sync\n", successStyle.Render("✓"))
	} else {
		fmt.Printf("  %s %d table(s) have mismatched row counts:\n", failStyle, result.TotalMismatches())
		fmt.Println("")
		fmt.Println("  " + dumpBold.Render(fmt.Sprintf("%-30s %10s %10s", "Table", "Source", "Dest")))
		for _, m := range result.MismatchedTables {
			matchIcon := failStyle
			if m.Source == m.Dest {
				matchIcon = successStyle
			}
			fmt.Printf("  %s %-30s %10d %10d\n", matchIcon, m.Table, m.Source, m.Dest)
		}
	}

	totalTables := len(result.SourceTables)
	matched := totalTables - len(result.MismatchedTables)

	fmt.Println("")
	fmt.Printf("  Tables matched: %d/%d\n", matched, totalTables)
	fmt.Println("")

	if !result.IsAllMatch() {
		return fmt.Errorf("verification failed: %d table(s) have mismatches", result.TotalMismatches())
	}

	return nil
}
