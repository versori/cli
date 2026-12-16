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

package config

type Context struct {
	Name           string `yaml:"name"`
	OrganisationId string `yaml:"organisation_id"`
	// The yaml tag saves the token to the config file; the json tag keeps it
	// out of command output (-o json and -o yaml both marshal through JSON).
	// Do not remove either.
	JWT               string `yaml:"jwt" json:"-"`
	URLOverwrite      string `yaml:"url_overwrite"`
	DisableReferences bool   `yaml:"disable_references,omitempty"`
}
