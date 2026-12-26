// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

package meta

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// ref is a path-anchored annotation site: a file plus the ID token to anchor on.
// Never a line number — line numbers drift between classification and migration.
type ref struct {
	File  string `yaml:"file"`
	Token string `yaml:"token"`
}

// registryEntry mirrors one invariant in invariants.yaml.
type registryEntry struct {
	ID         string   `yaml:"id"`
	Scope      string   `yaml:"scope"`
	OriginSpec string   `yaml:"origin_spec"`
	Legacy     []string `yaml:"legacy"`
	Summary    string   `yaml:"summary"`
	Severity   string   `yaml:"severity"`
	Status     string   `yaml:"status"`
	AssertedBy []string `yaml:"asserted_by"`
	External   bool     `yaml:"external"`
	Binding    string   `yaml:"binding"`
	Refs       []ref    `yaml:"refs"`
}

type scopeRecord struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Boundary    string   `yaml:"boundary"`
	Status      string   `yaml:"status"` // pending | migrated
	OriginSpecs []string `yaml:"origin_specs"`
	OwnedPaths  []string `yaml:"owned_paths"`  // path globs; MAY target individual files
	SharedFiles []string `yaml:"shared_files"` // exact paths annotating >1 scope
}

type registryDoc struct {
	Scopes     []scopeRecord   `yaml:"scopes"`
	Invariants []registryEntry `yaml:"invariants"`
}

// loadRegistry parses invariants.yaml from the repo root.
func loadRegistry(t *testing.T) registryDoc {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(findRepoRoot(t), "docs", "architecture", "invariants.yaml"))
	if err != nil {
		t.Fatalf("read invariants.yaml: %v", err)
	}
	var reg registryDoc
	if err := yaml.Unmarshal(data, &reg); err != nil {
		t.Fatalf("parse invariants.yaml: %v", err)
	}
	return reg
}

func TestRegistrySchemaParsesOwnershipFields(t *testing.T) {
	const fixture = `
scopes:
  - name: INV-PRESENCE
    status: migrated
    origin_specs: ["docs/superpowers/specs/x.md"]
    owned_paths: ["internal/grpc/focus/**"]
    shared_files: ["test/integration/wholesystem/census_test.go"]
invariants:
  - id: INV-PRESENCE-1
    scope: INV-PRESENCE
    origin_spec: "docs/superpowers/specs/x.md"
    legacy: ["INV-3@docs/superpowers/specs/x.md"]
    summary: "snapshot enumerates all active sessions"
    binding: pending
    refs:
      - {file: "internal/grpc/focus/presence.go", token: "INV-3"}
`
	var reg registryDoc
	if err := yaml.Unmarshal([]byte(fixture), &reg); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(reg.Scopes) != 1 {
		t.Fatalf("want 1 scope, got %d", len(reg.Scopes))
	}
	sc := reg.Scopes[0]
	if sc.Status != "migrated" || len(sc.OwnedPaths) != 1 || len(sc.SharedFiles) != 1 {
		t.Errorf("scope ownership fields not parsed: %+v", sc)
	}
	inv := reg.Invariants[0]
	if inv.OriginSpec == "" || len(inv.Refs) != 1 {
		t.Fatalf("invariant origin/refs not parsed: %+v", inv)
	}
	if inv.Refs[0].File != "internal/grpc/focus/presence.go" || inv.Refs[0].Token != "INV-3" {
		t.Errorf("ref not parsed: %+v", inv.Refs[0])
	}
}

