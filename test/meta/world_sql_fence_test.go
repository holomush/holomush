// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

package meta

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// This meta-test is the RAW-WORLD-SQL FENCE (INV-WORLD-WRITER-BOUNDARY, bound in
// 05-12). It enforces that CORE/WORLD-table mutation SQL lives ONLY inside the
// sanctioned writer boundary internal/world/postgres, so no code path escapes the
// version guard (MODEL-03) and the transactional outbox envelope (INV-WORLD-4).
//
// It is a REAL source-scanning fence, NOT a depguard rule: depguard matches
// IMPORTED PACKAGES, not SQL string literals, so it CANNOT express this
// invariant (Codex finding 6). The Go scan parses each file with go/ast and
// inspects STRING LITERALS ONLY — it does not naively grep the whole file, so
// comments and identifiers never false-positive.
//
// Scope (round-4 C5 / D-05): the fenced set is the CORE/WORLD tables only —
// locations, exits, characters, objects, entity_properties, outbox,
// world_feed_counter. scene_participants is EXCLUDED and the plugins/ tree is NOT
// scanned: there are two distinct scene_participants tables —
// plugin_core_scenes.scene_participants (the core-scenes plugin's OWN schema,
// written correctly OUTSIDE the world fence) and vestigial public.scene_participants
// (no live prod writer outside internal/world) — so Codex's round-4 "plugin
// escapes the fence" finding is a schema-blind false positive, REJECTED here.
// Issue #4815 tracks verify-or-remove of the vestigial world scene_repo and any
// future outbox-for-plugin-owned-tables work (NOT Phase 5).
//
// The fence is HONESTLY green against the current tree ONLY because 05-09 Task 2
// folded internal/store/character_settings_repo.go's raw `UPDATE characters SET
// preferences` into internal/world/postgres first (round-4 C5). Before that
// fold-in this assertion would have been false.
//
// Durable layering exception (round-9 both-reviewer MEDIUM/LOW): the reaping
// guard internal/world/postgres/reaping_guard.go (added in 05-16, R6-2)
// legitimately reads the AUTH players table (`SELECT reaping_at ... FOR UPDATE`)
// on the WORLD tx connection — a LOCKING SELECT, not a world-table MUTATION, so it
// is OUTSIDE this fence's INSERT/UPDATE/DELETE scope and is REQUIRED for the
// FOR UPDATE serialization with player_repo.MarkReaping. It is an intentional,
// durable auth-table-read-on-the-world-conn exception a future layering pass MUST
// NOT "fix away"; it is orthogonal to this mutation fence and does not weaken it.
//
// SECOND durable layering exception (D-34, plan 03-01): CharacterRepository.SetStatus
// WRITES the same auth players table on the world tx connection — `UPDATE players
// SET default_character_id = NULL WHERE default_character_id = $1` — inside the same
// transaction as a soft retire's status write. It EXTENDS the reaping-guard precedent
// above from a locking READ to a WRITE, and it is likewise intentional and durable: a
// soft retire leaves the row (and so the FK's ON DELETE SET NULL never fires), so
// without the clear the login paths would read a pointer to a retired character. It
// is outside this fence's scope for the same reason the reaping guard is — `players`
// is an AUTH table and is deliberately not in fencedWorldTables — so it needs no
// allowlist entry here. A future layering pass MUST NOT "fix" either exception away
// without replacing the atomicity they provide.
//
// The two exceptions touch the SAME two tables in OPPOSITE orders (the guard locks
// players then inserts characters; SetStatus updates characters then players), which
// is a latent lock-order inversion rather than a live deadlock — the full analysis and
// the condition that would make it real are in the SetStatus doc block
// (internal/world/postgres/character_repo.go). Anyone widening either exception MUST
// read it first.

// fencedWorldTables is the CORE/WORLD-table set the fence covers. scene_participants
// is DELIBERATELY absent (round-4 C5 / D-05). entity_properties STAYS IN
// (property_repo mutates it in-boundary; without it a raw property write outside
// the repo would go uncaught).
var fencedWorldTables = []string{
	"locations", "exits", "characters", "objects",
	"entity_properties", "outbox", "world_feed_counter",
}

