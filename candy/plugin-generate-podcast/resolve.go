package generatepodcast

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/opencharly/plugin-generate-podcast/candy/plugin-generate-podcast/params"
)

// calverTag matches a merge tag: v<YYYY>.<DDD>.<HHMM>, the CalVer tag-on-merge mints at a merge commit.
var calverTag = regexp.MustCompile(`^v([0-9]{4}\.[0-9]{3}\.[0-9]{4})$`)

// calverFloor matches a CalVer floor: <YYYY>.<DDD>
var calverFloor = regexp.MustCompile(`^[0-9]{4}\.[0-9]{3}$`)

// prNumber matches the `(#N)` GitHub appends to a squash merge's subject.
var prNumber = regexp.MustCompile(`\(#([0-9]+)\)\s*$`)

// githubSlug matches an `origin` URL of a GitHub repository, https or ssh form.
var githubSlug = regexp.MustCompile(`github\.com[:/]([^/\s]+/[^/\s]+?)(\.git)?/?$`)

// ResolveMergeWindow builds a #SourceBundle from the merges each repository tagged at or after `cutoff`.
//
// A merge's record is its squash commit, whose message is the pull request's title and body, at the CalVer
// tag tag-on-merge mints there (DESIGN D-CODE-4). Each top-level checkout under d.Root is read: its
// `vYYYY.DDD.HHMM` tags at or above the floor, and the commit each one names. The cutoff is a STRING
// comparison on `YYYY.DDD` -- CalVer sorts lexicographically as chronologically, so "since the cutoff" needs
// no date arithmetic.
//
// A merge squashed before its repository's squash message became the PR body carries the commit list
// instead. For such a merge the record is the body of the pull request its subject names (`(#N)`), read
// from the live API through d.get. A tag whose record can be recovered neither way is a gap the episode must
// be able to state, and it is reported rather than silently lost.
func ResolveMergeWindow(d Deps, cutoff string) (params.SourceBundle, error) {
	if !calverFloor.MatchString(cutoff) {
		return params.SourceBundle{}, fmt.Errorf("resolve: cutoff %q is not a CalVer floor (YYYY.DDD)", cutoff)
	}
	repos, err := os.ReadDir(d.Root)
	if err != nil {
		return params.SourceBundle{}, fmt.Errorf("resolve: reading %s: %w", d.Root, err)
	}
	var b params.SourceBundle
	b.Cutoff = cutoff
	b.Generated_at = time.Now().UTC().Format(time.RFC3339)

	for _, r := range repos {
		if !r.IsDir() || strings.HasPrefix(r.Name(), ".") {
			continue
		}
		repo := r.Name()
		dir := filepath.Join(d.Root, repo)
		if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
			continue // not a checkout: it carries no merges, and is not an error
		}
		out, err := d.git(dir, "tag", "--list", "v*")
		if err != nil {
			return params.SourceBundle{}, fmt.Errorf("resolve: listing %s's tags: %w", repo, err)
		}
		b.Repos_scanned++
		n := 0
		for _, tag := range strings.Fields(string(out)) {
			m := calverTag.FindStringSubmatch(tag)
			if m == nil || m[1] < cutoff {
				continue // below the floor, or not a CalVer merge tag
			}
			calver := m[1]
			body, ok, err := mergeRecord(d, dir, tag)
			if err != nil {
				return params.SourceBundle{}, fmt.Errorf("resolve: %s@%s: %w", repo, tag, err)
			}
			if !ok {
				b.Tag_gaps = append(b.Tag_gaps, params.TagGap{Repo: repo, Tag: tag, Calver: calver})
				continue
			}
			// ONE place computes a digest/byte count/title (resolvers.go's newSource), so a merge-window
			// receipt and a file/glob/doc receipt are comparable by construction.
			src := newSource("merge-window", repo+"@"+calver, repo+"@"+tag, repo, "", body)
			src.Calver = calver
			b.Entries = append(b.Entries, src)
			n++
		}
		if n > 0 {
			b.Repos_with_entries++
		}
	}
	sort.Slice(b.Entries, func(i, j int) bool { return b.Entries[i].Id < b.Entries[j].Id })
	sort.Slice(b.Tag_gaps, func(i, j int) bool {
		if b.Tag_gaps[i].Repo != b.Tag_gaps[j].Repo {
			return b.Tag_gaps[i].Repo < b.Tag_gaps[j].Repo
		}
		return b.Tag_gaps[i].Tag < b.Tag_gaps[j].Tag
	})
	return b, nil
}

// mergeRecord returns the record of the merge `tag` names in the checkout `dir`: the squash commit's
// message when it is the pull request's body, else the body of the pull request its subject names. ok is
// false when neither is available -- the tag is then a gap, not an error.
func mergeRecord(d Deps, dir, tag string) (body []byte, ok bool, err error) {
	out, err := d.git(dir, "log", "-1", "--no-color", "--format=%s%x1f%b", tag+"^{commit}")
	if err != nil {
		return nil, false, err
	}
	subject, message, _ := strings.Cut(strings.TrimRight(string(out), "\n"), "\x1f")
	if isPRBody(message) {
		return []byte("# " + subject + "\n\n" + strings.TrimSpace(message) + "\n"), true, nil
	}
	m := prNumber.FindStringSubmatch(subject)
	if m == nil {
		return nil, false, nil // no PR named: an unrecoverable record
	}
	url, err := d.git(dir, "remote", "get-url", "origin")
	if err != nil {
		return nil, false, nil // no origin to ask: an unrecoverable record
	}
	slug := githubSlug.FindStringSubmatch(strings.TrimSpace(string(url)))
	if slug == nil {
		return nil, false, nil
	}
	num, _ := strconv.Atoi(m[1])
	pr, err := fetchItem(d, "merge-window", slug[1]+"#"+m[1], d.apiBase()+"/repos/"+slug[1]+"/pulls/"+strconv.Itoa(num))
	if err != nil {
		return nil, false, err
	}
	if strings.TrimSpace(pr.Body) == "" {
		return nil, false, nil // a PR with no body carries no record
	}
	return []byte("# " + subject + "\n\n" + strings.TrimSpace(pr.Body) + "\n"), true, nil
}

// isPRBody reports whether a squash commit's message is a pull request's body: an org PR body carries the
// required `## Summary` section, and a commit-list message never does.
func isPRBody(message string) bool {
	for _, line := range strings.Split(message, "\n") {
		if strings.TrimSpace(line) == "## Summary" {
			return true
		}
	}
	return false
}

// firstHeading returns the first markdown heading of an entry, or its first non-empty line.
func firstHeading(body string) string {
	for _, line := range strings.Split(body, "\n") {
		t := strings.TrimSpace(line)
		if t == "" {
			continue
		}
		return strings.TrimSpace(strings.TrimLeft(t, "#"))
	}
	return ""
}
