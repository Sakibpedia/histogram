# histogram

[![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Windows exe](https://img.shields.io/badge/Windows-exe-blue.svg)](../../releases)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

> ASCII histogram with automatic binning for terminal-friendly distribution inspection.

Part of [**StatLab**](https://github.com/Sakibpedia/stat-lab) — twenty standalone statistical
analysis tools for Windows, each shipped as a native executable with no runtime dependencies.
Author: **S M Nazmuz Sakib** · sakibpedia@gmail.com

## Detailed use cases

1. **Terminal EDA** — see the shape of a distribution over SSH with no graphical tools.
2. **Log analysis** — inspect latency buckets directly from a log pipeline.
3. **Teaching** — show binning and frequency counts in a portable text format.

## Download and run (Windows)

Download `histogram.exe` from the [Releases](../../releases) page, then:

```powershell
Get-Content data.csv | .\histogram.exe
# or
.\histogram.exe -f data.csv
```

The executable is a native Windows binary — no Python, no installer, no DLLs.

## Build from source

```bash
go test ./...
go build -o histogram.exe .
```

## Example output

```text
1.00 - 2.00 | ### 3
2.00 - 3.00 | ##### 5
3.00 - 4.00 | ## 2
```

## Input format

A single numeric column. Use `-bins` to control granularity.

## Visual preview

![histogram preview](docs/preview.png)

## Testing

`main_test.go` covers the core algorithm with deterministic cases. Run `go test ./...`.

## License and contact

MIT © S M Nazmuz Sakib (2026). Questions: sakibpedia@gmail.com.
