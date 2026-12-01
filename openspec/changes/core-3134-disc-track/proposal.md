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

## Non-goals

- A declared "Disc order" sort (brand, disc ID, track). Neither plugin-sdk nor core can express a
  multi-field sort yet; CORE-3812 adds the vocabulary and core support, then this bundle declares it.
- Renaming files. Beamfall never rewrites file names.

## Failure modes

- A song with no disc ID has no track field, as it has no Index ordinal.
- An older core ignores the lock list entries it does not know; the fields still parse.

## Acceptance evidence

`go test ./...` in this repository: bundle tests for the lockable and sortable fields, and parser
tests that the track text mirrors the Index ordinal and sorts in disc order.

## Rollback

Revert the commit. Stored `track` values stay as inert plugin data.
