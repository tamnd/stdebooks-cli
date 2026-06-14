package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) newCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "new",
		Short: "List the 15 newest Standard Ebooks releases",
		RunE: func(cmd *cobra.Command, _ []string) error {
			limit := a.effectiveLimit(15)
			books, err := a.client.New(cmd.Context(), limit)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(books, len(books))
		},
	}
	return cmd
}
