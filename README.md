# Assignment 1 – Go Basics

This project contains four small Go exercises for Advanced Programming 1:

- `library` manages books with a map and methods.
- `shapes` uses the `Shape` interface for four geometric shapes.
- `company` stores full-time and part-time employees behind the `Employee` interface.
- `bank` simulates deposits, withdrawals, balances and transaction history.

## Requirements

- Go 1.26 or newer
- Git

## Run the project

From the `assignment1` folder:

```bash
go run .
```

Useful checks:

```bash
gofmt -w .
go vet ./...
git log --oneline --decorate
```

The main menu opens one of the four exercises. Use `0` to return from an exercise or exit the program.

## Sample sessions

### Library

```text
=== Library ===
1. Add book
2. Borrow
3. Return
4. List available
0. Back
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 4
B1: The Go Programming Language by Donovan
```

Adding another book with ID `B1`, borrowing a missing book, or returning an available book produces an error.

### Shapes

```text
Rectangle  area: 12.00  perimeter: 14.00
Circle     area:  3.14  perimeter:  6.28
Square     area:  4.00  perimeter:  8.00
Triangle   area:  6.00  perimeter: 12.00
```

### Company

```text
Full-time employee #1: Aigerim, salary 450000.00 per month
Part-time employee #2: Dias, rate 2500.00 per hour, 80.00 hours worked
```

### Bank

```text
=== Bank ===
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
0. Back
> 1
Amount: 1000
Deposit successful.
> 2
Amount: 250
Withdrawal successful.
> 4
deposit: 1000.00
withdrawal: 250.00
```

Deposits and withdrawals with invalid amounts are refused and are not added to the transaction history.
