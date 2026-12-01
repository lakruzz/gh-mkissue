package cmd

import (
	"fmt"

	"github.com/lakruzz/gh-mkissue/cmd/mkissue"
	"github.com/lakruzz/gh-mkissue/internal/config"
	"github.com/spf13/cobra"
)

func newCreateCmd() *cobra.Command {
	return newCreateCmdWith(mkissue.Create)
}

func newCreateCmdWith(create func(mkissue.CreateOptions) error) *cobra.Command {
	cfg, cfgErr := config.Load()
	defaults := cfg.Create
	issueFile, repo := "", ""
	branch, gist := defaults.Branch, defaults.Gist
	clean, createLabels := defaults.Clean, defaults.CreateLabels
	command := &cobra.Command{
		Use:   "create",
		Short: "Create a GitHub issue from a Markdown file",
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			if cfgErr != nil {
				return cfgErr
			}
			branchSet, gistSet := command.Flags().Changed("branch"), command.Flags().Changed("gist")
			if gist != "" && !gistSet && (repo != "" || branchSet) {
				gist = ""
			}
			if branchSet && gist != "" {
				return fmt.Errorf("cannot use both --branch and --gist flags together")
			}
			if repo != "" && gist != "" {
				return fmt.Errorf("cannot use both --repo and --gist flags together")
			}
			if !branchSet && repo == "" {
				branch = ""
			}
			return create(mkissue.CreateOptions{File: issueFile, Branch: branch, Gist: gist, Repo: repo, Clean: clean, CreateLabels: createLabels})
		},
	}
	command.Flags().StringVarP(&issueFile, "file", "f", "", "Path to the issue Markdown file (required)")
	command.Flags().StringVarP(&branch, "branch", "b", defaults.Branch, "Branch name to get the file from")
	command.Flags().StringVarP(&gist, "gist", "g", defaults.Gist, "Gist ID to get the file from")
	command.Flags().StringVarP(&repo, "repo", "r", "", "Repository to get the file from, in owner/repo format")
	command.Flags().BoolVarP(&clean, "clean", "c", defaults.Clean, "Delete the unchanged local source after successful creation")
	command.Flags().BoolVar(&createLabels, "create-labels", defaults.CreateLabels, "Create missing labels")
	_ = command.MarkFlagRequired("file")
	return command
}
