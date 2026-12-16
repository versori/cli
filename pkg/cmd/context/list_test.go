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
	"encoding/json"
	"sort"
	"strings"
	"testing"

	"sigs.k8s.io/yaml"

	"github.com/versori/cli/pkg/cmd/config"
)

const fakeJWT = "fake-jwt-token-not-real"

func testConfig() *config.Config {
	return &config.Config{
		ActiveContext: "prod",
		Contexts: map[string]config.Context{
			"prod": {
				Name:              "prod",
				OrganisationId:    "org-prod",
				JWT:               fakeJWT,
				URLOverwrite:      "https://prod.example.com",
				DisableReferences: true,
			},
			"dev": {
				Name:           "dev",
				OrganisationId: "org-dev",
				JWT:            fakeJWT,
			},
		},
	}
}

func TestListItems_NoJWTInOutput(t *testing.T) {
	items := listItems(testConfig())

	jsonOut, err := json.Marshal(items)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	yamlOut, err := yaml.Marshal(items)
	if err != nil {
		t.Fatalf("yaml.Marshal: %v", err)
	}

	for format, out := range map[string]string{"json": string(jsonOut), "yaml": string(yamlOut)} {
		if strings.Contains(out, fakeJWT) {
			t.Errorf("%s output contains the token: %s", format, out)
		}
		if strings.Contains(strings.ToLower(out), "jwt") {
			t.Errorf("%s output contains a jwt key: %s", format, out)
		}
	}

	if !strings.Contains(string(jsonOut), `"OrganisationId"`) {
		t.Errorf("json output lost the OrganisationId key: %s", jsonOut)
	}
}

func TestListItems_KeepsFieldsAndMarksActive(t *testing.T) {
	items := listItems(testConfig())
	if len(items) != 2 {
		t.Fatalf("got %d items, want 2", len(items))
	}

	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })

	want := []ContextListItem{
		{Name: "*prod", OrganisationId: "org-prod", URLOverwrite: "https://prod.example.com", DisableReferences: true},
		{Name: "dev", OrganisationId: "org-dev"},
	}
	for i := range want {
		if items[i] != want[i] {
			t.Errorf("item %d = %+v, want %+v", i, items[i], want[i])
		}
	}
}
