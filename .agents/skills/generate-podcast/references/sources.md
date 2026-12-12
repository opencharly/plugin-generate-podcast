# Sources — gathering the latest changes, and proving them

Companion reference for `/charly-tools:generate-podcast`. This is the fact gate. The desk never narrates
from memory, from a title, or from a PR description. It narrates from the record, and it carries the
record into the episode.

Run these commands; do not recall them. Every volatile value — a count, a tag name, a path — is
DISCOVERED at run time and never baked into the script's prose.

## 0. The window

A window is a UTC time range, `<start>..<end>` (`2026-12-01T00:00Z..2026-12-04T09:00Z`), so one
window spans every repo. Its START is the END of the newest episode's `window:` in
`opencharly/news-podcast` (with no earlier episode, the operator names it); its END is the moment
you start gathering. The episode's filename date is the end's date; `recorded:` is the day the
script is written.

```bash
gh api repos/opencharly/news-podcast/contents/episodes --jq '[.[].name] | sort | last'
gh api repos/opencharly/news-podcast/contents/episodes/<file> --jq .content | base64 -d | grep -m1 '^window:'
```

## Where the changes are

### 1. Squash commits on the default branch — the primary source

History is each repo's `git log`: every merged PR is ONE squash commit on the default branch, and
its message is the PR's title and body. So the commit carries the evidence: the body's
`## Verification` pasted commands and its `## Rulebook compliance` lines (a description written
before HOP's pull request template calls the first `## How tested`, or the refresh bot's
`## How C11-tested — …`).

Find the repos with landings first (the search below), then read each in a fresh clone
(`gh repo clone opencharly/<repo> -- --filter=blob:none`, which fetches every tag):

```bash
# the landings in one repo inside the window, newest first (UTC)
git log --first-parent --since='<start>' --until='<end>' --format='%H %cI %s' origin/main
# one landing's full record: title and body
git log -1 --format='%B' <sha>
```

The `merge-window` resolver does this walk for you across every top-level checkout of an umbrella (`generate-podcast resolve --root <umbrella> --cutoff <YYYY.DDD>`): it reads each repo's `vYYYY.DDD.HHMM` tags from the cutoff on, takes each tagged commit's message as the record, and for a merge squashed before the PR body became the message recovers the body from the PR its subject names (`… (#N)`); a merge with neither is a gap.

Which repos had landings — ask GitHub across the org:

```bash
gh search prs --owner opencharly --merged --merged-at '<start>..<end>' --limit 100 \
  --json repository,number,title,closedAt
```

### 2. Tags — the clock

The tag `v<YYYY>.<DDD>.<HHMM>` marks the merge commit, minted by the org's `tag-on-merge` workflow.
It is how the desk dates a window.

```bash
git for-each-ref --sort=-creatordate --count=20 \
  --format='%(refname:short) %(creatordate:iso8601) %(objectname:short)' refs/tags
```

CalVer is UTC: year, a zero-padded 3-digit day-of-year, hour, minute — taken from the merge commit's
committer date. Two exceptions name a DIFFERENT scheme; never present them as the standard form:

- `sdk`, `spec` and `plugin-gh` tag as Go modules: `v0.<YYYYDDD>.<HHMM>` with leading zeros stripped.
- A `plugin-*` repo outside that list ALSO gets a subdirectory module tag
  `candy/<repo>/v0.<YYYYDDD>.<HHMM>`.

### 3. Reconcile commits against tags — and report the gap

**A landing does not imply a tag.** Tagging runs after the merge and can lag or fail, so check each
commit in the window:

```bash
for c in $(git log --first-parent --since='<start>' --until='<end>' --format='%H' origin/main); do
  t=$(git tag --points-at "$c" | grep -m1 -E '^v[0-9]{4}\.')
  [ -n "$t" ] || echo "GAP: $c has no CalVer tag"
done
```