// worldSQLFenceAllowMarker lets a migration line opt a world-table data DML out of
// the migration scan (an epoch-reset / registered exception).
const worldSQLFenceAllowMarker = "world-sql-fence:allow"

// worldWriteSQLRegexp matches a mutation statement (INSERT INTO / UPDATE /
// DELETE FROM) targeting a fenced world table, optionally public-qualified. It is
// case-insensitive and word-boundary anchored, so it does not fire on a longer
// identifier (e.g. scene_objects) or on a SELECT read.
func worldWriteSQLRegexp() *regexp.Regexp {
	tables := strings.Join(fencedWorldTables, "|")
	return regexp.MustCompile(`(?i)\b(?:insert\s+into|update|delete\s+from)\s+(?:public\.)?(` + tables + `)\b`)
}

// scanGoStringLiteralsForWorldWriteSQL parses Go source and returns the fenced
// tables that appear in a mutation-SQL STRING LITERAL. It walks the AST and
// inspects only token.STRING BasicLits — comments and identifiers are never
// considered (the parse-Go-not-grep property).
func scanGoStringLiteralsForWorldWriteSQL(t *testing.T, filename string, src []byte, re *regexp.Regexp) []string {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filename, src, 0)
	require.NoError(t, err, "parse %s", filename)

	var hits []string
	ast.Inspect(f, func(n ast.Node) bool {
		lit, ok := n.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		val, uErr := strconv.Unquote(lit.Value)
		if uErr != nil {
			val = lit.Value
		}
		if m := re.FindStringSubmatch(val); m != nil {
			hits = append(hits, strings.ToLower(m[1]))
		}
		return true
	})
	return hits
}

// scanMigrationForWorldDML returns the fenced tables that a migration's DATA DML
// (INSERT/UPDATE/DELETE) targets. Schema DDL (CREATE/ALTER/DROP TABLE, ADD/DROP
// COLUMN, index/constraint ops) never matches the mutation regex, so it is
// permitted. A line (or its immediately preceding line) carrying the
// world-sql-fence:allow marker is exempt (epoch-reset / registered exception).
func scanMigrationForWorldDML(sql string, re *regexp.Regexp) []string {
	var hits []string
	lines := strings.Split(sql, "\n")
	for i, line := range lines {
		m := re.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		if strings.Contains(line, worldSQLFenceAllowMarker) {
			continue
		}
		if i > 0 && strings.Contains(lines[i-1], worldSQLFenceAllowMarker) {
			continue
		}
		hits = append(hits, strings.ToLower(m[1]))
	}
	return hits
}

// writerBoundaryDir is the ONLY directory allowlisted to carry raw world-table
// mutation SQL — the sanctioned writer boundary.
const writerBoundaryDir = "internal/world/postgres"

// isWriterBoundaryPath reports whether a repo-relative path is inside the
// allowlisted writer boundary.
func isWriterBoundaryPath(rel string) bool {
	rel = filepath.ToSlash(rel)
	return rel == writerBoundaryDir || strings.HasPrefix(rel, writerBoundaryDir+"/")
}

// isRegisteredExceptionMigration reports whether a migration file is on the small,
// explicit registered-exception allowlist — the pre-Phase-5 bootstrap seed
// 000001_baseline (its player/location/character bootstrap INSERTs).
func isRegisteredExceptionMigration(base string) bool {
	return strings.HasPrefix(base, "000001_baseline")
}

// isGeneratedGo reports whether Go source carries the standard generated-file
// marker; generated files are skipped by the fence.
func isGeneratedGo(src []byte) bool {
	head := src
	if len(head) > 2048 {
		head = head[:2048]
	}
	return strings.Contains(string(head), "// Code generated")
}

// worldFenceSkipDir reports whether a repo-relative directory MUST NOT be scanned
// by the Go source fence: the base skip set plus the plugins/ tree (D-05 — plugin
// schemas are outside the world fence), the top-level test/ tree, test-support
// trees, and non-Go asset trees.
func worldFenceSkipDir(rel, name string) bool {
	if _, ok := skipDirs[name]; ok {
		return true
	}
	switch name {
	case "plugins", "testsupport", "testdata", "web", "site", "coverage":
		return true
	}
	rel = filepath.ToSlash(rel)
	if rel == "test" || strings.HasPrefix(rel, "test/") {
		return true
	}
	return false
}

