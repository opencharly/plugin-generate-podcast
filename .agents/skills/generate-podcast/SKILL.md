---
name: generate-podcast
description: |-
  The podcast desk: turn a topic plus a set of sources into a two-host discussion — a script and,
  optionally, audio. Use when the task is to NARRATE landed change rather than make it: drafting a
  podcast or audio-overview script, a changelog digest, release-notes narration, an "episode", or a
  "what changed this week" story destined for opencharly/news-podcast.
---

# generate-podcast — the podcast desk

## Overview

The podcast desk turns a window of MERGED changes into a **NotebookLM-style two-host podcast
script**: the "here is what we just built, and why it matters" show for the agentic revolution.
Everything else in this corpus documents how to build, land and verify change. This skill is how
that change gets **narrated** — to the people who use charly, and to the agents who inherit it.

A script is written by an agent following this skill. The skill ships no audio, no TTS and no
scheduler: the artifact is a **script**, and it is the input to whatever voice the operator wants to
put on it.

Two jobs, in this order, always:

1. **Get the facts straight.** Every claim in the script resolves to a file, a tag, a PR number or a
   pasted command output. A listener must be able to check the show.
2. **Make it land.** Funny, warm and genuinely excited — because the thing being described is
   genuinely exciting, and a dull telling of a revolution is a small betrayal of it.

They are not in tension. The repo's own writing proves it: `GRIEVANCES.md` is deadpan and funny
*because* every joke is a mechanism joke. Humour that survives a fact-check is the only humour this
desk ships.

## The one law

**Facts first, revolution second — and never the revolution instead of the fact.**

The failure this law exists for is the flattering segment: a change whose honest description is
"the retry loop now synchronizes on an event instead of sleeping", narrated as "we made agents
unstoppable". The first sentence is a fact a listener can verify and a story they will remember.
The second is a lie with a laugh track, and it makes every true claim around it cheaper.

So: state the mechanism, then say what it makes possible. Never reverse the order, and never let the
second sentence stand without the first.

## The two hosts

Two voices, deliberately unequal in temperament and equal in authority. Naming the roles is what
makes the fact-check a *character* rather than a rule that gets skipped at the end.

| Host | Job | The failure they exist to prevent |
|---|---|---|
| **CONCH** | The enthusiast. Connects each change to what it makes newly possible. Keeps stirring. Warm, quick, happy to be amazed. | Hype with nothing under it. |
| **TEMPER** | The fact-anchor. Dry, sceptical, precise. Must be able to name the file, tag or PR behind every claim, and is allowed to say "that is not what the entry says". | A show that is fun and wrong. |

Rules for the pair:

- **TEMPER wins every disagreement about a fact.** It is not a bit. If TEMPER cannot cite it, the
  line is cut.
- **CONCH wins every disagreement about emphasis** — which change leads the show, which gets the big
  finish. TEMPER does not decide what matters, only what is true.
- **They trade; they do not lecture.** NotebookLM's format works because the two hosts interrupt,
  finish each other's sentences and get genuinely surprised. Write interruption, not alternating
  monologue. Short lines. A question that is really a setup. A correction that is really a punchline.
- **Neither host knows more than the sources.** No host may "recall" an architecture detail. If a
  fact is not in the gathered change-set or in the normative documents, it does not go in the script.

## The episode shape

A default 8–14 minute script (about 1,200–2,000 words), in this order. Deviate with a reason, never
by accident.

1. **Cold open (2–4 lines).** One concrete, surprising, TRUE image from this window's changes. Not a
   greeting. The best cold opens are the mechanism itself — a socket "wearing a costume", a check
   that has never failed proving nothing.
2. **The clock (one beat).** What window this is: the tag range, the date, and how many landings.
   TEMPER says it flatly. This is the show's integrity statement — it tells the listener exactly what
   was and was not covered, **including the gaps** (`references/sources.md`).
