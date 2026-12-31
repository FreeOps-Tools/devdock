package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/FreeOps-Tools/devdock/internal/config"
	"github.com/FreeOps-Tools/devdock/internal/discovery"
	"github.com/spf13/cobra"
)

var Version = "0.1.0"

type rootOptions struct {
	output string
	config string
}

func Execute() error {
	cmd, err := newRootCommand()
	if err != nil {
		return err
	}
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return err
	}
	return nil
}

func newRootCommand() (*cobra.Command, error) {
	opts := &rootOptions{}

	root := &cobra.Command{
		Use:           "devdock",
		Short:         "A local-first developer workspace orchestrator",
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if opts.output != "human" && opts.output != "json" {
				return fmt.Errorf("invalid --output value %q: expected human or json", opts.output)
			}
			return nil
		},
	}

	root.PersistentFlags().StringVar(&opts.output, "output", "human", "Output format: human or json")
	root.PersistentFlags().StringVar(&opts.config, "config", "", "Path to devdock.yaml")

	root.AddCommand(
		newVersionCommand(opts),
		newInitCommand(opts),
		newDiscoverCommand(opts),
		newConfigCommand(opts),
		newWorkspaceCommand(opts),
	)

	root.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		return fmt.Errorf("invalid arguments: %w", err)
	})

	return root, nil
}

func newDiscoverCommand(opts *rootOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "discover [path]",
		Short: "Discover projects and project types",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := "."
			if len(args) == 1 {
				path = args[0]
			}

			projects, err := discovery.Discover(path)
			if err != nil {
				return err
			}

			if opts.output == "json" {
				return writeJSON(cmd.OutOrStdout(), projects)
			}
			if len(projects) == 0 {
				_, err = fmt.Fprintln(cmd.OutOrStdout(), "No projects discovered.")
				return err
			}
			for _, project := range projects {
				_, err = fmt.Fprintf(cmd.OutOrStdout(), "[OK] %s (%s)\n", project.Path, project.Type)
				if err != nil {
					return err
				}
			}
			return nil
		},
	}
}

func newConfigCommand(opts *rootOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Validate or inspect DevDock configuration",
	}

	cmd.AddCommand(
		&cobra.Command{
			Use:   "validate [path]",
			Short: "Validate a DevDock configuration",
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
					return writeJSON(cmd.OutOrStdout(), map[string]any{"valid": true, "path": path, "workspace": cfg.Workspace.Name})
				}
				_, err = fmt.Fprintf(cmd.OutOrStdout(), "[OK] Configuration valid: %s\n", path)
				return err
			},
		},
	)
	return cmd
}

func newVersionCommand(opts *rootOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the DevDock version",
		RunE: func(cmd *cobra.Command, args []string) error {
			if opts.output == "json" {
				return writeJSON(cmd.OutOrStdout(), map[string]string{"version": Version})
			}
			fmt.Fprintln(cmd.OutOrStdout(), Version)
			return nil
		},
	}
}

func writeJSON(w io.Writer, value any) error {
	encoder := newJSONEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}