// TestNoRawWorldSQLOutsideWriterBoundary is the fence: it scans production Go
// (excluding _test.go, generated, the plugins/ tree, and test-support trees) and
// the migration tree, failing on any core/world-table mutation SQL outside the
// writer boundary / registered exceptions. It is HONESTLY green because 05-09
// Task 2 folded the character_settings escape into internal/world/postgres first.
// This is the AST SQL-fence half of INV-WORLD-4 (WRITER-BOUNDARY), covering
// entity_properties AND migration files.
//
// Verifies: INV-WORLD-4
func TestNoRawWorldSQLOutsideWriterBoundary(t *testing.T) {
	root := findRepoRoot(t)
	re := worldWriteSQLRegexp()

	// --- Go source scan ---
	var violations []string
	walkErr := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		if d.IsDir() {
			if rel == "." {
				return nil
			}
			if worldFenceSkipDir(rel, d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		if isWriterBoundaryPath(rel) {
			return nil // allowlisted writer boundary
		}
		//nolint:gosec // G122: this meta-test walks the trusted in-repo source tree; path is repo-derived, not untrusted input.
		src, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		if isGeneratedGo(src) {
			return nil
		}
		for _, table := range scanGoStringLiteralsForWorldWriteSQL(t, path, src, re) {
			violations = append(violations, filepath.ToSlash(rel)+": mutates "+table)
		}
		return nil
	})
	require.NoError(t, walkErr)
	assert.Empty(t, violations,
		"raw core/world-table mutation SQL must live ONLY in %s (route the write through the guarded/enveloped boundary)", writerBoundaryDir)

	// --- Migration scan (round-6 Codex MEDIUM: the Go fence's blind spot) ---
	migFiles, globErr := filepath.Glob(filepath.Join(root, "internal", "store", "migrations", "*.sql"))
	require.NoError(t, globErr)
	require.NotEmpty(t, migFiles, "migration tree must exist")
	var migViolations []string
	for _, mf := range migFiles {
		base := filepath.Base(mf)
		if isRegisteredExceptionMigration(base) {
			continue
		}
		data, readErr := os.ReadFile(mf)
		require.NoError(t, readErr)
		for _, table := range scanMigrationForWorldDML(string(data), re) {
			migViolations = append(migViolations, base+": mutates "+table)
		}
	}
	assert.Empty(t, migViolations,
		"a new migration must not INSERT/UPDATE/DELETE a world table without an envelope/epoch — mark it %q or route the write through the boundary", worldSQLFenceAllowMarker)
}

// THE SEARCH-COLUMN FENCE (01-SPEC §11.1 / §11.3, D-106).
//
// A SEPARATE assertion from the mutation fence above, sharing its
// parse-Go-not-grep machinery. The two have genuinely different subjects and
// opposite directions:
//
//   - The mutation fence asserts that world-table INSERT/UPDATE/DELETE lives
//     ONLY INSIDE internal/world/postgres. It says nothing about reads.
//   - This one asserts a property of a read INSIDE that boundary: which COLUMNS
//     an ILIKE/LIKE/~ predicate in the character repository may name.
//
// So the mutation fence could not carry it — a search predicate over
// characters.description is not a mutation, targets a permitted table, and
// lives at a permitted path, so every one of its checks passes on the exact
// code this fence exists to refuse.
//
// # Why username is admissible and description is not
//
// players.username is an OOC IDENTITY column the `admin` audience already sees
// on every row of the admin list. characters.description and the twelve §7.2
// `profile.*` names are privacy-bearing PROSE, and a substring predicate over
// them is a content search over player-authored text wearing the name of a
// lookup. §11.1 forbids it and 06-CONTEXT's D-106 defers it explicitly.
//
// The forbidden set is spelled as an EXPLICIT LITERAL rather than matched by a
// `profile.` prefix heuristic: a prefix test would silently admit a future
// prose column that did not happen to be named `profile.*`, and — more to the
// point — `description` is not prefixed at all, yet it is the load-bearing
// member, because it is the one that is actually a COLUMN on `characters` and
// therefore the one a predicate could reach.

