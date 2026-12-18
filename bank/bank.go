package bank

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Transaction records one successful account operation.
type Transaction struct {
	Type   string
	Amount float64
}

// BankAccount stores account information and successful transactions.
type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

// NewBankAccount creates an empty account with the supplied identity.
func NewBankAccount(accountNumber, holderName string) *BankAccount {
	return &BankAccount{
		AccountNumber: accountNumber,
		HolderName:    holderName,
		Transactions:  make([]Transaction, 0),
	}
}

// Deposit adds a positive amount to the balance and records the operation.
func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be greater than 0")
	}

	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{Type: "deposit", Amount: amount})
	return nil
}

// Withdraw removes an amount that is positive and no larger than the balance.
func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdrawal amount must be greater than 0")
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient balance")
	}

	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{Type: "withdrawal", Amount: amount})
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

// RunMenu starts the console menu for the bank exercise.
func RunMenu() {
	account := NewBankAccount("A-001", "Assignment Student")
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("=== Bank ===")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction history")
		fmt.Println("0. Back")

		choice, ok := readChoice(reader)
		if !ok {
			fmt.Println("Please enter a number.")
			continue
		}

		switch choice {
		case 0:
			return
		case 1:
			processDeposit(reader, account)
		case 2:
			processWithdrawal(reader, account)
		case 3:
			fmt.Printf("Balance: %.2f\n", account.GetBalance())
		case 4:
			printHistory(account)
		default:
			fmt.Println("Unknown option.")
		}

		fmt.Println()
	}
}

func readChoice(reader *bufio.Reader) (int, bool) {
	line, err := reader.ReadString('\n')
	if err != nil && len(line) == 0 {
		return 0, false
	}

	choice, err := strconv.Atoi(strings.TrimSpace(line))
	return choice, err == nil
}

func readAmount(reader *bufio.Reader) (float64, bool) {
	line, err := reader.ReadString('\n')
	if err != nil && len(line) == 0 {
		return 0, false
	}

	amount, err := strconv.ParseFloat(strings.TrimSpace(line), 64)
	return amount, err == nil
}

func processDeposit(reader *bufio.Reader, account *BankAccount) {
	fmt.Print("Amount: ")
	amount, ok := readAmount(reader)
	if !ok {
		fmt.Println("Error: enter a valid number")
		return
	}
	if err := account.Deposit(amount); err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Deposit successful.")
}

func processWithdrawal(reader *bufio.Reader, account *BankAccount) {
	fmt.Print("Amount: ")
	amount, ok := readAmount(reader)
	if !ok {
		fmt.Println("Error: enter a valid number")
		return
	}
	if err := account.Withdraw(amount); err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Withdrawal successful.")
}

func printHistory(account *BankAccount) {
	if len(account.Transactions) == 0 {
		fmt.Println("No successful transactions.")
		return
	}

	for _, transaction := range account.Transactions {
		fmt.Printf("%s: %.2f\n", transaction.Type, transaction.Amount)
	}
}
