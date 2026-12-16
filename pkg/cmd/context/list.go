/*
 * Copyright (c) 2026 Versori Group Inc
 *
 * Use of this software is governed by the Business Source License 1.1
 * included in the LICENSE file at the root of this repository.
 *
 * Change Date: 2030-03-01
 * Change License: Apache License, Version 2.0
 *
 * As of the Change Date, in accordance with the Business Source License,
 * use of this software will be governed by the Apache License, Version 2.0.
 */

package context

import (
	"github.com/spf13/cobra"

	"github.com/versori/cli/pkg/cmd/config"
	"github.com/versori/cli/pkg/utils"
)

type list struct {
	configFactory *config.ConfigFactory
}

// ContextListItem is a context as shown by `context list`. It has no JWT field,
// so no output format can print the saved token.
type ContextListItem struct {
	Name              string
	OrganisationId    string
	URLOverwrite      string
	DisableReferences bool
}

func init() {
	utils.RegisterResource(ContextListItem{}, []string{"Name", "OrganisationId"})
}

func NewList(c *config.ConfigFactory) *cobra.Command {
	l := &list{
		configFactory: c,
	}

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List currently configured contexts. * denotes the active context.",
		Run:   l.Run,
	}

	return cmd
}

func (l *list) Run(cmd *cobra.Command, args []string) {
	l.configFactory.LoadConfig()

	l.configFactory.Print(listItems(l.configFactory.Config))
}

// listItems converts the saved contexts to list rows, prefixing the active
// context's name with "*".
func listItems(cfg *config.Config) []ContextListItem {
	items := make([]ContextListItem, 0, len(cfg.Contexts))
	for _, c := range cfg.Contexts {
		name := c.Name
		if name == cfg.ActiveContext {
			name = "*" + name
		}

		items = append(items, ContextListItem{
			Name:              name,
			OrganisationId:    c.OrganisationId,
			URLOverwrite:      c.URLOverwrite,
			DisableReferences: c.DisableReferences,
		})
	}

	return items
}
