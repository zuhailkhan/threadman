package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/zuhailkhan/threadman/internal/hooks"
)

func newSetupHooksCmd() *cobra.Command {
	var (
		provider string
		remove   bool
	)

	cmd := &cobra.Command{
		Use:   "setup-hooks",
		Short: "Configure per-response ingestion hooks for AI providers",
		Long: `Configure per-response ingestion hooks for AI providers.

With --remove, take the hooks out again. Do this before deleting threadman:
otherwise Claude Code, OpenCode and pi keep calling a command that is gone.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			one, all, done, doneAll := hooks.Setup, hooks.SetupAll, "configured", "all providers configured"
			if remove {
				one, all, done, doneAll = hooks.Remove, hooks.RemoveAll, "removed", "hooks removed from all providers"
			}
			if provider != "" {
				if err := one(provider); err != nil {
					return err
				}
				fmt.Printf("%s: %s\n", done, provider)
				return nil
			}
			errs := all()
			for _, e := range errs {
				fmt.Fprintln(os.Stderr, "!", e)
			}
			if len(errs) > 0 {
				return fmt.Errorf("%d provider(s) failed", len(errs))
			}
			fmt.Println(doneAll)
			return nil
		},
	}

	cmd.Flags().StringVar(&provider, "provider", "", "configure a single provider (claude, opencode, pi); default configures all")
	cmd.Flags().BoolVar(&remove, "remove", false, "remove the hooks instead of installing them")
	return cmd
}
