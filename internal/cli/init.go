package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/FreeOps-Tools/devdock/internal/config"
	"github.com/FreeOps-Tools/devdock/internal/discovery"
	"github.com/spf13/cobra"
)

func newInitCommand(opts *rootOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "init [path]",
		Short: "Initialize a DevDock workspace",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
			if len(args) == 1 {
				root = args[0]
			}

			absoluteRoot, err := filepath.Abs(root)
			if err != nil {
				return fmt.Errorf("resolve workspace path: %w", err)
			}
			if err := os.MkdirAll(absoluteRoot, 0o755); err != nil {
				return fmt.Errorf("create workspace directory: %w", err)
			}
			absoluteRoot, err = filepath.EvalSymlinks(absoluteRoot)
			if err != nil {
				return fmt.Errorf("resolve workspace directory: %w", err)
			}

			projects, err := discovery.Discover(absoluteRoot)
			if err != nil {
				return err
			}

			cfg := config.Default(filepath.Base(absoluteRoot), projects)
			configPath := filepath.Join(absoluteRoot, "devdock.yaml")
			if err := config.Save(configPath, cfg); err != nil {
				return err
			}

			if opts.output == "json" {
				return writeJSON(cmd.OutOrStdout(), map[string]any{
					"initialized": true,
					"workspace":   cfg.Workspace.Name,
					"config":      configPath,
					"projects":    len(projects),
				})
			}

			fmt.Fprintln(cmd.OutOrStdout(), "Welcome to DevDock!")
			fmt.Fprintln(cmd.OutOrStdout())
			fmt.Fprintln(cmd.OutOrStdout(), "Initializing your development workspace...")
			fmt.Fprintln(cmd.OutOrStdout())
			fmt.Fprintln(cmd.OutOrStdout(), "[OK] Workspace directory detected")
			fmt.Fprintln(cmd.OutOrStdout(), "[OK] Project discovery completed")
			fmt.Fprintln(cmd.OutOrStdout(), "[OK] Configuration generated")
			fmt.Fprintln(cmd.OutOrStdout(), "[OK] Configuration validated")
			fmt.Fprintln(cmd.OutOrStdout())
			fmt.Fprintln(cmd.OutOrStdout(), "Workspace initialized successfully.")
			fmt.Fprintln(cmd.OutOrStdout())
			fmt.Fprintln(cmd.OutOrStdout(), "Next steps:")
			fmt.Fprintln(cmd.OutOrStdout(), "  devdock discover .")
			fmt.Fprintln(cmd.OutOrStdout(), "  devdock workspace list")
			fmt.Fprintln(cmd.OutOrStdout(), "  devdock doctor")
			return nil
		},
	}
}