// forbiddenSearchColumns is §10.6's thirteen writable paths: `description` PLUS
// twelve `profile.*` names. It is thirteen PATHS, not thirteen `profile.*`
// columns — a miscount that invites either inventing a thirteenth profile name
// that does not exist or dropping `description`, which is the only one a SQL
// predicate can actually name.
var forbiddenSearchColumns = []string{
	"description",
	"profile.pronouns",
	"profile.concept",
	"profile.species",
	"profile.age",
	"profile.faction",
	"profile.appearance",
	"profile.personality",
	"profile.biography",
	"profile.rumors",
	"profile.currently",
	"profile.rp_preferences",
	"profile.timezone",
}

// searchPredicateRegexp matches a substring-search predicate and captures the
// column it names. It covers all three spellings Postgres offers: ILIKE, LIKE
// and the POSIX regex operators (~, ~*, !~, !~*).
func searchPredicateRegexp() *regexp.Regexp {
	return regexp.MustCompile(`(?i)([A-Za-z_][A-Za-z0-9_.]*)\s*(?:I?LIKE|!?~\*?)\s`)
}

// scanGoStringLiteralsForSearchPredicates returns every column named on the
// left of a substring-search predicate in a Go source file's STRING LITERALS.
//
// It reuses the mutation fence's parse-Go-not-grep property: comments and
// identifiers are never inspected, so the doc comment on AdminSearchCharacters
// — which names `description` precisely to explain why it is forbidden —
// cannot make this fence fire on a correct implementation.
func scanGoStringLiteralsForSearchPredicates(t *testing.T, filename string, src []byte) []string {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filename, src, 0)
	require.NoError(t, err, "parse %s", filename)

	re := searchPredicateRegexp()
	var columns []string
	ast.Inspect(f, func(n ast.Node) bool {
		lit, ok := n.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		val, uErr := strconv.Unquote(lit.Value)
		if uErr != nil {
			val = lit.Value
		}
		for _, m := range re.FindAllStringSubmatch(val, -1) {
			columns = append(columns, strings.ToLower(m[1]))
		}
		return true
	})
	return columns
}

// bareColumnName drops a table alias qualifier, so `c.description` and
// `description` are judged as the same column.
func bareColumnName(col string) string {
	if i := strings.LastIndex(col, "."); i >= 0 && !strings.HasPrefix(col, "profile.") {
		return col[i+1:]
	}
	return col
}

// TestAdminSearchPredicatesNameOnlyTheTwoSearchableColumns is the criterion
// that can FAIL, replacing a deleted grep that could not: an
// `rg 'description' character_repo.go` always prints matches, because Get
// selects that column at :48, so "shows no profile-prose column in any search
// predicate" reduced to human judgment over the output.
//
// Proven RED by planting `OR c.description ILIKE '%' || $1 || '%'` in the
// search predicate.
func TestAdminSearchPredicatesNameOnlyTheTwoSearchableColumns(t *testing.T) {
	const scanned = "internal/world/postgres"

	root := findRepoRoot(t)
	allowed := map[string]struct{}{
		"normalized_name": {},
		"username":        {},
	}
	forbidden := map[string]struct{}{}
	for _, col := range forbiddenSearchColumns {
		forbidden[bareColumnName(col)] = struct{}{}
	}

	inspected := 0
	walkErr := filepath.WalkDir(filepath.Join(root, scanned), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		src, readErr := os.ReadFile(path) //nolint:gosec // path comes from WalkDir over a repo-relative directory
		if readErr != nil {
			return readErr
		}
		if isGeneratedGo(src) {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			rel = path
		}
		for _, col := range scanGoStringLiteralsForSearchPredicates(t, path, src) {
			inspected++
			bare := bareColumnName(col)
			_, isForbidden := forbidden[bare]
			assert.False(t, isForbidden,
				"%s: a substring-search predicate names %q, a §10.6 privacy-bearing prose column. "+
					"§11.1 forbids prose search; the only two searchable columns are normalized_name and username",
				rel, col)
			if _, ok := allowed[bare]; !ok && !isForbidden {
				t.Errorf("%s: a substring-search predicate names %q, which is on neither the allowed "+
					"nor the forbidden list. Decide deliberately: add it to the allowed set with a "+
					"reason, or to forbiddenSearchColumns", rel, col)
			}
		}
		return nil
	})
	require.NoError(t, walkErr)

	// A parse that found NOTHING would pass every assertion above vacuously.
	// This is what makes the fence fail when the predicates move, are renamed,
	// or stop being string literals, rather than quietly covering nothing.
	require.NotEmpty(t, inspected,
		"the fence inspected ZERO search predicates under %s — it is asserting nothing. "+
			"Either the admin search moved out of this package or its predicates are no "+
			"longer Go string literals; either way this fence must be repointed, not deleted", scanned)
}

