# karaoke-disc-track Specification

## Purpose

Track on disc, brand and the Disc order sort that let an operator tidy a karaoke songbook (CORE-3134, assign-media NEW-AM10).

## Requirements

### Requirement: Track on disc is a lockable Media field

The bundle SHALL declare a sortable text Media field `track`, and the parser SHALL fill it with the
two-digit track number whenever it sets the Index ordinal, and never otherwise. `media.track`
SHALL be lockable, so an operator's edit survives every rescan.

#### Scenario: Track parsed from a disc-and-track file name

- **WHEN** the parser reads `SC8125-07 - Toto - Africa.mp3`
- **THEN** Index is 7 and the `track` field is `07`

#### Scenario: No disc, no track

- **WHEN** the parser reads `03 - Toto - Africa.mp3` outside a disc folder, with no album tag
- **THEN** Index is 0 and no `track` field is emitted

#### Scenario: Track text sorts in disc order

- **WHEN** tracks 1, 2 and 10 of one disc are sorted by their `track` text
- **THEN** they order 01, 02, 10

### Requirement: Brand is lockable and sortable

The bundle SHALL declare `brand` sortable and list `media.brand` in `LockableMediaFields`.

#### Scenario: Operator corrects a label

- **WHEN** an operator edits a song's brand
- **THEN** the field is lockable, so a rescan keeps the operator's value

### Requirement: Disc order sort

The bundle SHALL declare a Media sort `disc-order`, labeled "Disc order" / "Ordre des disques", whose
keys are `brand`, `disc-id` and `track` in that order, and the bundle SHALL pass `ValidateBundle`.

#### Scenario: Library sorted by Disc order

- **WHEN** a client sorts a karaoke library by `disc-order`
- **THEN** songs order by brand, then disc ID, then track
