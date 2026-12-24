// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

package meta

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// codegenPins are the Renovate-tracked packages whose bumps rewrite generated
// output: the Go generators of mise.toml, the go.mod runtime modules that
// Renovate bumps together with them, and the web generator of web/package.json.
var codegenPins = []string{
	"google.golang.org/protobuf",
	"google.golang.org/protobuf/cmd/protoc-gen-go",
	"connectrpc.com/connect",
	"connectrpc.com/connect/cmd/protoc-gen-connect-go",
	"google.golang.org/grpc/cmd/protoc-gen-go-grpc",
	"@bufbuild/protoc-gen-es",
}

func TestRenovateCodegenGroupsAutoMergeMinorAndPatchOnly(t *testing.T) {
	root := findRepoRoot(t)
	data, err := os.ReadFile(filepath.Join(root, ".github", "renovate.json"))
	require.NoError(t, err)

	var cfg struct {
		PackageRules []struct {
			GroupName         string   `json:"groupName"`
			MatchPackageNames []string `json:"matchPackageNames"`
			MatchUpdateTypes  []string `json:"matchUpdateTypes"`
			Automerge         *bool    `json:"automerge"`
		} `json:"packageRules"`
	}
	require.NoError(t, json.Unmarshal(data, &cfg))

	seenGroups := map[string]bool{}
	automergeCovered := map[string]bool{}
	for _, r := range cfg.PackageRules {
		if r.GroupName == "buf codegen" || r.GroupName == "buf codegen go" {
			seenGroups[r.GroupName] = true
			if r.Automerge != nil {
				assert.True(t, *r.Automerge, "group %q must not disable automerge: CI's codegen stale-diff gate is the safeguard now", r.GroupName)
			}
		}
		if r.Automerge != nil && *r.Automerge && len(r.MatchUpdateTypes) > 0 {
			for _, ut := range r.MatchUpdateTypes {
				require.NotEqual(t, "major", ut, "codegen automerge rule must not cover majors")
			}
			for _, p := range r.MatchPackageNames {
				automergeCovered[p] = true
			}
		}
	}
	require.True(t, seenGroups["buf codegen"] && seenGroups["buf codegen go"], "both codegen groups must still exist")
	for _, p := range codegenPins {
		assert.True(t, automergeCovered[p], "codegen pin %q needs an explicit minor/patch automerge rule (the codegen groups must not rely on the broader gomod and npm rules)", p)
	}
}