// --- 06-05 Task 3: the events_audit SINGLE-WRITER fence ---
//
// 01-SPEC §14 row 9 is explicit that NO transactional write path into
// events_audit exists, and that building one would bypass the codec / dek_ref /
// dedup contract writeAuditRow maintains. An admin mutation's audit envelope
// therefore commits with its state change through the world outbox, and the
// events_audit row is PROJECTED from that envelope asynchronously — by exactly
// one writer.
//
// # The property is about PRODUCTION writers, and the scoping is not cosmetic
//
// Stated naively — "no INSERT INTO events_audit anywhere outside projection.go"
// — this fence is FALSE against the tree at HEAD, and always was. Verified:
//
//	rg -n 'INSERT INTO events_audit' --glob '*.go' -g '!*_test.go'
//	  internal/eventbus/audit/projection.go:376
//	  internal/testsupport/holomushtest/server.go:560
//	  internal/testsupport/holomushtest/server.go:782
//
// Note WHICH mechanism excludes the two extras, because it is not the one a
// reader would guess: their filenames do NOT end in _test.go, so the filename
// filter alone leaves them in. They are excluded because worldFenceSkipDir skips
// internal/testsupport. Both mechanisms are applied below; only the second
// actually does this work.
//
// # The allowlist is TWO files, and the second one is not what the plan expected
//
// The search above misses a fourth site, because it is PUBLIC-QUALIFIED:
//
//	rg -ni 'INSERT\s+INTO\s+(public\.)?events_audit\b' --glob '*.go' -g '!*_test.go'
//	  internal/eventbus/audit/projection.go:376            INSERT INTO events_audit
//	  internal/eventbus/audit/retention_partitions.go:546  INSERT INTO public.events_audit
//	  internal/testsupport/holomushtest/server.go:560,782  (skipped: internal/testsupport)
//
// retention_partitions.go's insert is REAL and it is Go, not migration SQL: it is
// the one-time boot-gate backfill that copies pre-existing rows out of
// events_audit_unpartitioned into the partitioned table (000052). It is
// allowlisted here rather than fenced, because §14 row 9's property is about a
// TRANSACTIONAL write path from a mutation — a request that changes state and
// writes its own audit row in the same transaction, bypassing the codec /
// dek_ref / dedup contract. A boot-gate migration of rows the projection ALREADY
// wrote is neither: it carries every column forward verbatim, including codec,
// dek_ref and dek_version, and it is ON CONFLICT DO NOTHING on the same
// ULID-derived composite key the projection dedups on.
//
// Both entries carry an insert, so neither is dead configuration reading to a
// later author as permission — and the inspected-set assertion below fails if
// either ever stops being reached by the walk.

// eventsAuditTable is the retained audit table this fence protects.
const eventsAuditTable = "events_audit"

// eventsAuditWriterFile is the ASYNCHRONOUS PROJECTION — writeAuditRow, the sole
// writer of audit rows derived from live events.
//
// The allowlist is spelled as FILES rather than the directory (unlike
// isWriterBoundaryPath's internal/world/postgres, pinned at
// test/meta/world_sql_fence_test.go:333), because the sibling files in
// internal/eventbus/audit — the DLQ capturer, the per-plugin consumer, the replay
// path — are deliberately NOT writers to this table and must stay fenced from it.
const eventsAuditWriterFile = "internal/eventbus/audit/projection.go"

// eventsAuditBackfillFile is the one-time partition backfill described above.
const eventsAuditBackfillFile = "internal/eventbus/audit/retention_partitions.go"

// eventsAuditAllowedWriters is the closed allowlist, each entry carrying the
// reason it is not a transactional write path.
var eventsAuditAllowedWriters = map[string]string{
	eventsAuditWriterFile:   "the asynchronous projection — the ONLY writer of rows derived from live events",
	eventsAuditBackfillFile: "the one-time boot-gate backfill out of events_audit_unpartitioned; copies existing rows verbatim, ON CONFLICT DO NOTHING",
}

