## ADDED Requirements

### Requirement: Disc order is a declared Media sort

The bundle SHALL declare a Media sort named `disc`, labeled "Disc order" in English and French,
whose keys are `brand`, `disc-id` and `track` in that order, so a host lists a label's discs and
then each disc's tracks.

#### Scenario: Library sorted by Disc order

- **WHEN** a host sorts songs from discs CB10045, SC8125 (tracks 01 and 03), SC9001 and SF001, and
  a song with no disc, by the `disc` sort
- **THEN** they list Chartbuster, then SC8125-01, SC8125-03, SC9001-01, then Sunfly, and the song
  with no disc last
