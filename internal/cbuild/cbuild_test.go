/*
 * Copyright (c) 2023 Arm Limited. All rights reserved.
 *
 * SPDX-License-Identifier: Apache-2.0
 */

package cbuild_test

import (
	"strings"
	"testing"

	"github.com/open-cmsis-pack/generator-bridge/internal/cbuild"
	"gopkg.in/yaml.v3"
)

func TestGeneratorImportBuildScope(t *testing.T) {
	for _, scope := range []string{"", "include", "exclude"} {
		g := cbuild.GeneratorImportType{
			Groups:     []cbuild.CgenGroupsType{{Group: "generated"}, {Group: "custom", BuildScope: "include"}},
			Components: []cbuild.CgenComponentType{{Component: "Device:Startup"}, {Component: "Other", BuildScope: "exclude"}},
		}
		g.ApplyBuildScope(scope)
		data, err := yaml.Marshal(g)
		if err != nil {
			t.Fatal(err)
		}
		var result cbuild.GeneratorImportType
		if err := yaml.Unmarshal(data, &result); err != nil {
			t.Fatal(err)
		}
		if result.Groups[0].BuildScope != scope || result.Components[0].BuildScope != scope ||
			result.Groups[1].BuildScope != "include" || result.Components[1].BuildScope != "exclude" {
			t.Errorf("unexpected output for scope %q:\n%s", scope, data)
		}
		if scope == "" && strings.Count(string(data), "build-scope:") != 2 {
			t.Errorf("unspecified scopes should be omitted:\n%s", data)
		}
	}
}
