# mygoicons

[![CI](https://github.com/Cyenoch/mygoicons/actions/workflows/ci.yml/badge.svg)](https://github.com/Cyenoch/mygoicons/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/Cyenoch/mygoicons.svg)](https://pkg.go.dev/github.com/Cyenoch/mygoicons)
[![Listed on Awesome MyGo](https://awesomemygo.dev/badge.svg)](https://awesomemygo.dev/ui)

Typed [Iconify](https://iconify.design) collections for [MyGo](https://github.com/egoist/mygo), with a generator for your own collections. Import a collection, pick a name with editor completion, and pass its `*ui.SVG` to MyGo.

```sh
# Current main (MyGo v1.0.0-beta.12, before the next release tag):
go get github.com/Cyenoch/mygoicons@main

# Latest tagged pre-1.0 release (MyGo v0.10.0 / v0.11.1):
go get github.com/Cyenoch/mygoicons@v0.4.0
```

Requires Go 1.27.3 or later. MyGo v1.0.0-beta.12 is the minimum supported version on `main`; CI also checks the latest stable MyGo release whenever `@latest` is newer than the declared minimum.

The MyGo requirement in `go.mod` is a [minimum version](https://go.dev/ref/mod#go-mod-file-require), not an exact version pin or a bounded range. Applications can select a newer MyGo release. CI checks the declared minimum and, once a newer stable release exists, the latest stable release—not every intervening version; newer pre-releases can still introduce breaking changes while MyGo 1.0 is in beta.

## Use icons

```go
import (
    s "github.com/egoist/mygo/style"
    "github.com/egoist/mygo/ui"
    "github.com/Cyenoch/mygoicons/lucide"
    "github.com/Cyenoch/mygoicons/twemoji"
)

func toolbar() {
    ui.Row().Style(s.Gap(8)).Children(func() {
        ui.Icon(lucide.Search()).Style(s.Width(16), s.Height(16))
        ui.Icon(lucide.ArrowRight()).Style(s.Width(16), s.Height(16))
        ui.Image(twemoji.GrinningFace()).Style(s.Width(24), s.Height(24))
    })
}
```

`ui.Icon` follows the text color. `ui.Image` keeps the artwork's colors. Name an icon-only control with `Label` for accessibility. The snippet above uses MyGo 1.0 retained UI (`main`); on `v0.4.0` with MyGo v0.x, pass `c *ui.Context` (`ui.Row(c)` and `ui.Icon(c, ...).Size(16, 16)`).

Each function returns a shared SVG, parsed once on first use. Element size and color remain independent at each use. Treat returned SVGs as immutable.

- Ordinary Go functions provide completion, documentation with the original Iconify ID, and compiler errors for misspelled names.
- Each icon has its own lazy cache. The collection packages hold no registry, so Go's linker removes unused icons. Package `catalog` lists them all for programs that want every icon.
- Generated source is committed. Application builds need no generator, JavaScript runtime, network requests, or asset server.
- The generator checks aliases, name collisions, SVG syntax, and compatibility with MyGo's supported SVG features.

## Collections

| Package | Iconify source | Version | Functions |
| --- | --- | --- | ---: |
| `lucide` | `@iconify-json/lucide` | 1.2.156 | 2,422 |
| `twemoji` | `@iconify-json/twemoji` | 1.2.5 | 4,728 |

Both collections include aliases and hidden names from their pinned source data. Counts describe exported names, not distinct artwork.

Names use MixedCaps with common Go initialisms: `scan-qr-code` becomes `ScanQRCode`. A leading digit gets `Icon`, as in `Icon1stPlaceMedal`. Adjacent numeric segments retain an underscore: `arrow-down-0-1` becomes `ArrowDown0_1`, while `arrow-down-01` becomes `ArrowDown01`. Other name collisions fail generation and identify both original IDs.

Unused artwork is removed from the executable, but importing a collection still downloads and compiles its generated source. Generate a subset if download, compilation, or editor indexing costs matter.

## List every icon

An icon browser, picker or documentation page needs the whole collection. Package `catalog` lists it:

```go
import "github.com/Cyenoch/mygoicons/catalog"

set := catalog.Lucide() // or catalog.Twemoji(), catalog.All()
for _, icon := range set.Icons {
    if icon.AliasOf != "" {
        continue // the same drawing under an older name
    }
    ui.Icon(icon.SVG()).Style(s.Width(20), s.Height(20)).Label(icon.ID)
}
```

Each `Icon` has its Go `Name`, Iconify `ID`, `SVG` accessor and, for a repeated drawing, the name it is an `AliasOf`. A `Collection` carries its `Title`, pinned `Version`, `License` and whether it is `Colored` (draw with `ui.Image`) or follows the text color (`ui.Icon`).

Calling `catalog.Lucide()` keeps all of Lucide in the executable, and only Lucide: collections you do not list are still left out.

Two optional packages let browsers search or export Lucide artwork independently of MyGo.

```go
import (
    "github.com/Cyenoch/mygoicons/catalog/lucidemeta"
    "github.com/Cyenoch/mygoicons/catalog/lucidesvg"
)

meta, ok := lucidemeta.Lookup("home") // ID "house", Go name "House"
svg, ok := lucidesvg.Source("home")   // same normalized SVG as lucide.House()
```

Both accept Iconify IDs and aliases. `Count()` and `At(i)` follow `catalog.Lucide()` with aliases skipped. Persist IDs across updates. `CanonicalDigest()` hashes the ordered IDs with a trailing LF per ID. `lucidemeta.Categories()` and each result's `Tags` and `Categories` are caller-owned. Hidden icons such as `search-large` have `Legacy` set and empty search lists. `SnapshotInfo()` identifies the input commit and checksum. See [cost measurements](MEASUREMENTS.md) and [source provenance](sources/README.md).

## Find and preview icons

```sh
# Latest tagged pre-1.0 browser (MyGo v0.10.0):
go run github.com/Cyenoch/mygoicons/examples/native@v0.4.0

# Or from a checkout of main (MyGo v1.0.0-beta.12):
go run ./examples/native
```

The native browser switches between collections, searches Go names and original Iconify IDs, adjusts size and preview background, and copies an accessor or a complete Go application. Check multiple icons and use **Copy -icons list** for a generator selection. Each collection shows its pinned version and license. Arrow keys, Home/End and Tab support keyboard operation; checkboxes toggle with Space. Empty searches and copy actions provide feedback.

The example lists icons through package `catalog`, and its virtual list builds only visible rows. A desktop window needs at least 960 × 720 logical pixels. From a checkout, run `go run ./examples/native`; `-capture preview.png` opens and captures a native frame, then exits on the ready event.

## Generate a collection

Run the generator against a local Iconify `icons.json`, from an individual `@iconify-json/{prefix}` package or a private collection:

```sh
go run github.com/Cyenoch/mygoicons/cmd/iconify@v0.4.0 \
  -input /path/to/icons.json \
  -out internal/appicons/icons_gen.go
```

The package is named after the output directory; `-package` overrides it. Use `-icons search,arrow-right` to select a subset by original name. Omit it to generate the entire collection. Use `-check` with the same arguments to detect stale or missing output without writing.

Generated packages import only MyGo and the standard library. Commit the output into your application; it does not need to depend on this module. Preserve the source collection's license and attribution alongside the generated artwork.

The CLI validates input before writing, refuses to overwrite handwritten files, and replaces generated output through a temporary file. Existing generated accessors are checked automatically. Naming policy changes retain forwarding aliases; a removed ID is compatible automatically only when a unique replacement has identical normalized artwork. Missing replacements and identity conflicts fail without writing. `-manifest sources/lucide/exports.json` adds an independently committed compatibility baseline; programmatic callers supply `Options.Previous` and retain `Result.Exports`. To deliberately shrink a custom subset, generate to a new output file and review the API change. The `-input` workflow reads local JSON only; network access is confined to the explicit `add` command. Pin the generator to a version or commit for reproducible `go:generate` directives.

### Import another collection: MingCute

Install the CLI once, then add a collection from your application's Go module:

```sh
go install github.com/Cyenoch/mygoicons/cmd/iconify@v0.4.0
iconify add mingcute
```

This creates `internal/mingcute` with generated Go, source JSON, a pinned source record and full license notices. No curl, npm, directory setup or extra flags are needed. Only the first import downloads data; subsequent runs reuse the saved version and selection offline.

For a reproducible two-icon subset:

```sh
iconify add mingcute@1.2.8 -icons search-line,home-1-line
```

Without installing the CLI: `go run github.com/Cyenoch/mygoicons/cmd/iconify@v0.4.0 add mingcute`.

Import your own module path and use the generated functions:

```go
import "example.com/yourapp/internal/mingcute"

// Inside a MyGo view:
ui.Icon(mingcute.SearchLine()).Style(s.Width(24), s.Height(24)).Label("Search")
ui.Icon(mingcute.Home1Line()).Style(s.Width(24), s.Height(24)).Label("Home")
```

Replace `example.com/yourapp` with your module name. Use `iconify add mingcute -check` for an offline check. A later `add` keeps the saved selection; `-icons all` returns to the whole collection. To update, specify the new version explicitly. `-out path` changes the package directory; names with hyphens use a Go package name with the hyphens removed. Browse original IDs at [Iconify's MingCute directory](https://icon-sets.iconify.design/mingcute/); `-line` and `-fill` are part of those IDs. MingCute 1.2.8 generates 3,364 accessors.

The command verifies npm SHA-512 integrity and archive limits, preserves existing accessors, and stages updates before replacing generated files. You can keep handwritten Go files and other files beside the icons; updates preserve them. License changes are reported and the retained notices are updated in place. Commit the entire generated directory; builds require only MyGo and the standard library, with no runtime downloads or mygoicons dependency.

MingCute artwork is by MingCute Design under Apache-2.0. Retain its generated `LICENSE`, applicable attribution and any `NOTICE`, and identify modifications. Automatic license retention currently supports GitHub file URLs; other license locations report an error and can use the local `-input` workflow. Notice snapshots are pinned independently of the artwork revision. Node.js is never required.

For programmatic use:

```go
result, err := generate.Build(data, generate.Options{
    Package: "appicons",
    Icons:   []string{"search", "arrow-right"},
})
```

Import `github.com/Cyenoch/mygoicons/generate`. `Build` returns generated source, an export manifest, the collection prefix, icon count, and input SHA-256 without accessing the filesystem or network.

## SVG compatibility

The generator targets MyGo's SVG renderer. It admits paths, basic shapes, groups, use/symbol, gradients, clip paths, and masks. Text, raster images, filters, patterns, markers, animations, external references, CSS style sheets, unsupported inline styles, and vector effects cause generation errors. Convert unsupported artwork to paths first.

Alias parents are resolved before collection defaults. Explicit zero origins, fractional and nonsquare geometry, flip XOR, quarter-turn rotations, definition placement, and local reference IDs are preserved.

Compatibility checks are conservative and do not establish browser SVG conformance. The bundled collections are generated and tested in full; compatibility with every Iconify collection is not promised. Selected-subset generation validates selected icons and their parents, not unused artwork.

Inputs are limited to 64 MiB, 50,000 names, 1 MiB per icon body, 128 alias parent levels, 128 nested SVG elements, 100,000 XML tokens per normalized SVG, and 128 MiB of generated source. ViewBox coordinates must be finite within ±1,048,576, with positive dimensions; path numbers must be finite within ±1e9. These bounds govern admitted input, not total process memory. MyGo's own canvas limits still apply.

## Development

```sh
go generate ./
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.12 vet .
CGO_ENABLED=1 go test -race ./...
go run ./cmd/catalog -check
git diff --exit-code -- sources lucide twemoji catalog
GOOS=js GOARCH=wasm go build ./...
```

On Linux, software rendering tests require Pango (`libpangocairo-1.0-0`). Generation and ordinary tests use checked-in data and need no Node.js or icon downloads. Go dependencies must be available before the linker tests, which build subprocesses with the module proxy disabled.

Tests compare alias resolution and SVG construction with pinned output from official Iconify Utils 3.1.7, verify source checksums and regeneration, exercise concurrent cache access, render representative icons in software, and confirm that a 2,000-icon package retains only one referenced SVG in an executable.

```sh
go run ./examples/native
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for safe collection updates, API checks, remote consumer verification and release steps, and [MEASUREMENTS.md](MEASUREMENTS.md) for reproducible cost measurements. Scheduled updates create review PRs only after generation and checks; license changes stop automation for manual review. Releases remain a separate maintainer action.

To export the software rendering test's frame, set `MYGO_ICONS_PREVIEW` to a PNG path when running `go test -run TestBundledSoftwareRendering .`.

## License

Project code is [MIT](LICENSE). Artwork retains its upstream licenses: Lucide carries ISC and Feather MIT notices; Twemoji graphics are CC-BY-4.0 and require attribution to Twitter and other Twemoji contributors.

See [third-party notices](THIRD_PARTY_NOTICES.md) and [source provenance](sources/README.md) for full licenses, pinned versions, integrity checks, and file digests.
