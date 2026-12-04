---
name: generate-podcast
description: |-
  The podcast desk: turn a topic plus a set of sources into a two-host discussion — a script and,
  optionally, audio. Use when the task is to NARRATE landed change rather than make it: drafting a
  podcast or audio-overview script, a changelog digest, release-notes narration, an "episode", or a
  "what changed this week" story destined for opencharly/news-podcast.
---

# generate-podcast — narrating a window of merged change as a two-host episode

## When to load

Load when the task is to narrate landed change — an episode, an audio-overview script, a "what
changed this week" story for `opencharly/news-podcast` — not to make the change. The artifact is a
**script**: this skill ships no audio, no TTS and no scheduler. Not for the reference
documentation site (`/charly-build:docs`).

## Rules that never bend

1. **Facts first, revolution second — never the revolution instead of the fact.** State the
   mechanism, then what it makes possible; the second sentence never stands without the first.
   "The retry loop now synchronizes on an event instead of sleeping" is a story a listener can
   check; "we made agents unstoppable" in its place is a lie with a laugh track.
2. **Every claim resolves to a file, a tag, a PR number or a pasted command output.** No host
   "recalls" a detail: what is not in the gathered sources or the normative documents is not in
   the script.
3. **TEMPER wins every disagreement about a fact; a line TEMPER cannot cite is cut.** It is not a
   bit.
4. **CONCH wins every disagreement about emphasis** — which change leads, which gets the big
   finish. TEMPER decides only what is true.
5. **Every change segment ends with its honest limit.** A segment with no limit is a segment
   TEMPER has not finished.
6. **Every episode opens with its `sources:` block, `gaps:` included.** An episode without its
   receipts is not publishable.
7. **One episode, one file: `episodes/<YYYY-MM-DD>-<slug>.md`**, the date being the END of the
   covered window in UTC — never a CalVer, which would collide with the repo's own merge tags.
8. **Never quietly rewrite a published episode's facts.** Correct them in an explicit correction
   commit, or on the air in the next episode, and say so: the desk's value is a record that can be
   trusted.

## The procedure

1. **Gather and prove the window.** Follow `references/sources.md`: discover the landings in the
   window, reconcile each with its tag, and write the `sources:` block (repo@ref per claim, plus
   `gaps:` for what the window could not cover).
2. **Take the voice.** Read `references/voice.md` before writing a line: the voice contract, the
   closed vocabulary, the agentic-revolution beat, and the anti-patterns that send a script back.
   Humour that survives a fact-check is the only humour this desk ships.
3. **Cast the two hosts** — unequal in temperament, equal in authority:

   | Host | Job | The failure they exist to prevent |
   |---|---|---|
   | **CONCH** | The enthusiast. Connects each change to what it makes newly possible. Warm, quick, happy to be amazed. | Hype with nothing under it. |
   | **TEMPER** | The fact-anchor. Dry, sceptical, precise. Names the file, tag or PR behind every claim; may say "that is not what the entry says". | A show that is fun and wrong. |

   They trade, they do not lecture: interruption, finished sentences, real surprise. Short lines;
   a question that is really a setup; a correction that is really a punchline:

   > **CONCH:** So the retry loop finally got patient?
   > **TEMPER:** The opposite. It stopped sleeping — it waits on the event now.
4. **Write the episode in this shape** — about 8–14 minutes (1,200–2,000 words); deviate with a
   reason, never by accident:
   1. **Cold open (2–4 lines)** — one concrete, surprising, TRUE image from the window's changes.
      Not a greeting; the best cold open is the mechanism itself.
   2. **The clock (one beat)** — TEMPER, flatly: the tag range, the date, how many landings, and
      the gaps. This is the show's integrity statement.
   3. **Three to five change segments** — one landing, or one tight cluster, each in four beats:
      **the mechanism** (TEMPER can cite it) → **the receipt** (the tag or PR, named out loud) →
      **the unlock** (CONCH's beat) → **the honest limit**.
   4. **The pinch** — one segment, no new changes: *how does this bring the agentic revolution
      forward?* Its honest forms are in `references/voice.md`; it is almost never "a new feature".
   5. **The sign-off (2–3 lines)** — where the receipts live (the `sources:` block), what is next
      (the open work, from the issue ledger), and one line of genuine feeling.
5. **Fact-check as TEMPER.** Walk every line against the `sources:` block; cut what has no
   receipt, and add the limit any segment lacks.
6. **Publish to `opencharly/news-podcast`**, a pure content repo — no `charly.yml`, no candy, no
   gitlink; the recipe stays here so an episode commit never churns the marketplace:

   ```text
   opencharly/news-podcast/
     README.md                            # public: what this repo is + the episode index
     AGENTS.md                            # thin signpost → load /charly-tools:generate-podcast
     .github/workflows/tag-on-merge.yml   # REQUIRED: the CalVer tag at every merge commit
     episodes/<YYYY-MM-DD>-<slug>.md      # one file per episode
   ```

   PR-only, like every repo: load `/charly-internals:git-workflow` BEFORE any git or `gh` action
   (a `feat/<slug>` branch in a session worktree, the whole body before the push, the org
   `charly/pr-validator` gate). The PR body becomes the squash commit that records the episode.

## When it goes wrong

| Symptom | Cause | The ONE action |
|---|---|---|
| A segment sounds bigger than its entry ("unstoppable agents") | the unlock replaced the mechanism | rewrite it mechanism-first; cut the line if TEMPER cannot cite it |
| A host states a detail no source carries | a host "recalled" it | cut the line |
| The script reads as alternating monologues | the hosts lecture instead of trading | rewrite as interruption: short lines, a question that is really a setup, a correction that is really a punchline |
| A segment ends on the unlock | the honest limit was skipped | add what it does not do, or what is still open |
| A landing in the window cannot be proven | no tag, or no reachable record | list it under `gaps:`; it stays out of the script |
| A published episode carries a wrong fact | it shipped before the fact-check caught it | an explicit correction commit, or a correction on the air, said out loud |

## References

- `references/sources.md` — step 1: the discovery commands, the tag reconciliation and the
  `sources:` provenance block every episode carries.
- `references/voice.md` — step 2: the voice contract, the closed vocabulary, worked
  before/after examples and the anti-patterns.