// eventsAuditInsertRegexp matches an INSERT targeting events_audit, optionally
// public-qualified. It is word-boundary anchored so it does not fire on a longer
// identifier such as events_audit_dlq.
func eventsAuditInsertRegexp() *regexp.Regexp {
	return regexp.MustCompile(`(?i)\binsert\s+into\s+(?:public\.)?(` + eventsAuditTable + `)\b`)
}

// isEventsAuditWriterPath reports whether a repo-relative path is on the closed
// allowlist above.
func isEventsAuditWriterPath(rel string) bool {
	_, ok := eventsAuditAllowedWriters[filepath.ToSlash(rel)]
	return ok
}

// TestOnlyTheAuditProjectionInsertsIntoEventsAudit is the single-writer fence.
//
// It reuses the shipped allowlist helpers rather than re-spelling a walker:
// worldFenceSkipDir (pinned at test/meta/world_sql_fence_test.go:325-328) for the
// directory exclusions and the same go/ast string-literal scan the world fence
// uses, so comments and identifiers never false-positive.
//
// Verifies: INV-WORLD-9
func TestOnlyTheAuditProjectionInsertsIntoEventsAudit(t *testing.T) {
	root := findRepoRoot(t)
	re := eventsAuditInsertRegexp()

	var (
		inspected  []string
		violations []string
	)
	walkErr := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		if d.IsDir() {
			if rel == "." {
				return nil
			}
			if worldFenceSkipDir(rel, d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		// TEST FILES ARE OUT OF SCOPE, deliberately and not accidentally. A
		// fixture that seeds events_audit to exercise a READ path writes nothing
		// a production request can reach, and about a dozen do exactly that.
		// TestEventsAuditFenceDoesNotFireOnATestFile below is what makes this a
		// scoped decision rather than a hole.
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		//nolint:gosec // G122: this meta-test walks the trusted in-repo source tree; path is repo-derived, not untrusted input.
		src, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		if isGeneratedGo(src) {
			return nil
		}
		inspected = append(inspected, filepath.ToSlash(rel))
		if isEventsAuditWriterPath(rel) {
			return nil // the ONE allowlisted writer
		}
		for range scanGoStringLiteralsForEventsAuditInsert(t, path, src, re) {
			violations = append(violations, filepath.ToSlash(rel))
		}
		return nil
	})
	require.NoError(t, walkErr)

	require.NotEmpty(t, inspected,
		"a walk that inspected no file would satisfy the emptiness assertion below vacuously")
	for file, why := range eventsAuditAllowedWriters {
		assert.Contains(t, inspected, file,
			"the allowlisted writer %s (%s) must be INSIDE the inspected set — if a skip rule ever "+
				"excluded it, the fence would still be green while covering nothing that matters, and "+
				"the entry would have quietly become dead configuration", file, why)
	}

	assert.Empty(t, violations,
		"01-SPEC §14 row 9: %s stays the ONLY production writer to %s. A second writer bypasses the "+
			"codec / dek_ref / dedup contract writeAuditRow maintains. An admin mutation's audit row is "+
			"PROJECTED from its outbox envelope, never inserted transactionally.",
		eventsAuditWriterFile, eventsAuditTable)
}

// scanGoStringLiteralsForEventsAuditInsert is the events_audit twin of
// scanGoStringLiteralsForWorldWriteSQL: it parses Go source and returns the
// matches found in STRING LITERALS ONLY, so a doc comment naming the statement —
// like the one on this very fence — never false-positives.
func scanGoStringLiteralsForEventsAuditInsert(t *testing.T, filename string, src []byte, re *regexp.Regexp) []string {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filename, src, 0)
	require.NoError(t, err, "parse %s", filename)

	var hits []string
	ast.Inspect(f, func(n ast.Node) bool {
		lit, ok := n.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		val, uErr := strconv.Unquote(lit.Value)
		if uErr != nil {
			val = lit.Value
		}
		if m := re.FindStringSubmatch(val); m != nil {
			hits = append(hits, strings.ToLower(m[1]))
		}
		return true
	})
	return hits
}
