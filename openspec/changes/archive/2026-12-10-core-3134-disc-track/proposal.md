## Why

Ticket: CORE-3134 in `queue:core:main` (assign-media design, NEW-AM10). A karaoke songbook is
addressed by label, disc and track ("SC8125-03"), but the bundle exposes the track only as the
parsed Index ordinal, and the label (`brand`) cannot be locked. An operator who fixes a mislabeled
song loses the fix to the next rescan, and no client can sort or edit the track as a field.

## What Changes

- The bundle declares a sortable text Media field `track`, labeled "Track" / "Piste". The parser
  fills it with the two-digit track ("03") whenever it fills the Index ordinal, so the field and
  the ordinal always agree. A CD holds at most 99 tracks, so the text sorts in disc order.
- `media.track` and `media.brand` join `LockableMediaFields`: an operator edit (written at the
  manual tier by core) outranks the file name on every rescan.
- `brand` becomes sortable, so brand, disc ID and track are all sortable keys.
- The bundle declares a "Disc order" Media sort (`disc-order`: brand, disc ID, track), landed under
  CORE-3812 once plugin-sdk v0.7.6 added `Bundle.MediaSorts`.

## Non-goals

- Renaming files. Beamfall never rewrites file names.

## Failure modes

- A song with no disc ID has no track field, as it has no Index ordinal.
- An older core ignores the lock list entries it does not know; the fields still parse.
- An operator edit to `media.track` is a manual-tier field value; core does not yet copy it into
  the operator ordinal (or an operator ordinal into `media.track`), so the two can differ after an
  edit. The Disc order sort reads the field, so the songbook follows the operator's value.

## Acceptance evidence

`go test ./...` in this repository: bundle tests for the lockable and sortable fields, and parser
tests that the track text mirrors the Index ordinal and sorts in disc order.

## Rollback

Revert the commit. Stored `track` values stay as inert plugin data.
