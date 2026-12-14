# Cost measurements

## Optional Lucide tables

Go 1.27.5, MyGo v1.0.0-beta.12, Lucide 1.2.156. Each consumer used `fmt.Println` with the indicated results and `CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags='-s -w'`. Sizes are in bytes. The first two rows matched the same builds at `6d889fc` on both targets.

| Consumer | darwin/arm64 | js/wasm |
| --- | ---: | ---: |
| `lucide.Search().Size()` | 7,509,522 | 12,833,560 |
| `len(catalog.Lucide().Icons)` | 9,062,178 | 15,599,636 |
| `Search().Size()` and `lucidesvg.Source("search")` | 8,413,378 | 13,720,799 |
| Lucide catalog and `lucidesvg.Source("search")` | 9,173,474 | 15,697,073 |
| Lucide catalog, SVG and `lucidemeta.Lookup("search")` | 9,305,650 | 15,822,358 |

Each of the 2,174 canonical SVG strings appeared once in the combined builds, totaling 784,482 bytes. The two dictionaries, row data and legacy bits totaled 118,085 bytes (46,059 gzip level 6). The shared ID and Go name strings added 53,377 bytes before aliases and indexing. The offline snapshot and three generated table files together added 1,509,261 bytes to the checkout.

## Earlier generator measurements

These observations describe Go 1.27.3 on macOS/arm64 (Apple M5 Pro), with MyGo v0.6.3 and Lucide 1.2.147 / Twemoji 1.2.5. They are not performance promises or CI thresholds. Keep runtime, build, executable and module-download costs separate.

```sh
go run ./cmd/measure -out measurements.json
go test . -run '^$' -bench 'Benchmark(CachedIcon|FirstParse)$' -benchmem -count=3
go test ./generate -run TestGeneratedPackageLinksOnlyUsedIcon -v
go run ./cmd/verify-consumer -version v0.1.0
```

`measure` creates a temporary consumer, uses the same package path and `Search` accessor for both builds, and starts with a fresh build cache for each. Dependencies are already downloaded. Executables use `-trimpath -ldflags='-s -w'`. It generates the single-icon subset from the actual bundled JSON. It deletes its temporary build caches afterward. Cold-build wall time includes the standard library and MyGo; it is one observation per variant, not an isolated estimate of generator or collection compiler time.

| Measurement | Observed result |
| --- | ---: |
| Lucide generated Go source | 1,124,575 bytes |
| Twemoji generated Go source | 12,281,508 bytes |
| Source JSON, manifests and retained notices (`sources/`) | 11,964,695 bytes |
| Published v0.1.0 compressed Go module zip | 4,321,390 bytes |
| Generated one-icon Lucide subset | 926 bytes |
| Full Lucide, cold build, one referenced icon | 3.269 s |
| One-icon subset, cold build | 3.114 s |
| Full Lucide, executable with one referenced icon | 3,450,562 bytes |
| One-icon subset, same executable | 3,450,562 bytes |
| Native MyGo probe, full / compatibility alias / subset | 9,452,594 bytes each |
| Cached `lucide.Search()` | 1.678–1.709 ns/op, 0 B/op, 0 allocs/op |
| Fresh representative SVG parse | 3.640–3.726 µs/op, 6,240 B/op, 89 allocs/op |

The parse benchmark runs `ui.MustParseSVG` on a small search-shaped SVG every iteration; it measures parsing, not process startup or a collection-wide cache. First accessor use adds its `sync.Once` operation. Cached calls return the shared pointer and allocate nothing. The full and single-icon packages retain exactly one SVG marker in both a console probe and a native MyGo application; compatibility forwarding functions are checked too. Actual binary size varies by target, MyGo version, build flags and application imports.

The module download is the **whole Go module**, including both collections, inputs, generator and development example. Linking removes unused data from the executable; it does not reduce module download size or avoid compiling the imported package. `verify-consumer` downloads the actual published module into an empty module cache and prints its compressed zip byte count. Record the exact release/commit with that output; dependencies and Go toolchain downloads are separate and not included. The v0.1.0 release notes include the final remote module zip measurement.

For an independent module-only measurement:

```sh
# Run outside this checkout, without go.work or local replace directives.
GOWORK=off GOENV=off go mod download -json github.com/Cyenoch/mygoicons@v0.1.0
```

The JSON result's `Zip` is the downloaded compressed module file and `Dir` is its expanded source directory. Measure those separately from executable sizes. A custom subset committed to an application requires only MyGo and the standard library at build time; using the fixed generator still downloads the generator module when it is first invoked. No multi-module split is introduced: the measured executable result supports preserving the small public interface, and users needing lower source/compiler cost can generate subsets.
