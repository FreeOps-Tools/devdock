package cli

import (
	"fmt"

	"github.com/FreeOps-Tools/devdock/internal/config"
	"github.com/spf13/cobra"
)

func newWorkspaceCommand(opts *rootOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "workspace",
		Short: "Manage registered workspaces",
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "list [path]",
		Short: "List projects in the workspace configuration",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := config.ResolvePath(opts.config, args)
			if err != nil {
				return err
			}
			cfg, err := config.Load(path)
			if err != nil {
				return err
			}

			if opts.output == "json" {
				return writeJSON(cmd.OutOrStdout(), cfg.Projects)
			}
			if len(cfg.Projects) == 0 {
				_, err = fmt.Fprintln(cmd.OutOrStdout(), "No projects registered.")
				return err
			}
			for _, project := range cfg.Projects {
				_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%s\n", project.Name, project.Type, project.Path)
				if err != nil {
					return err
				}
			}
			return nil
		},
	})

	return cmd
}
