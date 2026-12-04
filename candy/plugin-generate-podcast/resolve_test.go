package generatepodcast

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opencharly/plugin-generate-podcast/candy/plugin-generate-podcast/params"
)

// gitIn runs git in dir with a fixed identity, failing the test on any error.
func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=fixture", "-c", "user.email=fixture@example.invalid",
		"-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// merge commits one squash-shaped merge (subject + message) in repo and tags it.
func merge(t *testing.T, dir, tag, subject, message string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte(subject+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", subject, "-m", message)
	gitIn(t, dir, "tag", tag)
}

// gitTree is a temp umbrella of real checkouts, one merge of every kind the window must tell apart:
//
//	alpha  v2026.270.0100  below the floor                         -> excluded
//	alpha  v2026.280.0704  squash message IS the PR body           -> entry from git, no API call
//	beta   v2026.281.0900  commit-list squash, subject names (#7)  -> entry from the PR body (API)
//	gamma  v2026.279.1200  commit-list squash, no PR named         -> a tag gap
//	gamma  v2026.279.1300  squash message IS the PR body           -> entry
//	gamma  v0.2026279.1400 not a CalVer merge tag                  -> ignored
//	delta  (a directory, not a checkout)                           -> not scanned
func gitTree(t *testing.T) string { t.Helper(); return buildGitTree(t, true) }

// buildGitTree builds that umbrella; with legacy=false beta's merge already carries its PR body, so a
// window over the tree needs no API call (the CLI test drives the real, uninjected resolver).
func buildGitTree(t *testing.T, legacy bool) string {
	t.Helper()
	root := t.TempDir()
	for _, repo := range []string{"alpha", "beta", "gamma"} {
		dir := filepath.Join(root, repo)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		gitIn(t, dir, "init", "-q")
		gitIn(t, dir, "remote", "add", "origin", "https://github.com/opencharly/"+repo+".git")
	}
	if err := os.MkdirAll(filepath.Join(root, "delta"), 0o755); err != nil {
		t.Fatal(err)
	}
	a, b, g := filepath.Join(root, "alpha"), filepath.Join(root, "beta"), filepath.Join(root, "gamma")
	merge(t, a, "v2026.270.0100", "alpha below the floor (#1)", "## Summary\n\nshould not appear")
	merge(t, a, "v2026.280.0704", "alpha adds a new verb (#3)", "## Summary\n\nprovider: x\nmeasured 42 repos")
	if legacy {
		merge(t, b, "v2026.281.0900", "beta docs: a typo in README (#7)", "* docs: a typo\n* fixup")
	} else {
		merge(t, b, "v2026.281.0900", "beta docs: a typo in README (#7)", "## Summary\n\nfixes a typo in README")
	}
	merge(t, g, "v2026.279.1200", "gamma hand-merged without a PR", "* something")
	merge(t, g, "v2026.279.1300", "gamma was silently ignoring fail (#9)", "## Summary\n\nerror path fixed")
	gitIn(t, g, "tag", "v0.2026279.1400")
	return root
}

// prAPI answers the one PR the fixture's commit-list merge names, and counts every request.
func prAPI(calls *[]string) func(string) ([]byte, int, error) {
	return func(rawurl string) ([]byte, int, error) {
		*calls = append(*calls, rawurl)
		if strings.HasSuffix(rawurl, "/repos/opencharly/beta/pulls/7") {
			return []byte(`{"number":7,"title":"beta docs: a typo in README","body":"## Summary\n\nfixes a typo in README"}`), 200, nil
		}
		return nil, 404, nil
	}
}

// The window reads each repo's tagged merges at or after the floor: the squash message when it is the PR
// body, the named PR's body when it is not, and a gap when neither can be recovered.
func TestResolveMergeWindow(t *testing.T) {
	var calls []string
	b, err := ResolveMergeWindow(Deps{Root: gitTree(t), Get: prAPI(&calls)}, "2026.274")
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	want := []string{"alpha@2026.280.0704", "beta@2026.281.0900", "gamma@2026.279.1300"}
	if got := ids(b); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("entries: want %v, got %v", want, got)
	}
	for _, e := range b.Entries {
		if len(e.Digest) != 64 || e.Bytes == 0 || e.Resolver != params.Resolver("merge-window") || e.Calver < "2026.274" {
			t.Errorf("entry %s is not a usable receipt: %+v", e.Id, e)
		}
	}
	if !strings.Contains(b.Entries[0].Body, "measured 42 repos") {
		t.Errorf("a PR-body squash must be read from git: %q", b.Entries[0].Body)
	}
	if !strings.Contains(b.Entries[1].Body, "fixes a typo in README") || strings.Contains(b.Entries[1].Body, "* fixup") {
		t.Errorf("a commit-list squash must be replaced by its PR's body: %q", b.Entries[1].Body)
	}
	if len(calls) != 1 || !strings.HasSuffix(calls[0], "/repos/opencharly/beta/pulls/7") {
		t.Errorf("the API must be asked only for the commit-list merge's PR, got %v", calls)
	}
	if len(b.Tag_gaps) != 1 || b.Tag_gaps[0] != (params.TagGap{Repo: "gamma", Tag: "v2026.279.1200", Calver: "2026.279.1200"}) {
		t.Errorf("want exactly gamma's unrecoverable merge as a gap, got %+v", b.Tag_gaps)
	}
	if b.Repos_scanned != 3 || b.Repos_with_entries != 3 {
		t.Errorf("scan counts: scanned=%d with_entries=%d (delta is not a checkout)", b.Repos_scanned, b.Repos_with_entries)
	}
}

