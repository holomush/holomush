// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

package meta

import (
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// webGenerator is the generator of web/package.json. Its Renovate group
// auto-merges, because CI's stale-diff gate is the safeguard.
const webGenerator = "@bufbuild/protoc-gen-es"

// goGeneratorRuntimes maps each Go generator that ships inside a runtime
// module to that module of go.mod. protoc-gen-go-grpc is its own module, so
// it has no entry.
var goGeneratorRuntimes = map[string]string{
	"protoc-gen-go":         "google.golang.org/protobuf",
	"protoc-gen-connect-go": "connectrpc.com/connect",
}

var (
	bufLocalPluginRe = regexp.MustCompile(`(?m)^\s*- local: (protoc-gen-[a-z-]+)\s*$`)
	miseGoToolRe     = regexp.MustCompile(`(?m)^"go:([^"]+)" = "([^"]+)"\s*$`)
)

type renovateRule struct {
	GroupName         string   `json:"groupName"`
	MatchPackageNames []string `json:"matchPackageNames"`
	MatchUpdateTypes  []string `json:"matchUpdateTypes"`
	Automerge         *bool    `json:"automerge"`
}

func readRenovateRules(t *testing.T, root string) []renovateRule {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, ".github", "renovate.json"))
	require.NoError(t, err)
	var cfg struct {
		PackageRules []renovateRule `json:"packageRules"`
	}
	require.NoError(t, json.Unmarshal(data, &cfg))
	return cfg.PackageRules
}

func readRepoFile(t *testing.T, root string, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, name))
	require.NoError(t, err)
	return string(data)
}

// goGenerators returns the Go generators that the buf templates run, as a
// map from the command name to the package path and version of its `go:`
// tool in mise.toml. It fails if a template runs a generator that mise.toml
// does not pin.
func goGenerators(t *testing.T, root string) map[string][2]string {
	t.Helper()
	miseTools := map[string][2]string{}
	for _, m := range miseGoToolRe.FindAllStringSubmatch(readRepoFile(t, root, "mise.toml"), -1) {
		miseTools[path.Base(m[1])] = [2]string{m[1], m[2]}
	}
	generators := map[string][2]string{}
	for _, tmpl := range []string{"buf.gen.yaml", "buf.gen.internal.yaml"} {
		for _, m := range bufLocalPluginRe.FindAllStringSubmatch(readRepoFile(t, root, tmpl), -1) {
			tool, ok := miseTools[m[1]]
			require.True(t, ok, "%s runs %q, which is not a `go:` tool of mise.toml", tmpl, m[1])
			generators[m[1]] = tool
		}
	}
	require.NotEmpty(t, generators, "the buf templates must run at least one local Go generator")
	return generators
}

func TestRenovateWebCodegenGroupAutoMergesMinorAndPatchOnly(t *testing.T) {
	seenGroup := false
	automergeCovered := false
	for _, r := range readRenovateRules(t, findRepoRoot(t)) {
		if r.GroupName == "buf codegen" {
			seenGroup = true
			if r.Automerge != nil {
				assert.True(t, *r.Automerge, "group %q must not disable automerge: CI's codegen stale-diff gate is the safeguard", r.GroupName)
			}
		}
		if r.Automerge == nil || !*r.Automerge || len(r.MatchUpdateTypes) == 0 {
			continue
		}
		for _, p := range r.MatchPackageNames {
			if p != webGenerator {
				continue
			}
			automergeCovered = true
			for _, ut := range r.MatchUpdateTypes {
				require.NotEqual(t, "major", ut, "codegen automerge rule must not cover majors")
			}
		}
	}
	require.True(t, seenGroup, "the web codegen group must still exist")
	assert.True(t, automergeCovered, "%q needs an explicit minor/patch automerge rule (the group must not rely on the broader npm rule)", webGenerator)
}

// A person merges the Go codegen group, because a generator bump edits
// mise.toml. The group is what keeps a generator and its runtime in one pull
// request, so its members must be the generators of mise.toml and their
// runtime modules.
func TestRenovateGoCodegenGroupHoldsGeneratorsAndRuntimes(t *testing.T) {
	root := findRepoRoot(t)
	generators := goGenerators(t, root)
	want := make([]string, 0, len(generators)+len(goGeneratorRuntimes))
	for _, tool := range generators {
		want = append(want, tool[0])
	}
	for _, runtime := range goGeneratorRuntimes {
		want = append(want, runtime)
	}

	var groups []renovateRule
	for _, r := range readRenovateRules(t, root) {
		if r.GroupName == "buf codegen go" {
			groups = append(groups, r)
		}
	}
	require.Len(t, groups, 1, "exactly one rule must define the Go codegen group")
	assert.ElementsMatch(t, want, groups[0].MatchPackageNames)
	assert.Nil(t, groups[0].Automerge, "the Go codegen group takes automerge from the gomod and mise rules")
}

func TestGoGeneratorPinsFollowTheirRuntimes(t *testing.T) {
	root := findRepoRoot(t)
	goMod := readRepoFile(t, root, "go.mod")
	generators := goGenerators(t, root)
	for name, runtime := range goGeneratorRuntimes {
		tool, ok := generators[name]
		require.True(t, ok, "no buf template runs %q", name)
		m := regexp.MustCompile(`(?m)^\t` + regexp.QuoteMeta(runtime) + ` (v\S+)$`).FindStringSubmatch(goMod)
		require.NotNil(t, m, "go.mod must require %q directly", runtime)
		assert.Equal(t, m[1], "v"+tool[1], "mise.toml pins %q at another version than %q in go.mod: bump them together and run 'mise run proto'", tool[0], runtime)
	}
}
