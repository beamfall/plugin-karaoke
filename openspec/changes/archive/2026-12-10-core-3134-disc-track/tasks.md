## 1. Bundle and parser

- [x] 1.1 Declare the sortable `track` text Media field with English and French labels.
- [x] 1.2 Make `brand` sortable; add `media.track` and `media.brand` to `LockableMediaFields`.
- [x] 1.3 Parse `track` as two digits wherever the Index ordinal is set.
- [x] 1.4 Test the declarations, the ordinal mirror and the disc-order text sort.
- [x] 1.5 Declare the `disc-order` Media sort (brand, disc ID, track) on plugin-sdk v0.7.6 (CORE-3812), labeled in English and French.

## 2. Close

- [x] 2.1 Run this repository's scoped checks (`go test ./...`, gofmt, golangci-lint).
- [x] 2.2 Archive this change after it lands.
