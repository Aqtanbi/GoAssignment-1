package bank

import (
	"errors"
	"fmt"
)

type Transaction struct {
	Type    string
	Amount  float64
	Balance float64
}
type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

func (b *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("Amount must be greater than 0")
	}
	b.Balance += amount
	b.Transactions = append(b.Transactions, Transaction{
		Type:    "Deposit",
		Amount:  amount,
		Balance: b.Balance,
	})
	return nil
}

func (b *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("Amount must be greater than 0")
	}
	if amount > b.Balance {
		return errors.New("Amount must be greater than Balance")
	}
	b.Balance -= amount
	b.Transactions = append(b.Transactions, Transaction{
		Type:    "Withdraw",
		Amount:  amount,
		Balance: b.Balance,
	})
	return nil
}
func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}
func (b *BankAccount) TransactionHistory() {
	for _, tr := range b.Transactions {
		fmt.Printf("Transaction type: %s | Amount: %d | Balance: %d", tr.Type, tr.Amount, tr.Balance)
	}
}

func BankMenu() {
	acc := &BankAccount{
		AccountNumber: "KZ123456789",
		HolderName:    "Student User",
		Balance:       0,
		Transactions:  make([]Transaction, 0),
	}

	for {
		fmt.Println("\n1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction history")
		fmt.Println("0. Back")

		var choice int
		if _, err := fmt.Scan(&choice); err != nil {
			fmt.Println("Invalid input")
			continue
		}

		switch choice {
		case 0:
			return
		case 1:
			var amount float64
			fmt.Print("Deposit amount: ")
			if _, err := fmt.Scan(&amount); err != nil {
				fmt.Println("Invalid amount")
				continue
			}
			if err := acc.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Deposited %.2f. Balance: %.2f\n", amount, acc.GetBalance())
			}
		case 2:
			var amount float64
			fmt.Print("Withdraw amount: ")
			if _, err := fmt.Scan(&amount); err != nil {
				fmt.Println("Invalid amount")
				continue
			}
			if err := acc.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Withdraw %.2f. Balance: %.2f\n", amount, acc.GetBalance())
			}
		case 3:
			fmt.Printf("Balance: %.2f\n", acc.GetBalance())
		case 4:
			if len(acc.Transactions) == 0 {
				fmt.Println("No transactions yet.")
				continue
			}
			for i, tx := range acc.Transactions {
				fmt.Printf("%d. %s %.2f (balance: %.2f)\n", i+1, tx.Type, tx.Amount, tx.Balance)
			}
		default:
			fmt.Println("Invalid option")
		}
	}
}
