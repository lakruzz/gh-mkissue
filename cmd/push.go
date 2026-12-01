package cmd

import (
	"fmt"
	"io"

	"github.com/lakruzz/gh-mkissue/cmd/mkissue"
	"github.com/lakruzz/gh-mkissue/internal/config"
	"github.com/spf13/cobra"
)

func newPushCmd() *cobra.Command {
	return newPushCmdWith(mkissue.PushWithOptions)
}

func newPushCmdWith(push func([]int, mkissue.PushOptions, io.Writer) error) *cobra.Command {
	cfg, cfgErr := config.Load()
	directory, force, clean, createLabels := cfg.Push.Dir, cfg.Push.Force, cfg.Push.Clean, cfg.Push.CreateLabels
	command := &cobra.Command{
		Use:   "push <issue-numbers>",
		Short: "Update issues from local Markdown files",
		Long:  "Update issues from a comma-separated list of issue numbers. Body changes on issues with comments require --force.",
		Args:  cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			if cfgErr != nil {
				return cfgErr
			}
			if command.Flags().Changed("dir") && directory == "" {
				return fmt.Errorf("directory cannot be empty")
			}
			if !command.Flags().Changed("dir") {
				directory = cfg.ResolveDir(directory)
			}
			numbers, err := parseIssueNumbers(args[0])
			if err != nil {
				return err
			}
			return push(numbers, mkissue.PushOptions{Directory: directory, Force: force, Clean: clean, CreateLabels: createLabels}, command.OutOrStdout())
		},
	}
	command.Flags().StringVarP(&directory, "dir", "d", directory, "Draft directory; default from .mkissues.jsonc")
	command.Flags().BoolVarP(&force, "force", "f", force, "Allow description changes on issues with comments")
	command.Flags().BoolVarP(&clean, "clean", "c", clean, "Delete unchanged local drafts after successful updates")
	command.Flags().BoolVar(&createLabels, "create-labels", createLabels, "Create missing labels")
	return command
}