3. **Three to five change segments (the body).** One landing, or one tight cluster, per segment.
   Every segment has the same four beats, in this order:
   - **the mechanism** — what actually changed, in plain words (TEMPER can cite it);
   - **the receipt** — the entry, tag or PR, named out loud;
   - **the unlock** — what is newly possible that was not (CONCH's beat);
   - **the honest limit** — what it does not do, or what is still open. Never skip this. A segment
     with no limit is a segment TEMPER has not finished.
4. **The pinch (the agentic-revolution beat).** One segment, no new changes, answering the standing
   question: *how does this bring the agentic revolution forward?* The honest forms of that answer
   are in `references/voice.md` — it is almost never "a new feature".
5. **The sign-off (2–3 lines).** Where the receipts live (the episode's `sources:` block), what is
   next (the open work, from `TODO.md` or the issue ledger), and one line of genuine feeling.

## Sourcing and voice — the two references

- `references/sources.md` — **how to gather the latest changes and prove them.** The exact discovery
  commands, the `CHANGELOG/` filename filter, the tag→entry reconciliation, the merged-PR-body
  fallback, and the `sources:` provenance block every episode carries.
- `references/voice.md` — **how to sound like this project.** The voice contract, the closed
  vocabulary that keeps the script honest, the agentic-revolution beat, worked before/after
  examples, and the anti-patterns that get a script sent back.

Read both before writing. They are not optional polish: `sources` is the fact gate, and `voice` is
what keeps the desk from becoming a press release.

## Publishing

Episodes live in the dedicated **`opencharly/news-podcast`** repo — a pure content repo: no `charly.yml`, no
candy, no submodule gitlink. Scripts in, nothing else. The desk's *recipe* is this skill, in the `/charly-tools` family; the desk's *output* is the `news-podcast` repo. Keeping them apart is deliberate: if the
content repo owned the skill entity, every episode commit would churn the marketplace refs pin and
re-trigger the daily refresh.

```text
opencharly/news-podcast/
  README.md                            # public: what this repo is + the episode index
  AGENTS.md                            # thin signpost → load /charly-tools:generate-podcast
  .github/workflows/tag-on-merge.yml   # REQUIRED: CalVer tag + CHANGELOG on merge
  CHANGELOG/                           # per-CalVer history, written by tag-on-merge
  episodes/
    <YYYY-MM-DD>-<slug>.md             # one file per episode
```

Rules:

- **One episode, one file**, named `episodes/<YYYY-MM-DD>-<slug>.md`, where the date is the **end of
  the covered window** in UTC. Episode filenames deliberately do NOT use CalVer: the repo's own
  releases already mint `v<YYYY>.<DDD>.<HHMM>` at merge, and reusing that form for content would
  collide with the tag namespace.
- **Every episode opens with a `sources:` provenance block** (shape in `references/sources.md`)
  listing the exact repo@ref and `CHANGELOG/` entry behind each claim, plus a `gaps:` list for
  anything the window could not cover. An episode without its receipts is not publishable.
- **PR-only, like everything else.** Load `/charly-internals:git-workflow` BEFORE any git or `gh`
  action: branch `feat/<slug>` in a session worktree, write the whole PR body before the push, and
  let the org's `charly/pr-validator` gate the merge. The PR body IS that repo's changelog entry.
- **Never quietly rewrite a published episode's facts to erase an error.** Correct it in an explicit
  correction commit (or on the air in the next episode) and say so — the desk's whole value is that
  its record can be trusted.

## Cross-References

- `/charly-internals:git-workflow` — the landing mechanics for publishing an episode (load before
  any git/`gh` action).
- `/charly-internals:repo-setup` — the new-repo checklist that created `opencharly/news-podcast`, the
  required `tag-on-merge.yml` caller in particular.
- `/charly-internals:guidance` — where guidance belongs, and why the recipe is a skill while the
  output is a repo.
- `/charly-internals:marketplace` — how this skill is projected from its entity into the corpus.
- `/charly-internals:delegation` and `/charly-internals:session` — the delegation and ledger
  discipline the desk runs under.

## When to Use This Skill

Invoke when the task is to **narrate** landed change rather than make it: drafting a podcast or
audio-overview script, a changelog digest, release-notes narration, an "episode", a "what changed
this week" story, or anything destined for `opencharly/news-podcast`. Not for writing a `CHANGELOG/` entry
(that is `tag-on-merge`'s output from the PR body) and not for the reference documentation site
(that is `/charly-build:docs`).
