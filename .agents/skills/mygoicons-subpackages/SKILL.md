---
name: mygoicons-subpackages
description: Design, generation, and verification rules for optional zero-overhead subpackages (such as catalog/lucidemeta and catalog/lucidesvg) in mygoicons. Use when adding or updating optional icon metadata, raw SVG, or index subpackages, modifying internal/maint catalog generation, or validating a release.
---

# Optional Subpackages in mygoicons

## 1. Zero-Intrusion Isolation Boundary
- Do not add fields to `catalog.Icon` or `catalog.Collection` (`catalog/catalog.go`); `catalog/catalog_gen.go` emits positional struct literals (`{Name, ID, AliasOf, func}`).
- Optional subpackages (`catalog/lucidemeta`, `catalog/lucidesvg`, sharing `catalog/internal/lucideindex`) must never import `lucide`, `twemoji`, `catalog`, or `github.com/egoist/mygo/ui`. Verify with:
  ```sh
  go list -deps ./catalog/lucidemeta ./catalog/lucidesvg
  ```
- Single-icon (`lucide.Search()`) and plain `catalog` (`catalog.Lucide()`) consumers must stay at 0-byte overhead on `darwin/arm64` and `js/wasm` (`7,509,522` / `12,833,560` and `9,062,178` / `15,599,636` bytes at `6d889fc` in `MEASUREMENTS.md`), guarded by `generate/linker_test.go` (`TestBundledSearchLinksOnlySearch`) and `catalog/catalog_test.go` (`TestLucideLinking` probes `./testdata/lucideonly` and `./testdata/lucidesvg`).
- Return caller-owned slices (`slices.Clone`) from `Categories()` and `Lookup`/`At` results (`catalog/lucide_test.go`).

## 2. Go Linker String Literal Deduplication
- Reuse `generate.NormalizedSVG` (`generate/generate.go`, sharing `c.resolver()` / `icon.svg()` with `generate.Build`) instead of duplicating XML assembly.
- Emit `var sources = [...]string{...}` (`catalog/lucidesvg/data_gen.go`) via `strconv.QuoteToASCII` so every literal matches `lucide/icons_gen.go` byte-for-byte (`catalog/lucide_test.go` `TestLucideTables`).
- Keep canonical order aligned across `Count()`, `At(i)`, and `CanonicalDigest()` (SHA-256 of LF-terminated canonical IDs), and expose `SnapshotInfo()` (`FormatVersion`, `IconifyVersion`, `Commit`, `SHA256`) on metadata packages.
- Combined builds with `lucide` or `catalog` rely on the Go linker to deduplicate the 2,174 canonical SVG strings (`784,482` bytes; `bytes.Count == 1` in `TestLucideLinking`).

## 3. Offline Metadata Snapshots & Deterministic Expansion
- During maintenance (`cmd/update-icons`), pin `metadata.commit`, `LICENSE` (Git blob SHA-1 + SHA-256), archive/snapshot SHA-256, and canonical count/SHA-256 in `sources/lock.json`, storing unexpanded snapshots in `sources/<set>/metadata.json`.
- Keep `GOPROXY=off go generate ./...` and CI 100% offline and idempotent (`git diff --exit-code -- sources lucide twemoji catalog`).
- `internal/maint/metadata.go` (`resolveMetadata`) decodes with `DisallowUnknownFields()`, recursively expands `$extends:<id>` in place and `$group:<name>` in `tags` only with first-occurrence deduplication, and fails explicitly on unknown targets, `$extends` cycles, missing arrays, invalid words/groups, or >255 entries.
- `internal/maint/lucide.go` (`lucideTables`) and `cmd/catalog` reject lock/commit/notice/digest mismatches and `hidden` vs metadata discrepancies; verify upstream archive alignment with `go run ./cmd/update-icons -verify-lucide`.

## 4. Release & Consumer Verification Gates

```sh
test -z "$(gofmt -l catalog cmd examples generate internal ./*.go)"
GOPROXY=off go generate ./... && git diff --exit-code -- sources lucide twemoji catalog
go run ./cmd/catalog -check
go mod verify && go mod tidy -diff
CGO_ENABLED=0 go vet ./... && go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.12 vet .
CGO_ENABLED=0 go test -shuffle=on ./...
CGO_ENABLED=1 go test -race -shuffle=on ./...
GOOS=js GOARCH=wasm go build ./...
```

- Pre-push local check: `go run ./cmd/verify-consumer -local -add`; ensure `main` CI is green across Linux, macOS (native `-capture`), Windows, `latest-mygo`, and `consumer`.
- Post-tag release check: confirm `v*` tag CI is green, Go Proxy returns HTTP 200 for the tagged release, and verify in an empty module cache:
  ```sh
  go run ./cmd/verify-consumer -version <tag> -add
  ```
