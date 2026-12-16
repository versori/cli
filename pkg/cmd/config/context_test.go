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

import (
	"encoding/json"
	"strings"
	"testing"

	yamlv3 "go.yaml.in/yaml/v3"
	"sigs.k8s.io/yaml"
)

const fakeJWT = "fake-jwt-token-not-real"

func TestContext_JWTHiddenFromOutputMarshalling(t *testing.T) {
	c := Context{Name: "prod", OrganisationId: "org-prod", JWT: fakeJWT}

	jsonOut, err := json.Marshal(c)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	if strings.Contains(string(jsonOut), fakeJWT) {
		t.Errorf("json output contains the token: %s", jsonOut)
	}

	yamlOut, err := yaml.Marshal(c)
	if err != nil {
		t.Fatalf("yaml.Marshal: %v", err)
	}
	if strings.Contains(string(yamlOut), fakeJWT) {
		t.Errorf("yaml output contains the token: %s", yamlOut)
	}
}

func TestContext_JWTStillPersistedToConfigFile(t *testing.T) {
	cfg := Config{
		ActiveContext: "prod",
		Contexts: map[string]Context{
			"prod": {Name: "prod", OrganisationId: "org-prod", JWT: fakeJWT},
		},
	}

	out, err := yamlv3.Marshal(cfg)
	if err != nil {
		t.Fatalf("yaml v3 Marshal: %v", err)
	}
	if !strings.Contains(string(out), "jwt: "+fakeJWT) {
		t.Fatalf("config file output lost the token: %s", out)
	}

	var back Config
	if err := yamlv3.Unmarshal(out, &back); err != nil {
		t.Fatalf("yaml v3 Unmarshal: %v", err)
	}
	if got := back.Contexts["prod"].JWT; got != fakeJWT {
		t.Errorf("read back JWT = %q, want %q", got, fakeJWT)
	}
}
