# 🔥 yflame

Interactive terminal flame graph viewer, designed for YDB performance analysis workflows.

Reads collapsed/folded stack traces (compatible with [Brendan Gregg's FlameGraph tools](https://github.com/brendangregg/FlameGraph)) and renders an interactive, navigable flame graph directly in your terminal.

## Features

- **Interactive icicle-style flame graph** in the terminal with warm color palette
- **Search** functions with real-time highlighting and `n`/`N` cycling
- **Zoom** into any subtree for detailed analysis
- **Vim-style navigation** (`hjkl` or arrow keys)
- **Status bar** with sample counts and percentages

## Quick Start

```bash
go build -o yflame .
./yflame testdata/ydb.folded
```

## Usage

```bash
# From a collapsed stack file
yflame profile.folded

# From stdin
perf script | stackcollapse-perf.pl | yflame -

# YDB pprof workflow
curl -s http://ydb-node:8765/debug/pprof/profile?seconds=30 > /tmp/prof
go tool pprof -collapsed /tmp/prof | yflame -
```

## Key Bindings

| Key | Action |
|-----|--------|
| `↑` `↓` `←` `→` / `h` `j` `k` `l` | Navigate frames |
| `Enter` | Zoom into selected frame |
| `Esc` / `Backspace` | Zoom out |
| `r` | Reset zoom |
| `/` | Search |
| `n` / `N` | Next / previous match |
| `c` | Clear search |
| `q` | Quit |

## Input Format

Standard collapsed/folded stack trace format:

```
function_a;function_b;function_c 42
function_a;function_b;function_d 18
function_a;function_e 7
```

Generate from common tools:

- **perf**: `perf script | stackcollapse-perf.pl`
- **Go pprof**: `go tool pprof -collapsed profile.pb.gz`
- **DTrace**: `dtrace ... | stackcollapse.pl`

## Architecture

```
yflame/
├── main.go                  # CLI entry point
├── internal/
│   ├── flame/
│   │   └── flame.go         # Stack tree model + collapsed format parser
│   └── tui/
│       └── tui.go           # Terminal UI (bubbletea + lipgloss)
└── testdata/
    └── ydb.folded           # Sample YDB application profile
```

Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Lip Gloss](https://github.com/charmbracelet/lipgloss).

## License

MIT
