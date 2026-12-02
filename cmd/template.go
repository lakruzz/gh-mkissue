package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/lakruzz/gh-mkissue/internal/config"
	"github.com/lakruzz/gh-mkissue/templates"
	"github.com/spf13/cobra"
)

func newTemplateCmd() *cobra.Command {
	cfg, cfgErr := config.Load()
	elaborate, output := cfg.Template.Elaborate, cfg.Template.Out

	command := &cobra.Command{
		Use:   "template",
		Short: "Create an issue template",
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			if cfgErr != nil {
				return cfgErr
			}
			template := templates.MinimalTemplate
			if elaborate {
				template = templates.ElaborateTemplate
			}
			if output == "-" {
				_, err := io.WriteString(command.OutOrStdout(), template)
				return err
			}
			directory := filepath.Dir(output)
			_, statErr := os.Stat(directory)
			if err := os.MkdirAll(directory, 0700); err != nil {
				return fmt.Errorf("create template directory: %w", err)
			}
			if errors.Is(statErr, os.ErrNotExist) {
				if err := os.WriteFile(filepath.Join(directory, ".gitignore"), []byte("*\n"), 0600); err != nil {
					return fmt.Errorf("write template .gitignore: %w", err)
				}
			}
			// #nosec G304 -- output path is supplied by the user
			file, err := os.OpenFile(output, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
			if err != nil {
				return fmt.Errorf("create template file: %w", err)
			}
			_, writeErr := io.WriteString(file, template)
			closeErr := file.Close()
			if writeErr != nil {
				return fmt.Errorf("write template file: %w", writeErr)
			}
			if closeErr != nil {
				return fmt.Errorf("close template file: %w", closeErr)
			}
			_, err = fmt.Fprintf(command.OutOrStdout(), "Created %s\n", output)
			return err
		},
	}
	command.Flags().BoolVarP(&elaborate, "elaborate", "e", elaborate, "Include the full issue template reference")
	command.Flags().StringVarP(&output, "out", "o", output, "Output file; default from .mkissues.jsonc (use - for stdout)")
	return command
}
