# Assignment 1 

## SE-2539
## Aktanbi Kusman

## Summary
This report documents the implementation of **Assignment 1 – Go Basics**, organized as a single Go module (`assignment1`) with a top-level console menu in `main.go` and four domain packages: `library`, `shapes`, `company`, and `bank`. All required structures, methods, interfaces, maps, slices, and menu loops were implemented and verified with `go run .` and `go vet ./...`.

## Project Structure
- `go.mod` — module declaration (`github.com/<username>/assignment1`).
- `main.go` — top-level menu (`1 Library`, `2 Shapes`, `3 Company`, `4 Bank`, `0 Exit`).
- `library/` — `Book`, `Library`, `NewLibrary()`, `AddBook`, `BorrowBook`, `ReturnBook`, `ListAvailableBooks`, and menu loop (`L1–L7`).
- `shapes/` — `Shape` interface, `Rectangle`, `Circle`, `Square`, `Triangle` (Heron's formula), and `[]Shape` loop output with 2 decimals (`S1–S3`).
- `company/` — `Employee` interface, `FullTimeEmployee`, `PartTimeEmployee`, `Company`, `NewCompany()`, `AddEmployee`, and `ListEmployees` (`C1–C5`).
- `bank/` — `BankAccount`, `Deposit`, `Withdraw`, `GetBalance`, transaction slice, and menu loop (`B1–B6`).
- `DECISIONS.md` — report from Assignment 1 checkpoint activity.
- `AI_USAGE.md` — disclosure of AI assistance during development.

## How to Run and Verify
```bash
go vet ./...
go run .