// TestOwnedPathsPartition asserts that no path glob is claimed by two scopes'
// owned_paths unless it appears in some scope's shared_files allowlist. This is
// the deterministic F2 defense: owned_paths MUST partition the annotated tree
// so a mislabeled annotation (e.g. a scene file stamped INV-CRYPTO-*) cannot
// pass the provenance guard's ownership check.
func TestOwnedPathsPartition(t *testing.T) {
	reg := loadRegistry(t)
	shared := map[string]bool{}
	for _, sc := range reg.Scopes {
		for _, f := range sc.SharedFiles {
			shared[f] = true
		}
	}
	type entry struct {
		scope string
		g     ownedGlob
	}
	var all []entry
	for _, sc := range reg.Scopes {
		for _, p := range sc.OwnedPaths {
			if shared[p] {
				continue // explicitly shared; ownership waived
			}
			all = append(all, entry{sc.Name, parseOwnedGlob(p)})
		}
	}
	// Cross-scope pairwise. owned_paths MUST partition the annotated tree under
	// longest-prefix-wins semantics: a more-specific glob may carve a sub-area
	// out of a broader one (strict one-way containment — e.g. INV-CLUSTER
	// internal/eventbus/crypto/invalidation/** under INV-CRYPTO
	// internal/eventbus/crypto/**). Only flag (a) two globs covering the exact
	// same files, or (b) a genuinely ambiguous partial overlap where neither
	// contains the other (no winner). This supersedes the old exact-string-dup
	// check, which silently passed semantic prefix overlaps (holomush-hz0v4.14.20).
	for i := 0; i < len(all); i++ {
		for j := i + 1; j < len(all); j++ {
			a, b := all[i], all[j]
			if a.scope == b.scope {
				continue // a scope may sub-divide its own territory freely
			}
			switch globConflict(a.g, b.g) {
			case conflictSameFiles:
				t.Errorf("owned_paths overlap: %q (%s) and %q (%s) cover the same files; declare one in shared_files or make one a more-specific carve-out",
					a.g.raw, a.scope, b.g.raw, b.scope)
			case conflictAmbiguous:
				t.Errorf("ambiguous owned_paths overlap: %q (%s) and %q (%s) intersect but neither contains the other (no longest-prefix-wins winner); disambiguate via a more-specific glob or shared_files",
					a.g.raw, a.scope, b.g.raw, b.scope)
			}
			// conflictNone: disjoint, or strict one-way containment (intentional
			// longest-prefix-wins carve-out) — both allowed.
		}
	}
}

// registryVerifiesRE matches `// Verifies: INV-<SCOPE>-<N>` annotations in test files.
var registryVerifiesRE = regexp.MustCompile(`//\s*Verifies:\s*(INV-[A-Z]+-\d+)`)

// registryInvRefRE matches invariant IDs referenced in spec prose but not via Verifies.
// Used for the orphan-detection pass.
var registryInvRefRE = regexp.MustCompile(`\b(INV-[A-Z]+-\d+)\b`)

// checkRegistryBindings validates registry structural invariants (duplicate IDs,
// scope membership, binding presence, pending constraints, external path existence)
// against the provided bindings map (INV-ID → []file paths). Returns findings as
// strings so callers can either t.Error each finding (real-repo test) or assert
// the count matches expectations (table-driven subtests).
// root is used only for external path existence checks.
func checkRegistryBindings(reg registryDoc, bindings map[string][]string, root string) []string {
	var findings []string

	// Check for duplicate IDs and build scope-membership index.
	byID := make(map[string]registryEntry, len(reg.Invariants))
	seenScopes := make(map[string]bool)
	for _, e := range reg.Invariants {
		if _, dup := byID[e.ID]; dup {
			findings = append(findings, fmt.Sprintf("duplicate ID in registry: %s", e.ID))
		}
		byID[e.ID] = e
		parts := strings.SplitN(e.ID, "-", 3)
		if len(parts) == 3 {
			seenScopes[parts[0]+"-"+parts[1]] = true
		}
	}

	// Cross-check: every MIGRATED scope has at least one invariant. Pending
	// scopes are declared up-front by the .14.2 scaffold and populated as each
	// is migrated, so an empty pending scope is the expected mid-migration state
	// (holomush-hz0v4.14.5 — the first migrated scope surfaced this; before any
	// scope landed the enclosing test skipped, so the end-state assumption was
	// latent).
	for _, sc := range reg.Scopes {
		if sc.Status == "migrated" && !seenScopes[sc.Name] {
			findings = append(findings, fmt.Sprintf("migrated scope %s has no invariants", sc.Name))
		}
	}

	// Assert every registry entry has a binding or external path.
	for _, e := range reg.Invariants {
		if e.External {
			for _, p := range e.AssertedBy {
				absPath := filepath.Join(root, p)
				if _, statErr := os.Stat(absPath); statErr != nil {
					findings = append(findings, fmt.Sprintf("%s: external path %q does not exist: %v", e.ID, p, statErr))
				}
			}
			continue
		}
		if e.Binding == "pending" {
			if len(e.AssertedBy) > 0 {
				findings = append(findings, fmt.Sprintf("%s: binding: pending entries MUST NOT carry asserted_by (no fabricated bindings)", e.ID))
			}
			continue
		}
		if len(bindings[e.ID]) == 0 {
			findings = append(findings, fmt.Sprintf("%s: no test binding found (expected at least one `// Verifies: %s` comment in a *_test.go file)", e.ID, e.ID))
		}
	}
	return findings
}

