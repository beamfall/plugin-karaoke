## Why

Ticket: CORE-3812 in `queue:core:main` (assign-media design). A KJ's printed songbook lists a
label's discs, then each disc's tracks. CORE-3134 made brand, disc ID and track sortable Media
fields, but a client could sort by only one of them at a time. plugin-sdk v0.6.0 adds a declared
multi-field Media sort (`Bundle.MediaSorts`), and core library browse applies it.

## What Changes

- The bundle declares one Media sort, `disc`, labeled "Disc order" / "Ordre des disques", over
  `brand`, `disc-id` and `track`, in that order.
- go.mod repins plugin-sdk to v0.6.0 once that release is tagged. Until then the branch builds
  only against a local SDK worktree through a scratch go.work, which is never committed.

## Non-goals

- The songbook UI that offers Disc order (CORE-3136).
