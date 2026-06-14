package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) blogCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "blog",
		Short: "List Standard Ebooks blog posts",
		RunE: func(cmd *cobra.Command, _ []string) error {
			limit := a.effectiveLimit(20)
			posts, err := a.client.Blog(cmd.Context(), limit)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(posts, len(posts))
		},
	}
	return cmd
}
