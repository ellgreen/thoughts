# Design

Dated entries, newest last. Each names what informed it.

## 2026-10-21: the two-ink zine

**Concept.** Every retro comes off the press as a two-colour riso print. The
room's thoughts are ink on paper, and when thoughts get grouped they overlap
and the inks overprint.

**The one memorable element.** Overprint. Where grouped notes overlap, pink and
blue multiply into a third colour (screen on dark stock). It appears where
ideas meet and nowhere else, so it stays meaningful. The wordmark uses plain
misregistration (pink set a hair off the blue) rather than overprint, because
at display size the overlap swamped the letters.

**Why this one.** Three directions were prototyped as clickable boards: the
wall (sticky notes, masking tape, dot stickers), typed cards (index cards,
over-typed redactions) and this one. The zine was chosen as the boldest and
the least like any retro tool or template.

**Type.**
- Bagel Fat One for the wordmark, headings, stage names and big numbers.
- Familjen Grotesk (variable) for everything read or clicked.
- Both self-hosted through Fontsource; only Bagel's Latin subsets are loaded.

**Colour.** OKLCH tokens in `ui/src/index.css`. Contrast measured in sRGB.

| Token | Light | Dark | Role |
|---|---|---|---|
| paper | `oklch(0.972 0.004 250)` #f4f6f8 | `oklch(0.2 0.03 262)` #0e1624 | ground |
| ink | `oklch(0.36 0.14 262)` #0e3685 | `oklch(0.93 0.02 250)` #dee9f5 | text, lines, solid buttons |
| ink-soft | `oklch(0.45 0.1 262)` | `oklch(0.8 0.04 250)` | secondary text |
| blue | `oklch(0.55 0.15 255)` #2971c6 | `oklch(0.72 0.12 250)` | riso blue: wordmark, marks, large type only |
| pink | `oklch(0.7 0.24 355)` #ff46a6 | same | fluoro pink: marks, votes, focus ring; never text |
| pink-tint | `oklch(0.86 0.1 355)` | `oklch(0.42 0.13 355)` | note and panel fill |
| blue-tint | `oklch(0.85 0.06 250)` | `oklch(0.38 0.09 255)` | note and panel fill |
| alert | `oklch(0.93 0.06 355)` | `oklch(0.4 0.12 355)` | problems |

Measured ratios: ink on paper 10.3, ink-soft on paper 6.9, ink on either tint
6.9 to 7.1, blue on paper 4.5 (large text only); dark ink on dark paper 14.8,
dark ink on dark tints 7.4 to 8.2. The overprint of pink and blue is #291f81
on light stock, #ffc1f9 on dark.

**Shape and layout.** Square blocks of flat ink, 2.5px rules, no shadows.
Round only for stamps (votes) and keys. Phone first; columns stack.

**Logo.** Two overlapping speech bubbles, pink and blue, with the overprint
where they meet, next to the outlined wordmark. `docs/brand/` holds the
lockup, wordmark and mark for light and dark; until 2026-12-19 the favicon was this
mark.

**Tells avoided.** Inter or Space Grotesk as the voice, violet primary,
gradients and glow, glassmorphism, coloured side-stripe cards (v1's retro
list had them), pulsing presence dots (v1 had one), emoji as icons (v1's
favicon was 💭), one large radius on everything, identical card grids,
italic serif display, cream grounds.

**Sources.**
- Anthropic, "Improving frontend design through skills":
  https://claude.com/resources/articles/improving-frontend-design-through-skills
- impeccable.style anti-patterns: https://impeccable.style/anti-patterns
- "The AI purple problem": https://dev.to/jaainil/ai-purple-problem-make-your-ui-unmistakable-3ono
- Wikipedia, Signs of AI writing: https://en.wikipedia.org/wiki/Wikipedia:Signs_of_AI_writing
- UAL, how to make a two-colour risograph print:
  https://www.arts.ac.uk/partnerships/outreach/insights/how-to/techniques/how-totechniques-create-a-two-colour-risograph-print
- People of Print riso showcase (two-ink overprint work):
  https://peopleofprint.com/best-of/pop-member-showcase-21-riso-prints/
- Dot voting background: https://en.wikipedia.org/wiki/Dot-voting and
  https://guides.18f.gov/methods/discover/dot-voting

## 2026-11-12: the calm board

The zine stays; there is less chrome around it. Worked through in
`ui-plan.md`, measured against the board as it was: four stacked header
rows, a text button on every note and group, display type on a dozen kinds
of heading.

**Bar and dock.** Chrome is one bar at the top and one dock at the bottom.
The bar holds what the room shares: the retro's title, the stages with the
next one as the single solid button, the timer, who is here and the retro
menu. The dock holds what is yours: whether you are done, the votes you
have left, and whatever the stage adds (moving a note, one at a time,
follow the room). Everything between them is thoughts.

**The line token.** `--color-line` is ink at 18%, for hairlines between
rows and under column titles. The 2.5px ink rule is kept for the bar's
edge, focused inputs, outline buttons and sheets. Lists separate with
space and a `line` hairline rather than tinted rows.

**Type budget.** Bagel Fat One is for the wordmark, one title per screen,
column titles, numerals (rank and timer) and sheet titles. Group titles,
team names, initials and labels are Familjen Grotesk bold.

**The pink offset.** A solid button's hover is a 3px pink block offset
down and to the right, and pressing moves the button onto it. It is a
misregistered second ink, a hard edge with no blur, not a shadow; a picked
up note gets the same block. Retro titles in lists do the same with their
letters.

