<div align="center">

# Go Bootcamp

Annotated lesson files covering the fundamentals of the Go programming language, from variables and input handling to slices, maps, structs and functions.

![Go](https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white)
![License](https://img.shields.io/badge/license-MIT-blue?style=flat-square)

</div>

## Overview

A personal learning log for Go. Each numbered file in `01basics/` is a self-contained lesson: a small `main` program with inline comments that explain the language behaviour being demonstrated (for example, why `Scanln` stops at spaces, or how a slice's capacity grows when appending). All lessons live in the same `main` package, so their code is kept commented out to avoid multiple `main` declarations; you uncomment one lesson at a time to run it.

## Features

| File | Topic |
|------|-------|
| `01variables.go` | Explicit vs. inferred declarations, `:=`, `%v` / `%T` formatting, multiple assignment |
| `02takeInput.go` | Reading input with `fmt.Scanln` and with `bufio.Reader` for strings containing spaces |
| `03loops.go` | `for` loops, `range` over slices, while-style loops, labels and `goto` |
| `04rating.go` | Small interactive program: read a name and a rating, parse with `strconv`, branch with `if / else if` |
| `05pointers.go` | Pointers, value copies vs. references, `nil` checks |
| `06arrays.go` | Fixed-size arrays: declaration, later assignment and inline initialisation |
| `07slice.go` | Slices as an abstraction over arrays, length vs. capacity, `append`, `make` |
| `08maps.go` | Creating maps, empty maps, iterating with `range` |
| `09structs.go` | Struct types, literals and `new` |
| `10functions.go` | Named functions, anonymous functions assigned to variables |

## Tech Stack

| Layer | Technology |
|-------|------------|
| Language | Go (standard library: `fmt`, `bufio`, `os`, `strconv`, `strings`) |

## Getting Started

### Prerequisites
- Go 1.x installed ([go.dev/dl](https://go.dev/dl/))

### Installation & Run
```bash
git clone https://github.com/patricnilackshan/GoLang-Bootcamp.git
cd GoLang-Bootcamp/01basics
```

Every lesson's code is commented out, so running a file as-is fails with `function main is undeclared in the main package`. To run a lesson:

1. Open the file (e.g. `05pointers.go`) and uncomment the `import` block and `func main()` below `package main`.
2. Run that single file:

```bash
go run 05pointers.go
```

`02takeInput.go` and `07slice.go` contain more than one example `main`; uncomment only one at a time.

## Project Structure

```
GoLang-Bootcamp/
├── 01basics/
│   ├── 01variables.go ... 10functions.go   # Numbered lesson files (see Features)
├── README.md
└── LICENSE
```

## License

Distributed under the MIT License. See [`LICENSE`](LICENSE) for details.

## Author

**Patric Nilackshan** — [GitHub](https://github.com/patricnilackshan) · [LinkedIn](https://linkedin.com/in/patricnilackshan)