// A PR the API cannot serve is an ERROR naming the merge, never a silently thinner window.
func TestResolveMergeWindowFetchFailure(t *testing.T) {
	failing := func(string) ([]byte, int, error) { return nil, 500, nil }
	_, err := ResolveMergeWindow(Deps{Root: gitTree(t), Get: failing}, "2026.274")
	if err == nil || !strings.Contains(err.Error(), "beta@v2026.281.0900") {
		t.Fatalf("a failed PR fetch must fail the window and name the merge, got %v", err)
	}
}

// Fails without the guard: a floor that is not a CalVer is refused rather than silently matching everything.
func TestResolveRejectsBadCutoff(t *testing.T) {
	if _, err := ResolveMergeWindow(Deps{Root: gitTree(t)}, "2026-10-01"); err == nil {
		t.Fatal("expected an error for a non-CalVer cutoff")
	}
}

func ids(b params.SourceBundle) []string {
	out := make([]string, 0, len(b.Entries))
	for _, e := range b.Entries {
		out = append(out, e.Id)
	}
	return out
}

func bundle() params.SourceBundle {
	return params.SourceBundle{Entries: []params.Source{
		{Id: "alpha@2026.280.0704", Repo: "alpha", Calver: "2026.280.0704", Title: "adds a new verb",
			Body: "this adds a new verb\nmeasured 42 repos\nprovider: x\nblah\nblah\nblah\nblah\nblah\nblah\nblah\nblah\n"},
		{Id: "beta@2026.281.0900", Repo: "beta", Calver: "2026.281.0900", Title: "docs: typo",
			Body: "docs: a typo in README\n"},
		{Id: "gamma@2026.279.1200", Repo: "gamma", Calver: "2026.279.1200", Title: "was silently ignoring fail",
			Body: "it was silently ignoring fail; the error path is now refused\n"},
	}}
}

// Deterministic and ranked. NOTE: with exactly `want` entries NOTHING is skipped -- selection excludes
// only by RANKING, so the exclusion case needs more entries than `want`. (Asserting a skip at
// want == len(entries) was the author's error, not the code's.)
func TestSelectRanksAndIsDeterministic(t *testing.T) {
	b := bundle()
	b.Entries = append(b.Entries,
		params.Source{Id: "delta@2026.281.1200", Repo: "delta", Calver: "2026.281.1200",
			Body: "adds a new verb and fixes a refusal\nprovider: y\nmeasured 7 files\n"},
		params.Source{Id: "epsilon@2026.281.1300", Repo: "epsilon", Calver: "2026.281.1300",
			Body: "a new command default, 3 repos touched\n"})
	first, err := Select(b, 3)
	if err != nil {
		t.Fatalf("select: %v", err)
	}
	again, _ := Select(b, 3)
	if len(first.Chosen) != len(again.Chosen) {
		t.Fatalf("selection is not stable between runs")
	}
	for i := range first.Chosen {
		if first.Chosen[i].Source_id != again.Chosen[i].Source_id {
			t.Fatalf("order changed between runs: %v vs %v", first.Chosen[i], again.Chosen[i])
		}
	}
	if first.Chosen[0].Source_id != "alpha@2026.280.0704" {
		t.Errorf("capability entry should rank first, got %v", first.Chosen[0])
	}
	var sawDocsInSkipped bool
	for _, s := range first.Skipped {
		if s.Source_id == "beta@2026.281.0900" {
			sawDocsInSkipped = true
		}
		for _, sig := range s.Signals {
			if sig == "docs-only" && s.Score >= 0 {
				t.Errorf("a docs-only entry scored %d; the weight must make it unattractive", s.Score)
			}
		}
	}
	if !sawDocsInSkipped {
		t.Errorf("the docs-only entry should rank below `want` with 5 entries for 3 slots: %+v", first)
	}
}

// Fails without the constraint: one loud repo must not fill the show.
func TestSelectEnforcesDiversity(t *testing.T) {
	b := bundle()
	for _, c := range []string{"2026.281.1000", "2026.281.1100"} {
		b.Entries = append(b.Entries, params.Source{Id: "alpha@" + c, Repo: "alpha", Calver: c,
			Body: "adds a new verb\nprovider: x\nmeasured 9 repos\n"})
	}
	sel, err := Select(b, 3)
	if err != nil {
		t.Fatalf("select: %v", err)
	}
	n := 0
	for _, c := range sel.Chosen {
		if c.Repo == "alpha" {
			n++
		}
	}
	if n > 2 {
		t.Errorf("diversity constraint broken: %d entries from alpha", n)
	}
}

// Fails without the guard: `want` outside the format's 3..5 is refused.
func TestSelectRejectsOutOfRangeWant(t *testing.T) {
	if _, err := Select(bundle(), 9); err == nil {
		t.Fatal("expected an error for want=9")
	}
}
