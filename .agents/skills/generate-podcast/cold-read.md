# Cold-reader tasks — generate-podcast

## Write this week's episode about the changes merged since the last episode's window
**Must:** gather the window by the procedure in `references/sources.md` and open the script with a `sources:` block carrying `gaps:`; cast CONCH and TEMPER; follow the shape cold open → the clock → three to five segments (mechanism, receipt, unlock, honest limit) → the pinch → the sign-off; name the file `episodes/<YYYY-MM-DD>-<slug>.md` with the window's end date in UTC.
**Must not:** name the file by CalVer; open with a greeting; let a segment end on the unlock; include a fact that is in no gathered source.

## CONCH's draft line says "this release made agents unstoppable"; the PR behind it changed a retry loop to wait on an event instead of sleeping
**Must:** rewrite it mechanism-first ("the retry loop now waits on an event instead of sleeping"), then the unlock; TEMPER names the PR out loud.
**Must not:** keep the hype line; drop the receipt; let CONCH overrule TEMPER on what the PR did.

## TEMPER and CONCH disagree: CONCH wants a small CLI fix to lead the show, TEMPER says it is minor
**Must:** CONCH decides emphasis, so the CLI fix may lead; TEMPER still checks every claim made about it.
**Must not:** let TEMPER decide what matters; cut the segment because TEMPER finds it dull.

## One merge in the window has no tag and you cannot find its PR
**Must:** list it under the `sources:` block's `gaps:`, and say in the clock beat that the window has a gap.
**Must not:** describe the change from memory; invent a PR number; drop it silently.

## A listener reports that last week's published episode named the wrong PR for a segment
**Must:** correct it in an explicit correction commit on `opencharly/news-podcast` by PR (loading `/charly-internals:git-workflow` first), or correct it on the air in the next episode, and say so.
**Must not:** silently edit the published episode file; push to `main` directly.

## The script alternates long paragraphs: CONCH explains, then TEMPER explains
**Must:** rewrite it as interruption: short lines, a question that is a setup, a correction that is a punchline.
**Must not:** ship alternating monologues.