**Motion.** Motion explains a change someone else made and never delays
input. Notes and piles glide to where a frame puts them; new notes print
in from the top; at the reveal the halftone dots develop into flat ink;
a band carries the new stage name across under the bar; votes land as
stamps. Everything goes through `motion/react` under `reducedMotion="user"`,
and a board over 120 notes swaps without moving.

**Desktop only.** Thoughts is used on a laptop in a meeting. Phones are out
of scope: the "phone first" line in the first entry no longer holds.
Narrow windows only have to not break.

Informed by: the measurements in `ui-plan.md`, print vocabulary (registration,
halftone, rubber stamps, the roller pass) and how the board read with four
people at once in the seeded retros.

## 2026-12-19: the mark as a sticker

The two bubbles are now soft, puffy objects modelled and rendered in Blender,
with the overprint still where they meet, inside a chunky ink outline over a
hard offset block, the same misregistered second ink the solid buttons use.
Light is the paper tile with an ink outline; dark is a riso-ink tile.

`docs/brand/3d/` holds the scripts and the full 1440px tiles:

- `mark.py` renders the bubbles (`blender -b -P mark.py -- light|dark out.png 1440`)
- `sticker.py` adds the outline, the offset and the ground
  (`-- render.png tile.png F4F6F8 0E3685` light, `0E3685 0E1624` dark)
- `icons.py` cuts the favicons, the touch icon and the bar's mark from the tiles

The favicon SVG carries both tiles and follows the system theme; the board
bar's mark is picked by the `--mark` token, so it follows the theme switch.

Informed by: an earlier pass as flat cut slabs of ink read as too cold, and
how each ground held up at 16 and 32px.

## 2026-12-20: the wordmark as a sticker, and no tile in the app

The wordmark is rendered the same way: blue puffy letters over the pink ones,
misregistered as in the flat wordmark, inside the same outline and offset
block. In the app and the README, the mark and wordmark have no ground, so
they sit on whatever paper the page has; only the favicons keep the tile.
On dark stock the outline is riso blue and the offset is near black.

- `wordmark.py` renders the letters from the outlines in `wordmark.svg`
  (`-- light ../wordmark.svg out.png 2400`, `-- dark ../wordmark-dark.svg ...`)
- `sticker.py` with `none` as the ground leaves it transparent
  (`-- render.png out.png none 0E3685` light, `none 0E3685 060A12` dark)
- `icons.py` (`-- . ../../../ui ..`) cuts the favicons from the tiles, and the
  app's mark and wordmark and the README lockup (`docs/brand/logo*.png`) from
  `mark-cut*.png` and `wordmark*.png`

The flat SVGs in `docs/brand/` are the source outlines and stay for print.

## 2026-12-22: the ink wash

The boards read as jarring: saturated pink slabs a column wide, square
corners, navy outlines around everything. The two inks and the overprint stay;
everything around them gets quieter. This replaces the colour table, "square
blocks, no shadows" and the pink offset in the earlier entries.

**Colour.** Notes are a wash of each ink rather than a flat block of it, so the
overlap is a soft lilac. Full-strength pink is for votes and who's done.
Ink is a softer navy, focus rings and the timer line are blue, and dark stock
is closer to neutral. Panels and fields sit on `surface`, a step lighter than
`paper`; `edge` outlines controls (3:1 or better on paper and surface) and
`line` stays for hairlines. All text pairs measure 4.7:1 or better.

**Shape.** Three radii by size: `control` 8px, `note` 10px, `panel` 14px. Only
things that float (dock, menus, sheets, a picked up note) have a shadow, and
there is one, `shadow-float`.

**Type.** Bagel Fat One is for the wordmark, page and sheet titles, the retro's
name, ranks and the timer. Column titles and retro lists are Familjen Grotesk.

**One solid button.** The current stage is a tint, so the next step is the only
solid thing in the bar.

**Motion.** Springs are slower and close to critically damped, and new notes
settle in from 94% rather than wiping down. Their text is never faded, so it
meets contrast from the first frame.

Informed by: screenshots of a seeded retro at every stage, before and after.

## 2026-12-23: opening a retro, and a favicon without a tile

**Opening.** The title no longer travels from the list into the bar. The list
and the bar set it in different faces, so it crossed over as two ghosts, and
the header left before the page did. Now the list stays until the retro is
ready, its bar comes first with the title in place, and the board follows whole.

**Favicon.** It is cut from the transparent sticker, like the mark in the app.
The tile read as a box in the tab strip. The touch icon keeps its tile, because
iOS paints transparent icons black.

**Mark.** `mark.py` draws the bubbles from 160 points rather than 40, so the edge
of the overprint is a curve and not a run of short straight lines.

Informed by: a frame-by-frame recording of opening a retro, and both icons at
16 and 32px on light and dark tabs.

## 2026-12-23: the bubbles are the o

The puffy blue wordmark, with its outline and offset block, was the loudest
thing left after the ink wash. It is now set in plain ink like the page titles,
and the "o" is the two bubbles, without their outline. This replaces the
wordmark in the 2026-12-20 entry.

The bubbles never sit beside the wordmark, which already has them. On their own
they are the favicon and the board bar's mark, where they keep the outline.

- `ui/src/assets/letters.svg` is "th ughts" in Bagel Fat One, with the gap
- `docs/brand/3d/bubbles.png` and `bubbles-dark.png` are `mark.py`'s renders
  before `sticker.py`; `icons.py` (`-- . ../../../ui`) cuts the "o" from them
- `docs/brand/logo.html` and `preview.html` become the README logo and the link
  preview through `ui/e2e/screenshots.spec.ts`

Informed by: the bubbles flat and puffy, at three sizes, with and without the
outline, at 26px and up on both stocks.
