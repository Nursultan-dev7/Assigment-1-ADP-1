# Design decisions

## 1. Map for books and slice for transactions

`Library.Books` is a map because every book has a unique ID and the program often needs to find one book by that ID. A map makes duplicate detection and lookup direct and clear in `AddBook`, `BorrowBook` and `ReturnBook`. `BankAccount.Transactions` is a slice because transaction history is a sequence of successful operations in the order they happened. If books used only a slice, finding a book by ID would require scanning it; if transactions used a map, preserving history order and allowing repeated operations would become awkward.

## 2. Pointer receiver

`BankAccount.Deposit` and `BankAccount.Withdraw` use pointer receivers because they change the account balance and append to its transaction slice. With a value receiver, the method would work on a copy of the account, so the caller's balance and history would not be updated. The same reason applies to the mutating methods of `Library`, such as `BorrowBook`. I checked this by following which value is stored back in the map and which fields are changed on the original pointer.

## 3. One map for two employee types

`Company.Employees` has type `map[uint64]Employee`, so both `FullTimeEmployee` and `PartTimeEmployee` can be stored in it. Each concrete type implements `GetDetails() string`. `ListEmployees` only calls `employee.GetDetails()` through the interface, and Go dispatches the call to the correct implementation for the actual employee. Therefore the company does not need an `if` statement for every concrete employee type.

## 4. Keeping library books in insertion order

The current `Library.Books` map is useful for lookup but maps do not promise insertion order. To support ordered available books, I would add a `bookOrder []string` field to `Library` and append each new ID in `AddBook`. `ListAvailableBooks` would iterate over `bookOrder` and look up each ID in `Books`, skipping borrowed books. `BorrowBook` and `ReturnBook` would still use the map for fast lookup, while the slice would provide stable display order.

## 5. Checkpoint / self-check

I used the self-check route for this project and recorded it because the classmate checkpoint was not completed in this chat. The manual review checked the required package folders, duplicate-book handling, the 3-4-5 triangle values, and the bank rules for invalid operations. After installing Go 1.27.5, I ran `gofmt -w .`, `go vet ./...`, `go test ./...` and a full `go run .` session on 18 December 2026. The checks passed: all packages compiled, `go vet` reported no problems, and the menus handled successful and rejected operations as expected.


## Checkpoint – week 2 practice, 18.12.2026

Nursultan, SE-2507. Reviewer: Artem.

### Summary

- Ping-pong: answered 3 card(s) (✓ 1, ~ 2, ✗ 0), asked or judged 3.
- Sabotage: found the bug in 3:12, 0 hint(s) – Borrowed but not saved.
- Change race: Employees in order – 3/3 tests in 7:49.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note |
| --- | -------------------- | ------ | ---- |
| 1   | go run, menu, go vet | Passed | –    |
| 2   | Library errors       | Passed | –    |
| 3   | Shapes 3-4-5         | Passed | –    |
| 4   | Bank edge cases      | Passed | –    |

- The clearest name, and why: ListAvailableBooks - clear because it tells exactly what the method returns.
- The least clear name, and why: a - not very clear because it does not show that it represents a bank account.

#### Requirements sweep

| ID  | Requirement                                                                       | Result | Note |
| --- | --------------------------------------------------------------------------------- | ------ | ---- |
| P1  | Four lowercase packages; only main.go has package main                            | OK     | –    |
| P2  | go run . works and go vet ./... is clean                                          | OK     | –    |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK     | –    |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK     | –    |
| L3  | AddBook refuses a duplicate ID                                                    | OK     | –    |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK     | –    |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK     | –    |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK     | –    |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK     | –    |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK     | –    |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK     | –    |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK     | –    |
| C1  | Employee interface with GetDetails() string                                       | OK     | –    |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK     | –    |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK     | –    |
| C4  | AddEmployee refuses a duplicate ID                                                | OK     | –    |
| C5  | ListEmployees prints the details of every employee                                | OK     | –    |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK     | –    |
| B2  | Deposit refuses 0 and negative amounts                                            | OK     | –    |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK     | –    |
| B4  | GetBalance() returns the balance                                                  | OK     | –    |
| B5  | Only successful operations go into the history                                    | OK     | –    |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK     | –    |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card                    | Req. | Topic      | Result | My prediction                            | Did what A1 asks |
| ----------------------- | ---- | ---------- | ------ | ---------------------------------------- | ---------------- |
| Why a map, why a slice? | L2   | Maps       | ~      | –                                        | yes              |
| Which GetDetails?       | C5   | Interfaces | ~      | –                                        | yes              |
| 3-4-5                   | S2   | Interfaces | ✓      | Triangle   area:  6.00  perimeter: 12.00 | yes              |

### Recall – my code from memory

| Question                                                                       | My answer                                                                                           | Result |
| ------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions []Transaction                                                                          | ✓      |
| The exact error message when you borrow a book that does not exist.            | book X9 not found                                                                                   | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit, Withdraw and GetBalance                                                                    | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | The loop calls shapeName, which uses a type switch to return Rectangle, Circle, Square or Triangle. | ✓      |
| Key type and value type of the map in Company.                                 | Key: uint64, value: Employee                                                                        | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

(Write it here after you fix things, then commit.)


What I changed after the checkpoint

Nothing. All official checks passed and no problems were found.