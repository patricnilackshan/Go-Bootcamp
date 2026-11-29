<div align="center">

# Go Bootcamp

Annotated lesson files covering the fundamentals of the Go programming language, from variables and input handling to slices, maps, structs and functions.

![Go](https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white)
![License](https://img.shields.io/badge/license-MIT-blue?style=flat-square)

</div>

## Overview

A personal learning log for Go. Each numbered folder in `01basics/` is a self-contained, runnable lesson: a small `main` program with inline comments that explain the language behaviour being demonstrated (for example, why `Scanln` stops at spaces, or how a slice's capacity grows when appending).

## Features

| File | Topic |
|------|-------|
| `01variables/` | Explicit vs. inferred declarations, `:=`, `%v` / `%T` formatting, multiple assignment |
| `02takeInput/` | Reading input with `fmt.Scanln` and with `bufio.Reader` for strings containing spaces |
| `03loops/` | `for` loops, `range` over slices, while-style loops, labels and `goto` |
| `04rating/` | Small interactive program: read a name and a rating, parse with `strconv`, branch with `if / else if` |
| `05pointers/` | Pointers, value copies vs. references, `nil` checks |
| `06arrays/` | Fixed-size arrays: declaration, later assignment and inline initialisation |
| `07slice/` | Slices as an abstraction over arrays, length vs. capacity, `append`, `make` |
| `08maps/` | Creating maps, empty maps, iterating with `range` |
| `09structs/` | Struct types, literals and `new` |
| `10functions/` | Named functions, anonymous functions assigned to variables |

## Tech Stack

| Layer | Technology |
|-------|------------|
| Language | Go (standard library: `fmt`, `bufio`, `os`, `strconv`, `strings`) |

## Getting Started

### Prerequisites
- Go 1.27.2+ installed ([go.dev/dl](https://go.dev/dl/))

### Installation & Run
```bash
git clone https://github.com/patricnilackshan/GoLang-Bootcamp.git
cd GoLang-Bootcamp

# Run any lesson
go run ./01basics/05pointers

# Build and vet everything
go vet ./...
```

`02takeInput` reads from standard input (a name, a full name and a rating).

## Project Structure

```
GoLang-Bootcamp/
├── 01basics/
│   ├── 01variables/main.go ... 10functions/main.go   # One runnable lesson per folder
├── go.mod
├── README.md
└── LICENSE
```

## License

Distributed under the MIT License. See [`LICENSE`](LICENSE) for details.

## Author

**Patric Nilackshan** — [GitHub](https://github.com/patricnilackshan) · [LinkedIn](https://linkedin.com/in/patricnilackshan)
