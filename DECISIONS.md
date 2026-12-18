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
