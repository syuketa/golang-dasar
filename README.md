# Golang Dasar

A practice repository for **Learn Go Basics**, following the [Santrikoding - Belajar Golang Dasar](https://santrikoding.com) tutorial series (13 chapters). All lessons are combined into a single Go program in which each chapter is one function. Every chapter was committed separately, so the learning history stays clear and easy to follow.

## Learning Objectives

- Understand the fundamentals of the Go programming language: program structure, data types, control flow, pointers, and interfaces.
- Manage a project workspace and a Go module with `go mod init`.
- Use Git to record code changes in a consistent, disciplined order for each chapter.
- Publish the repository to GitHub as a portfolio piece.

## Prerequisites

| Requirement | Notes |
|---|---|
| Go | Version 1.27.4 or newer (`go version`) |
| Git | For version control (`git --version`) |
| Editor | Visual Studio Code with the **Go** extension |

## Project Structure

```
golang-dasar/
├── .gitignore        # excludes binaries, executables, and caches
├── go.mod            # Go module definition (golang-dasar)
├── main.go           # all lessons, one function per chapter
├── README.md         # project documentation
└── screenshots/      # proof of execution for each chapter
```

## How to Run

1. Clone the repository:
   ```bash
   git clone https://github.com/syuketa/golang-dasar.git
   cd golang-dasar
   ```
2. Run the program:
   ```bash
   go run .
   ```
3. The output of chapters 1 to 13 is printed to the terminal in order.

To check the code before running it:

```bash
go vet ./...
```

## Chapter Overview

| # | Topic | Function in `main.go` | Summary |
|---|---|---|---|
| 1 | Introduction & Go Installation | `bab01Pengenalan` | Verify the Go installation and run the first program (Hello, Go!). |
| 2 | Basic Program Structure | `bab02StrukturDasar` | `package main`, `import`, the `main` function, comments, and `fmt.Print`, `Println`, and `Printf`. |
| 3 | Basic Data Types | `bab03TipeData` | Integer, float, string, boolean, zero values, and type conversion. |
| 4 | Variables | `bab04Variabel` | Declaration with `var`, type inference, short declaration `:=`, multiple declaration, and package-level variables. |
| 5 | Constants | `bab05Konstanta` | `const`, untyped constants, grouped constants, and `iota`. |
| 6 | Operators | `bab06Operator` | Arithmetic, comparison, and logical operators. |
| 7 | Control Flow | `bab07ControlFlow` | `if`/`else if`/`else`, `switch`, `for` loops, `break`, and `range`. |
| 8 | Functions | `bab08Function` | Parameters, return values, multiple returns, named returns, and functions as values. |
| 9 | Pointers | `bab09Pointer` | The `&` and `*` operators, pass by value versus pass by pointer, and `new`. |
| 10 | Arrays, Slices, and Maps | `bab10ArraySliceMap` | Fixed-size arrays, dynamic slices with `append`, slicing, and maps with `delete` and key existence checks. |
| 11 | Structs | `bab11Struct` | Struct definition, initialization, nested structs, and structs with pointers. |
| 12 | Methods | `bab12Method` | Methods on structs, value receivers, and pointer receivers. |
| 13 | Interfaces | `bab13Interface` | Interfaces, polymorphism, and the empty interface. |

## Proof of Practice

Screenshots of each chapter's output are stored in the [`screenshots/`](screenshots/) folder.

| # | File |
|---|---|
| 1 | `01-pengenalan-instalasi-golang.png` |
| 2 | `02-struktur-dasar-program-golang.png` |
| 3 | `03-tipe-data-dasar.png` |
| 4 | `04-variabel.png` |
| 5 | `05-konstanta.png` |
| 6 | `06-operator.png` |
| 7 | `07-control-flow.png` |
| 8 | `08-function.png` |
| 9 | `09-pointer.png` |
| 10 | `10-array-slice-map.png` |
| 11 | `11-struct.png` |
| 12 | `12-method.png` |
| 13 | `13-interface.png` |

## Version Control Workflow

This project follows the **Conventional Commits** convention with English messages and one commit per chapter.

Commit message format:

```
type(scope): subject

- body point 1
- body point 2

Refs: Santrikoding #<chapter number>
```

Example:

```bash
git add main.go screenshots/04-*
git commit -m "feat(variables): add variables chapter" \
  -m "- Demonstrate var declaration, type inference, and short declaration" \
  -m "- Add multiple declaration and value reassignment examples" \
  -m "- Add screenshot of program output" \
  -m "Refs: Santrikoding #4"
git push
```

Commit types used:

| Type | Purpose |
|---|---|
| `feat` | Add a new lesson or chapter |
| `docs` | Documentation changes, such as the README |
| `refactor` | Restructure code without changing behavior |
| `chore` | Supporting work, such as project initialization |

## Commit History

The full history is available in the **Commits** tab of this repository, or by running:

```bash
git log --oneline
```

## References

- [Santrikoding - Belajar Golang Dasar](https://santrikoding.com)
- [Official Go documentation](https://go.dev/doc/)
- [Conventional Commits](https://www.conventionalcommits.org/)

## Author

Created by **syuketa** as part of a Web Programming course practicum.