## Checkpoint – week 2 practice, 20.12.2026

Aktanbi, SE-2539. On my own (no partner): I wrote my answers first and checked them against my own code.

### Summary

- Ping-pong: answered 3 card(s) (✓ 3, ~ 0, ✗ 0), asked or judged 3.
- Bug forecast (on my own): 3 of 3 symptoms forecast right.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result          | Note                                                                                                                      |
| --- | -------------------- | --------------- | ------------------------------------------------------------------------------------------------------------------------- |
| 1   | go run, menu, go vet | Passed          | I ran Library and everything is OK.                                                                                       |
| 2   | Library errors       | Passed          | 'Book with ID b1 already exists' and 'Book with ID X9 does not exist'                                                     |
| 3   | Shapes 3-4-5         | Could not check | I’ve written the structures and functions for the perimeter and area so far, but I haven’t implemented the interface yet. |
| 4   | Bank edge cases      | Could not check | I haven’t implemented yet.                                                                                                |

- The clearest name, and why: ListAvailableBooks — states action and filter IsBorrowed — obvious boolean state ReturnBook — clear action and target Perimeter — standard math term
- The least clear name, and why: p — unclear semiperimeter shorthand sh — abbreviated shape

#### Requirements sweep

| ID  | Requirement                                                                       | Result  | Note                       |
| --- | --------------------------------------------------------------------------------- | ------- | -------------------------- |
| P1  | Four lowercase packages; only main.go has package main                            | OK      | –                          |
| P2  | go run . works and go vet ./... is clean                                          | OK      | –                          |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK      | –                          |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK      | –                          |
| L3  | AddBook refuses a duplicate ID                                                    | OK      | –                          |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK      | –                          |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK      | –                          |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK      | –                          |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK      | –                          |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK      | –                          |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK      | –                          |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK      | –                          |
| C1  | Employee interface with GetDetails() string                                       | Problem | I haven’t implemented yet. |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | Problem | I haven’t implemented yet. |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | Problem | I haven’t implemented yet. |
| C4  | AddEmployee refuses a duplicate ID                                                | Problem | I haven’t implemented yet. |
| C5  | ListEmployees prints the details of every employee                                | Problem | I haven’t implemented yet. |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | Problem | I haven’t implemented yet. |
| B2  | Deposit refuses 0 and negative amounts                                            | Problem | I haven’t implemented yet. |
| B3  | Withdraw refuses 0, negative and more than the balance                            | Problem | I haven’t implemented yet. |
| B4  | GetBalance() returns the balance                                                  | Problem | I haven’t implemented yet. |
| B5  | Only successful operations go into the history                                    | Problem | I haven’t implemented yet. |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | Problem | I haven’t implemented yet. |

### Fix before Sunday 23:59

- [x] C1 – I haven’t implemented yet. _(Self-check)_
- [x] C2 – I haven’t implemented yet. _(Self-check)_
- [x] C3 – I haven’t implemented yet. _(Self-check)_
- [x] C4 – I haven’t implemented yet. _(Self-check)_
- [x] C5 – I haven’t implemented yet. _(Self-check)_
- [x] B1 – I haven’t implemented yet. _(Self-check)_
- [x] B2 – I haven’t implemented yet. _(Self-check)_
- [x] B3 – I haven’t implemented yet. _(Self-check)_
- [x] B4 – I haven’t implemented yet. _(Self-check)_
- [x] B5 – I haven’t implemented yet. _(Self-check)_
- [x] B6 – I haven’t implemented yet. _(Self-check)_

### Ping-pong cards I answered

| Card                     | Req. | Topic                 | Result | My prediction                                                           | Did what A1 asks |
| ------------------------ | ---- | --------------------- | ------ | ----------------------------------------------------------------------- | ---------------- |
| A book that is not there | L4   | Errors and edge cases | ✓      | Book with ID X9 does not exist                                          | yes              |
| Overdraft                | B3   | Errors and edge cases | ✓      | Error: insufficient funds                                               | yes              |
| Zero and minus           | B2   | Errors and edge cases | ✓      | Error: deposit amount must be greater than 0 Invalid option, try again. | yes              |

### Bug forecast – on my own

| Bug                    | My forecast                                                                                                                                                                                                                                                                                                              | What I saw                                                                                                                                                                                                                                                                              | Result |
| ---------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| Lost side              | In Shapes Triangle Perimeter() will return 7.0 instead of 12.0 for 3-4-5 triangle. Also in Area() we used Heron formula where we have to calculate half-perimeter. And triangle area will change also. p=3.5, sqrt(3.5 * 0.5 * (-0.5) * ...) -> 0 due to the val < 0. Rectangle, Circle, and Square will stay unchanged. | go vet ./... reported no errors or warnings, and the program compiled and ran normally. Because it was about logical error not compile error or warning.                                                                                                                                | ✓      |
| Wrong key              | Books will added without any errors and ran normally(before changing)                                                                                                                                                                                                                                                    | go vet . returns nothing. Program compiles without errors and problems. BUT, logic are broken. for ex.: I added book, and if I'll try to add one more time the same id but with another title. title will just changed and there is no errors(Error: Book with ID: B1 already exists.). | ✓      |
| Borrowed but not saved | I guess it will not save borrowed books and you will able to borrow one book more times.                                                                                                                                                                                                                                 | Yeah, as I expected borrowed books not saved and you can't borrow them. After BorrowBook() books still available.                                                                                                                                                                       | ✓      |

### Recall – my code from memory

| Question                                                                       | My answer                  | Result |
| ------------------------------------------------------------------------------ | -------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions []Transaction | ✓      |
| The exact error message when you borrow a book that does not exist.            | book %s not found          | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit, Withdraw          | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | switch sh.(type)           | ✓      |
| Key type and value type of the map in Company.                                 | uint64: Employee           | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

(Write it here after you fix things, then commit.)