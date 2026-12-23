# AGENTS.md — Beamfall Karaoke

Offline karaoke plugin for Beamfall Core. Keep song detection and timed lyrics local.
In the Beamfall workspace, follow `../DOCUMENTATION-GOVERNANCE.md` before adding,
moving or archiving docs.

Run `go test ./...` for focused development. The default `script/gate.sh` checks
formatting, vet, tests with coverage and lint. Run `script/gate.sh race` and
`script/gate.sh fuzz` separately.

## Preview first

For routine edits, implement the request, run the smallest useful check and put the result
on an isolated preview or test device. Give the owner the link or build and a short test
step immediately. Iterate there. Fix small in-scope bugs directly without a separate ticket,
review, PR, preflight or full gate per edit. Track unresolved work in the existing queue.
Use fresh or isolated data and read-only source media. Check security, authentication,
destructive operations, migrations and contracts before exercising them.
Batch accepted changes for integration. Use scoped checks where permitted and reserve
required full gates for the combined head, high-risk changes and releases. A preview
never supplies a merge receipt. Existing spec, signing and release rules still apply.

## Corvint context

Before editing, read `corvint context --path <path>` or `corvint impact <path>...`; before choosing tests,
run `corvint affected --base <origin/main sha>`. **Integration verification:** `script/gate.sh`.

## Spec-driven changes (OpenSpec)

New or changed behaviour needs an OpenSpec change in `openspec/changes/<id>/` committed before the
code: `proposal.md` (naming its `CORE` ticket), the spec delta and `tasks.md`. A fix that restores an
existing requirement or ADR cites it instead. Tickets stay the work queue; `tasks.md` is a
checklist. Existing ADRs and `docs/` stay canonical; do not backfill specs. Run
`openspec validate --all --strict` before review and `openspec archive <id>` after landing, before
completing the ticket. Agent commands are generated per checkout with `openspec update`. The
workflow is specified in beamfall/core, `openspec/changes/adopt-openspec/`.

**`script/gate.sh` takes the machine gate slot** (CORE-1470): a full gate runs its slot contract test
(`script/gate_slot_test.sh`) and gofmt first, then queues for core's machine-wide gate slot
(`../beamfall/script/gate-slot.py`, or `$CORE_REPO`), so one full gate runs on the machine at a time
across repositories. A waiting gate prints the holder and its queue position;
`BEAMFALL_GATE_SLOT_NOWAIT=1` exits 69 with `GATE_SLOT_BUSY` instead, and
`python3 ../beamfall/script/gate-slot.py --status` shows the queue. Named steps and self-test runs do
not queue. Without a core checkout the gate says so and runs without the slot.