A merge whose PR cannot be found is a gap too (`gh pr list --repo opencharly/<repo> --search <sha> --state merged`). A gap
is **material**, not noise: a landing happened that the record does not fully name. Put it in the
episode's `gaps:` block and have TEMPER say it in the clock beat. Never invent a segment to fill it.

### 4. The merged PR — the timestamp and the thread

```bash
gh pr list --repo opencharly/<repo> --state merged --limit 20 \
  --json number,title,mergedAt,mergeCommit,url
gh pr view <n> --repo opencharly/<repo> --json title,body,mergedAt,mergeCommit,url,comments
```

This is the source of `mergedAt` and of the review thread (the validator's verdicts and the
author's answers), which the squash commit does not carry.

### 5. Landing evidence inside the body — the richest material

The body's `## Rulebook compliance` list is a per-rule account of what the change did, already
written as *what was proven*. It is the best raw material for the "how does this advance the agentic
revolution" beat, because the autonomy protocol is not aspiration — it is these rules (the umbrella
`AGENTS.md`, C0–C12).

| Rule | For the microphone, in one line |
|---|---|
| **C1** | Every anomaly gets a root-cause analysis **before** any remediation, then is fixed or filed. |
| **C4** | One canonical implementation per behaviour; the second copy is extracted and the copies deleted. |
| **C5** | No sleeps, no blind retries, no suppressions, no fallback branches that hide a race. |
| **C8** | Prove behaviour, not compilation — a test that cannot fail is not a test. |
| **C11** | Prove the final committed tree on a FRESH disposable target; no change class is exempt. |

`## Verification` (in a description written before HOP's template, `## How tested`, or the
refresh bot's `## How C11-tested — …`) holds pasted commands with real output and exit codes.
Quote from it — that is the difference between "we tested this" and showing the receipt.

### 6. Corroborating surfaces

| Surface | What it adds |
|---|---|
| `.check/<bed>/<calver>/summary.yml` | the recorded result of a disposable bed run |
| `marketplace/candy/charly-marketplace/charly.yml` | the refs pin list — a diff here is a consumer-side change even when no code changed |
| `marketplace/DISPATCHER.md` | generated trigger→skill rows; a new row is a new routing capability |
| the org's open issues (`gh search issues --owner opencharly --state open`) | what is still open and who claims it — the "what is next" beat |
| `opencharly/.github` `.github/workflows/tag-on-merge.yml` | cite this when explaining *how* a merge came to be tagged |

## The `sources:` block every episode carries

Front matter, immediately after the H1. This is the show's receipts, and it is not optional.

```yaml
---
episode: the-ratchet-turns
window: 2026-10-06T22:17Z..2026-10-08T10:28Z
recorded: 2026-10-08
runtime: ~11 min read-aloud
sources:
  - repo: opencharly/charly
    ref: v2026.281.0938
    pr: 1234
  - repo: opencharly/marketplace
    ref: 3f2c…(full 40-character SHA)
    pr: none — untagged merge, PR not found (see gaps)
gaps:
  - opencharly/marketplace 3f2c…(full SHA) has no CalVer tag and no recoverable PR
---
```

Rules for the block:

- **One `sources:` entry per claim-bearing ref.** `pr:` names the PR, or states `none` with the
  reason. `ref:` is a tag or a full commit SHA — never `main`.
- **`gaps:` is mandatory whenever the window is incomplete**, and every gap counts in the clock's
  landing number, marked unproven. An empty `gaps:` list is itself a claim, and it has to be true.
- **A number that is not derivable from a listed source does not ship.** Counts, percentages and
  "for the first time" claims all need a source line, or they get cut.

## Anti-patterns

- **Narrating from a PR title.** A title is a summary of the summary. It is not evidence.
- **Assuming `merge ⇒ tag`.** Reconcile, then report the gap.
- **Citing a moving ref.** `main` is not a source. Pin a tag or a SHA.
- **Baking a volatile fact into the script's own prose.** A count is true today and wrong next
  week. Read it at run time, or attribute it to its date.
- **Quoting a truncated README org-map cell as a full sentence.** Several cells end mid-word.
