# Sources — gathering the latest changes, and proving them

Companion reference for `/charly-tools:generate-podcast`. This is the fact gate. The desk never narrates
from memory, from a title, or from a PR description. It narrates from the record, and it carries the
record into the episode.

Run these commands; do not recall them. Every volatile value — a count, a tag name, a path — is
DISCOVERED at run time and never baked into the script's prose.

## Where the changes are

### 1. `CHANGELOG/` entries — the primary source

Every repo keeps its own `CHANGELOG/`: history is repo-scoped, never centralized. One file per
release, `<YYYY.DDD.HHMM>.md`, written at merge by the org's `tag-on-merge` workflow **from the PR
body**. So the entry IS the PR body, and it carries the evidence: `## How tested` pasted commands
and the R0–R10 compliance lines.

```bash
# the newest entries in one repo, newest first
# (CalVer sorts lexicographically = chronologically)
ls -1 CHANGELOG/ | grep -E '^[0-9]{4}\.[0-9]{3}\.[0-9]{4}\.md$' | sort -r | head -20
```

**Filter the filename.** The directory also holds non-release files — `README.md`, and in some repos
historical notes such as `DOC-VERIFICATION.md` and `PLAN-mise.md` (marked `> **HISTORICAL**`). The
regex above is the filter. `ls CHANGELOG/` piped straight into a loop will narrate a README.

To find where the recent activity actually is, walk the top-level checkouts:

```bash
# newest CHANGELOG entry per repo, across every top-level checkout
for d in */; do
  f=$(ls -1 "$d"CHANGELOG/ 2>/dev/null | grep -E '^[0-9]{4}\.[0-9]{3}\.[0-9]{4}\.md$' | sort -r | head -1)
  [ -n "$f" ] && echo "$f  ${d%/}"
done | sort -r | head -30
```

### 2. Tags — the clock

The tag `v<YYYY>.<DDD>.<HHMM>` marks the MERGE, minted by `tag-on-merge` at the merge commit. It is
how the desk dates a window.

```bash
git for-each-ref --sort=-creatordate \
  --format='%(refname:short) %(creatordate:iso8601)' refs/tags | head -20
```

CalVer is UTC: year, a zero-padded 3-digit day-of-year, hour, minute — taken from the merge commit's
committer date. Two exceptions name a DIFFERENT scheme; never present them as the standard form:

- `sdk`, `spec` and `plugin-gh` tag as Go modules: `v0.<YYYYDDD>.<HHMM>` with leading zeros stripped.
- A `plugin-*` repo outside that list ALSO gets a subdirectory module tag
  `candy/<repo>/v0.<YYYYDDD>.<HHMM>`.

### 3. Reconcile tags against entries — and report the gap

**A tag does NOT imply a `CHANGELOG/` file.** The workflow skips an empty PR body and only warns on a
failed write, so both behaviours are consistent with a tag whose entry is missing. Measured on the
umbrella: 321 tags against 320 CalVer files, with the two newest tags carrying no entry.

```bash
# tags with no matching entry — the honest gap list
for t in $(git tag --sort=-v:refname | head -20); do
  calver="${t#v}"
  [ -f "CHANGELOG/${calver}.md" ] || echo "GAP: $t has no CHANGELOG/${calver}.md"
done
```

A gap is **material**, not noise: a landing happened that the record does not narrate. Put it in the
episode's `gaps:` block and have TEMPER say it out loud. Never invent a segment to fill it.

### 4. Merged PR bodies — the fallback, and the timestamp source

Because the PR body IS the changelog, `gh` recovers what the file does not:

```bash
gh pr list --repo opencharly/<repo> --state merged --limit 20 \
  --json number,title,mergedAt,mergeCommit,url
gh pr view <n> --repo opencharly/<repo> --json title,body,mergedAt,mergeCommit,url
```

This is the only source that gives `mergedAt`, and the only one that can recover a tag-without-entry
landing.

### 5. Landing evidence inside the entries — the richest material

An entry's `## Rulebook compliance` list is a per-rule account of what the change did, already
written as *what was proven*. It is the best raw material for the "how does this advance the agentic
revolution" beat, because the autonomy protocol is not aspiration — it is these rules.

| Rule | For the microphone, in one line |
|---|---|
| **R1** | Every anomaly gets a root-cause analysis **before** any remediation — never "pre-existing", "out of scope" or "follow-up PR". |
| **R3** | One canonical implementation per behaviour; the second copy is extracted and the copies deleted in the same cutover. |
| **R4** | No sleeps, no blind retries, no suppressions, no fallback branches that hide a race. |
| **R7** | Prove behaviour, not compilation — a test that cannot fail is not a test. |
| **R8** | Validate emitted artifacts at the boundary where they are actually emitted. |
| **R10** | Prove the final committed tree on a FRESH disposable target; there is no change-class exemption. |

`## How tested` holds pasted commands with real output and exit codes. Quote from it — that is the
difference between "we tested this" and showing the receipt.

### 6. Corroborating surfaces

| Surface | What it adds |
|---|---|
| `.check/<bed>/<calver>/summary.yml` | the recorded result of a disposable bed run |
| `marketplace/candy/charly-marketplace/charly.yml` | the refs pin list — a diff here is a consumer-side change even when no code changed |
| `marketplace/DISPATCHER.md` | generated trigger→skill rows; a new row is a new routing capability |
| `TODO.md` | what is still open, in producer-first order — the "what is next" beat |
| `plan/issue-ledger-*.md`, `plan/progress/` | who is doing what right now, and what is blocked |
| `dotgithub/.github/workflows/tag-on-merge.yml` | cite this when explaining *how* a change came to be recorded |

## The `sources:` block every episode carries

Front matter, immediately after the H1. This is the show's receipts, and it is not optional.

```yaml
---
episode: the-ratchet-turns
window: v2026.279.2217..v2026.281.1028
recorded: 2026-10-08
runtime: ~11 min read-aloud
sources:
  - repo: opencharly/charly
    ref: v2026.281.0938
    entry: CHANGELOG/2026.281.0938.md
  - repo: opencharly/marketplace
    ref: v2026.280.2135
    entry: none — tag without a CHANGELOG entry (see gaps)
gaps:
  - v2026.280.2135 and v2026.280.1735 are tags with no CHANGELOG file
---
```

Rules for the block:

- **One `sources:` entry per claim-bearing ref.** `entry:` names the file, or states `none` with the
  reason. `ref:` is a tag or a full commit SHA — never `main`.
- **`gaps:` is mandatory whenever the window is incomplete.** An empty `gaps:` list is itself a
  claim, and it has to be true.
- **A number that is not derivable from a listed source does not ship.** Counts, percentages and
  "for the first time" claims all need a source line, or they get cut.

## Anti-patterns

- **Narrating from a PR title.** A title is a summary of the summary. It is not evidence.
- **`ls CHANGELOG/` unfiltered.** `README.md` is not a release.
- **Assuming `tag ⇒ entry`.** Reconcile, then report the gap.
- **Citing a moving ref.** `main` is not a source. Pin a tag or a SHA.
- **Baking a volatile fact into the script's own prose.** "425 submodules" is true today and wrong
  next week. Read it at run time, or attribute it to its date.
- **Quoting a truncated README org-map cell as a full sentence.** Several cells end mid-word.