// TestEveryRegistryInvariantHasBinding asserts that every invariant in
// docs/architecture/invariants.yaml has at least one test binding, or is
// explicitly marked binding: pending (tolerated — verification backfill tracked
// separately) or external: true.
func TestEveryRegistryInvariantHasBinding(t *testing.T) {
	root := findRepoRoot(t)

	// 1. Parse the YAML registry.
	data, err := os.ReadFile(filepath.Join(root, "docs", "architecture", "invariants.yaml"))
	if err != nil {
		t.Fatalf("read invariants.yaml: %v", err)
	}
	var reg registryDoc
	if err = yaml.Unmarshal(data, &reg); err != nil {
		t.Fatalf("parse invariants.yaml: %v", err)
	}
	if len(reg.Invariants) == 0 {
		// The registry is fully populated by the holomush-hz0v4.14 migration. A
		// zero-entry registry can now only mean a regression (a bad edit, a parse
		// that silently dropped the invariants: block, or a wrong path), so fail
		// loudly rather than vacuously pass. The scaffolding-phase t.Skip that
		// tolerated an empty registry while scopes landed one-by-one was removed
		// here (holomush-hz0v4.14.18).
		t.Fatal("invariants.yaml has zero invariant entries — the registry must be populated; an empty registry is a regression, not a valid state")
	}

	// 2. Walk the repo for // Verifies: annotations.
	rootFS, err := os.OpenRoot(root)
	if err != nil {
		t.Fatalf("open repo root: %v", err)
	}
	defer func() { _ = rootFS.Close() }()

	bindings := make(map[string][]string) // INV-ID -> list of file paths

	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if _, skip := skipDirs[d.Name()]; skip {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		f, openErr := rootFS.Open(rel)
		if openErr != nil {
			return openErr
		}
		fileData, readErr := io.ReadAll(f)
		closeErr := f.Close()
		if readErr != nil {
			return readErr
		}
		if closeErr != nil {
			return closeErr
		}
		matches := registryVerifiesRE.FindAllSubmatch(fileData, -1)
		for _, m := range matches {
			id := string(m[1])
			bindings[id] = append(bindings[id], rel)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk repo: %v", err)
	}

	// 3. Assert every registry entry has a binding or external path.
	for _, finding := range checkRegistryBindings(reg, bindings, root) {
		t.Error(finding)
	}

	pendingCount := 0
	for _, e := range reg.Invariants {
		if e.Binding == "pending" {
			pendingCount++
		}
	}
	t.Logf("registry: %d invariant(s) marked binding: pending (verification backfill tracked separately)", pendingCount)

	// 4. Orphan detection: scan the spec trees (specOrphanRoots) for
	// INV-<SCOPE>-<N> references that belong to a MIGRATED scope but are missing from the registry. Restricting to
	// migrated scopes makes the check incremental-migration-safe:
	//   - legacy family tokens (INV-RB-11, INV-TS-1, …) match the canonical regex
	//     but their prefix is not a declared scope — they migrate to a real scope
	//     later while specs retain the legacy label as the `legacy:` origin, so
	//     they are not orphans;
	//   - illustrative INV-<SCOPE>-N examples for not-yet-migrated scopes (e.g.
	//     INV-CRYPTO-1 in the registry-design specs) are tolerated until that
	//     scope is actually migrated.
	// Once a scope is migrated, every INV-<SCOPE>-N a spec references for it MUST
	// be registered. Surfaced by INV-PRESENCE as the first migrated scope
	// (holomush-hz0v4.14.5); before any scope landed this whole test skipped, so
	// the over-broad match was latent.
	// findSpecOrphans skips a missing root, so a renamed or misspelled root
	// would silently pass. In the real repository every root is tracked (via
	// .gitkeep where empty), so require each one to exist.
	for _, rel := range specOrphanRoots {
		if info, statErr := os.Stat(filepath.Join(root, rel)); statErr != nil || !info.IsDir() {
			t.Fatalf("orphan-check spec root %s is missing from the repository: %v", rel, statErr)
		}
	}
	orphans, err := findSpecOrphans(root, reg)
	if err != nil {
		t.Fatalf("walk specs: %v", err)
	}
	for id, n := range orphans {
		t.Errorf("orphan invariant %s referenced %d time(s) in spec trees but not in invariants.yaml", id, n)
	}
}

// TestFindSpecOrphansReportsUnregisteredID shows that the orphan scan can
// fail. The repository holds no orphan, so the scan of the real tree would
// also pass if the scan could report nothing.
func TestFindSpecOrphansReportsUnregisteredID(t *testing.T) {
	reg := registryDoc{
		Scopes:     []scopeRecord{{Name: "INV-EXAMPLE", Status: "migrated"}, {Name: "INV-LATER", Status: "pending"}},
		Invariants: []registryEntry{{ID: "INV-EXAMPLE-1"}},
	}
	root := t.TempDir()
	dir := filepath.Join(root, "openspec", "changes", "example")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	text := "INV-EXAMPLE-1 is registered. INV-EXAMPLE-2 is not, twice: INV-EXAMPLE-2. INV-LATER-7 waits.\n"
	if err := os.WriteFile(filepath.Join(dir, "design.md"), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	orphans, err := findSpecOrphans(root, reg)
	if err != nil {
		t.Fatal(err)
	}
	if len(orphans) != 1 || orphans["INV-EXAMPLE-2"] != 2 {
		t.Fatalf("orphans = %v, want INV-EXAMPLE-2 counted twice and nothing else", orphans)
	}
}

// specOrphanRoots are the spec trees the orphan check scans, relative to the
// repository root. openspec/changes includes openspec/changes/archive. The
// frozen GSD archive under .planning/ is deliberately absent: invariants born
// there are registered by hand.
var specOrphanRoots = []string{
	filepath.Join("docs", "superpowers", "specs"),
	filepath.Join("openspec", "specs"),
	filepath.Join("openspec", "changes"),
}

// findSpecOrphans returns every INV-<SCOPE>-N id referenced from a Markdown
// file under specOrphanRoots whose scope is migrated but which is missing from
// the registry, with its reference count. A root that does not exist is
// treated as empty.
func findSpecOrphans(root string, reg registryDoc) (map[string]int, error) {
	migratedScopes := make(map[string]bool, len(reg.Scopes))
	for _, sc := range reg.Scopes {
		if sc.Status == "migrated" {
			migratedScopes[sc.Name] = true
		}
	}
	known := make(map[string]bool, len(reg.Invariants))
	for _, e := range reg.Invariants {
		known[e.ID] = true
	}
	orphans := make(map[string]int)
	for _, rel := range specOrphanRoots {
		dir := filepath.Join(root, rel)
		if _, statErr := os.Stat(dir); errors.Is(statErr, fs.ErrNotExist) {
			continue
		}
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(d.Name(), ".md") {
				return nil
			}
			specData, readErr := os.ReadFile(path) //nolint:gosec // G122: meta-test walker reads in-repo doc files for invariant-ref grep; no symlink concern
			if readErr != nil {
				return readErr
			}
			for _, m := range registryInvRefRE.FindAllSubmatch(specData, -1) {
				id := string(m[1])
				parts := strings.SplitN(id, "-", 3)
				if len(parts) < 2 || !migratedScopes[parts[0]+"-"+parts[1]] {
					continue // not a migrated scope's canonical ID — not an orphan yet
				}
				if !known[id] {
					orphans[id]++
				}
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("walk %s: %w", rel, err)
		}
	}
	return orphans, nil
}

// bareInvRE matches a residual un-migrated bare INV-N token (no scope prefix).
var bareInvRE = regexp.MustCompile(`\bINV-\d+\b`)

// checkProvenance is the guard body, factored so the negative test can call it
// against a synthetic registry+tree and assert it returns findings.
func checkProvenance(root string, reg registryDoc) []string {
	var findings []string
	migrated := map[string]bool{}
	owned := map[string]string{} // glob -> scope (already partition-checked elsewhere)
	shared := map[string]map[string]bool{}
	for _, sc := range reg.Scopes {
		if sc.Status == "migrated" {
			migrated[sc.Name] = true
		}
		for _, p := range sc.OwnedPaths {
			owned[p] = sc.Name
		}
		shared[sc.Name] = map[string]bool{}
		for _, f := range sc.SharedFiles {
			shared[sc.Name][f] = true
		}
	}
	// For each migrated scope's recorded refs, confirm the canonical token is at that site.
	for _, e := range reg.Invariants {
		if !migrated[e.Scope] {
			continue
		}
		for _, r := range e.Refs {
			data, err := os.ReadFile(filepath.Join(root, r.File))
			if err != nil {
				findings = append(findings, fmt.Sprintf("%s: recorded ref unreadable (%v)", e.ID, err))
				continue
			}
			if !regexp.MustCompile(`\b` + regexp.QuoteMeta(e.ID) + `\b`).Match(data) {
				findings = append(findings, fmt.Sprintf("%s: canonical token absent at recorded site %s", e.ID, r.File))
			}
			// Ownership: the file must be owned by e.Scope OR explicitly shared to it.
			if !shared[e.Scope][r.File] && !pathOwnedBy(owned, r.File, e.Scope) {
				findings = append(findings, fmt.Sprintf("%s: ref %s not in %s owned_paths/shared_files", e.ID, r.File, e.Scope))
			}
		}
	}
	// Residual check: a migrated scope's owned files MUST NOT still carry a bare
	// INV-N (un-migrated) OR a registry-known *prefixed* legacy family token
	// (INV-RB-2, INV-P7-5, I-PRES-6, …). bareInvRE alone (\bINV-\d+\b) misses the
	// prefixed legacy tokens, so a forgotten legacy annotation in a migrated-scope
	// owned file survived silently until human diff review caught it
	// (holomush-hz0v4.14.21). legRE covers the prefixed legacy tokens; the two
	// regexes are disjoint by construction (legRE excludes bare INV-N), so a file
	// is reported at most once per offending token class.
	legRE := legacyTokenRE(reg)
	checkFile := func(scope, abs string) {
		rel, _ := filepath.Rel(root, abs)
		if shared[scope][rel] {
			return // shared files carry mixed/foreign scopes; checked via refs only
		}
		// abs is built from in-repo owned_paths globs (filepath.Join under root); no external taint.
		body, rerr := os.ReadFile(abs)
		if rerr != nil {
			return
		}
		if m := bareInvRE.Find(body); m != nil {
			findings = append(findings, fmt.Sprintf("%s: residual bare INV-N (%s) in migrated-scope file %s", scope, m, rel))
		}
		if legRE != nil {
			if m := legRE.Find(body); m != nil {
				findings = append(findings, fmt.Sprintf("%s: residual legacy token (%s) in migrated-scope file %s", scope, m, rel))
			}
		}
	}
	// Resolve each owned_paths entry to concrete files. Three shapes:
	//   dir/**      → WalkDir the subtree (skipDirs + .claude/worktrees guard — the
	//                 latter is explicit because skipDirs has no plain "worktrees"
	//                 key, so the .claude/worktrees pollution bug holomush-jb1ec is
	//                 only prevented by the path check below; keep both).
	//   dir/glob*.go → filepath.Glob. A literal-`*` path is NOT walkable by WalkDir
	//                 (it errors → silent skip), so file-glob owned_paths got NO
	//                 residual check before holomush-hz0v4.14.21 — expand them here.
	//   dir/file.go → a single concrete path, checked directly.
	for _, sc := range reg.Scopes {
		if sc.Status != "migrated" {
			continue
		}
		for _, glob := range sc.OwnedPaths {
			switch {
			case strings.HasSuffix(glob, "/**"):
				base := strings.TrimSuffix(glob, "/**")
				_ = filepath.WalkDir(filepath.Join(root, base), func(p string, d fs.DirEntry, err error) error {
					if err != nil {
						return nil //nolint:nilerr // missing dir glob → skip, not fatal
					}
					if d.IsDir() {
						if _, skip := skipDirs[d.Name()]; skip || strings.Contains(p, "/.claude/worktrees/") {
							return fs.SkipDir
						}
						return nil
					}
					checkFile(sc.Name, p)
					return nil
				})
			case strings.ContainsAny(glob, "*?["):
				matches, gerr := filepath.Glob(filepath.Join(root, glob))
				if gerr != nil {
					// A malformed glob (e.g. an unbalanced '[') would otherwise
					// silently skip the residual checks for this owned_path — the
					// exact silent-skip class this walk exists to close. Fail closed.
					findings = append(findings, fmt.Sprintf("%s: invalid owned_paths glob %q: %v", sc.Name, glob, gerr))
					continue
				}
				for _, p := range matches {
					checkFile(sc.Name, p)
				}
			default:
				checkFile(sc.Name, filepath.Join(root, glob))
			}
		}
	}
	return findings
}

// pathOwnedBy reports whether file matches any owned-path glob assigned to scope.
// Uses doublestar-style matching via filepath.Match on each path segment prefix;
// for simplicity a glob ending in /** matches any file under that prefix.
func pathOwnedBy(owned map[string]string, file, scope string) bool {
	for glob, sc := range owned {
		if sc != scope {
			continue
		}
		if strings.HasSuffix(glob, "/**") {
			if strings.HasPrefix(file, strings.TrimSuffix(glob, "**")) {
				return true
			}
			continue
		}
		if ok, _ := filepath.Match(glob, file); ok {
			return true
		}
	}
	return false
}

// legacyTokenRE builds a regex matching any registry-known *prefixed* legacy
// family token (INV-RB-2, INV-P7-5, I-PRES-6, INV-GW-1, INV-W9ML-3, …) recorded
// in any entry's legacy: list, stripped of its @origin suffix. Bare INV-N legacy
// tokens are EXCLUDED — those are already caught by bareInvRE, so excluding them
// keeps the two residual regexes disjoint (no double-report). Returns nil when
// there are no prefixed legacy tokens (empty alternation). Word boundaries on
// both ends mean a short token (INV-1) never matches inside a canonical id
// (INV-COMMAND-1) or a longer legacy token (INV-GW-1 vs INV-1). (holomush-hz0v4.14.21)
func legacyTokenRE(reg registryDoc) *regexp.Regexp {
	bareLegacy := regexp.MustCompile(`^INV-\d+$`)
	seen := map[string]bool{}
	var toks []string
	for _, e := range reg.Invariants {
		for _, l := range e.Legacy {
			tok := l
			if i := strings.IndexByte(tok, '@'); i >= 0 {
				tok = tok[:i]
			}
			tok = strings.TrimSpace(tok)
			if tok == "" || seen[tok] || bareLegacy.MatchString(tok) {
				continue
			}
			seen[tok] = true
			toks = append(toks, regexp.QuoteMeta(tok))
		}
	}
	if len(toks) == 0 {
		return nil
	}
	return regexp.MustCompile(`\b(?:` + strings.Join(toks, "|") + `)\b`)
}

// ownedGlob is a parsed owned_paths entry for semantic-overlap analysis.
//
//	subtree "dir/**"   → owns every path under dir/
//	file    "dir/name" → owns files matching name directly in dir (name MAY carry
//	                     a single-segment wildcard *,?,[…]; concrete if literal)
type ownedGlob struct {
	raw     string
	subtree bool
	dir     string // subtree root, or the containing directory for file globs
	name    string // file glob/name (empty for subtree)
}

func parseOwnedGlob(g string) ownedGlob {
	if strings.HasSuffix(g, "/**") {
		return ownedGlob{raw: g, subtree: true, dir: strings.TrimSuffix(g, "/**")}
	}
	dir, name := filepath.Split(g)
	return ownedGlob{raw: g, dir: strings.TrimSuffix(dir, "/"), name: name}
}

// dirUnderOrEq reports whether child is the same directory as parent or nested
// beneath it (segment-aligned path prefix).
func dirUnderOrEq(parent, child string) bool {
	return child == parent || strings.HasPrefix(child, parent+"/")
}

// globContains reports whether every file matched by b is also matched by a
// (a's coverage ⊇ b's). A strict one-way containment is an intentional
// longest-prefix-wins carve-out (the more-specific glob legitimately owns a
// sub-area of the broader one).
func globContains(a, b ownedGlob) bool {
	if a.subtree {
		return dirUnderOrEq(a.dir, b.dir) // b's subtree root, or its files' dir, lies under a
	}
	if b.subtree {
		return false // a file-level glob can never contain a whole subtree
	}
	if a.dir != b.dir {
		return false
	}
	return namePatternContains(a.name, b.name)
}

// globsOverlap reports whether a and b can both match some common file.
func globsOverlap(a, b ownedGlob) bool {
	if a.subtree && b.subtree {
		return dirUnderOrEq(a.dir, b.dir) || dirUnderOrEq(b.dir, a.dir)
	}
	if a.subtree {
		return dirUnderOrEq(a.dir, b.dir)
	}
	if b.subtree {
		return dirUnderOrEq(b.dir, a.dir)
	}
	if a.dir != b.dir {
		return false
	}
	return namePatternsOverlap(a.name, b.name)
}

// splitStar splits a single-segment filename pattern around its star span:
// everything before the first '*' and everything after the last '*'. Caller
// MUST ensure p contains a '*' (guarded by starOnly); the i<0 fallback keeps it
// panic-safe regardless.
func splitStar(p string) (pre, suf string) {
	i := strings.IndexByte(p, '*')
	if i < 0 {
		return p, ""
	}
	return p[:i], p[strings.LastIndexByte(p, '*')+1:]
}

// starOnly reports whether a pattern's only wildcard metacharacter is '*' (no
// '?' or '['). The prefix/suffix reconciliation in namePatternsOverlap and the
// witness method in namePatternContains are only sound for '*'-only patterns.
func starOnly(p string) bool {
	return strings.Contains(p, "*") && !strings.ContainsAny(p, "?[")
}

// namePatternsOverlap reports whether two single-segment filename patterns can
// match a common filename. Exact-vs-glob defers to filepath.Match; '*'-only
// glob-vs-glob reconciles the required prefix and suffix around the stars (a
// witness exists iff the literal prefixes are prefix-compatible and the literal
// suffixes are suffix-compatible — the star absorbs the middle). Patterns using
// '?'/'[' that can't be decided precisely are treated as POSSIBLY overlapping
// (fail-closed: a spurious flag forces an explicit shared_files/carve-out, while
// a missed overlap would let an ambiguous partition slip through).
func namePatternsOverlap(p, q string) bool {
	if p == q {
		return true
	}
	pWild := strings.ContainsAny(p, "*?[")
	qWild := strings.ContainsAny(q, "*?[")
	switch {
	case pWild && !qWild:
		ok, _ := filepath.Match(p, q)
		return ok
	case !pWild && qWild:
		ok, _ := filepath.Match(q, p)
		return ok
	case !pWild && !qWild:
		return p == q
	}
	if !starOnly(p) || !starOnly(q) {
		return true // '?'/'[' present — assume possible overlap (fail-closed)
	}
	pp, ps := splitStar(p)
	qp, qs := splitStar(q)
	return (strings.HasPrefix(pp, qp) || strings.HasPrefix(qp, pp)) &&
		(strings.HasSuffix(ps, qs) || strings.HasSuffix(qs, ps))
}

// namePatternContains reports whether every filename matching b also matches a.
// An exact a contains only itself; a '*'-only a is tested against representative
// witnesses of b. A '?'/'['-bearing a can't be soundly proven to contain b, so
// it returns false — fail-closed: a non-containment turns an overlap into a
// flagged ambiguity rather than silently allowing it as a carve-out.
func namePatternContains(a, b string) bool {
	if !strings.ContainsAny(a, "*?[") {
		return a == b
	}
	if !starOnly(a) {
		return false
	}
	for _, w := range nameWitnesses(b) {
		if ok, _ := filepath.Match(a, w); !ok {
			return false
		}
	}
	return true
}

// nameWitnesses returns representative filenames matching pattern b: the literal
// itself when b has no '*', else the star span filled with both the empty string
// and a non-empty padding so a candidate container must match every length.
func nameWitnesses(b string) []string {
	if !strings.Contains(b, "*") {
		return []string{b}
	}
	pre, suf := splitStar(b)
	return []string{pre + suf, pre + "Zz9" + suf}
}

// globConflictKind classifies a cross-scope owned_paths pair.
type globConflictKind int

const (
	conflictNone      globConflictKind = iota // disjoint, or intentional one-way carve-out
	conflictSameFiles                         // two globs cover the exact same files
	conflictAmbiguous                         // overlap with no longest-prefix-wins winner
)

// globConflict decides whether two cross-scope owned globs violate the
// longest-prefix-wins partition. Factored so the negative test can assert the
// decision directly (holomush-hz0v4.14.20).
func globConflict(a, b ownedGlob) globConflictKind {
	if !globsOverlap(a, b) {
		return conflictNone
	}
	ab := globContains(a, b)
	ba := globContains(b, a)
	switch {
	case ab && ba:
		return conflictSameFiles
	case !ab && !ba:
		return conflictAmbiguous
	default:
		return conflictNone // strict one-way containment: a carve-out, allowed
	}
}

func TestProvenanceGuard(t *testing.T) {
	root := findRepoRoot(t)
	reg := loadRegistry(t)
	if f := checkProvenance(root, reg); len(f) > 0 {
		for _, line := range f {
			t.Error(line)
		}
	}
}
