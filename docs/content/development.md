# Development

Build the CLI from a checkout with [mise](https://mise.jdx.dev/).

```sh
mise install
mise run build
```

The binary is in the repository root. Run `mise run test` for the Go suite and `mise run lint` for lint checks.

## Generated Files

| Change                          | Command                   | Output                                                                                                                   |
| ------------------------------- | ------------------------- | ------------------------------------------------------------------------------------------------------------------------ |
| Built-in operation contracts    | `mise run generate`       | [Default editor schema](https://woodleighschool.github.io/stemma/stemma.schema.json) in `docs/static/stemma.schema.json` |
| Microsoft Graph API definitions | `mise run generate-graph` | Go clients for the Graph endpoints Stemma uses                                                                           |

Commit generated files with the corresponding changes. To include a catalog's plugins in its editor schema, run `stemma schema --output-file stemma.schema.json` in that catalog.

## Benchmarks

```sh
mise run bench
mise run bench-codspeed
```

`bench` reports Go timings and allocations. `bench-codspeed` replaces the local wall-time measurements in `tmp/codspeed` without uploading them. Both run 1 package at a time with `GOMAXPROCS=4`. Timings exclude fixture generation and cleanup.

The suite measures file acquisition, caching, signature verification, PKG and DMG processing and application preparation. The package fixture has 256 resources and a 17 MiB executable that crosses a PBZX block boundary.

Set `STEMMA_BENCH_APP=/Applications/Example.app` to measure a local application. A cold run starts with an empty Stemma cache. A warm run still reads the source to check its lock. Both use the operating system's file cache.

CI compares pull requests with the default branch on CodSpeed ARM64 Linux runners. To measure the cost of macOS endpoint protection, run the same benchmark on the affected Mac.

## Documentation

Edit pages in `docs/content/` and navigation in `docs/sidebars.ts`. Use `mise run //docs:dev` for a local preview.

`mise run docs` checks formatting, types and internal links and builds the site in `docs/build/`. Changes to the site on the default branch publish through GitHub Pages.
