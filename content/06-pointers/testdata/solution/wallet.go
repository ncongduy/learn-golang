package wallet

import (
	"errors"
	"fmt"
)

// Bitcoin is an amount of bitcoin.
type Bitcoin int

func (b Bitcoin) String() string {
	return fmt.Sprintf("%d BTC", b)
}

// Wallet holds bitcoin.
type Wallet struct {
	balance Bitcoin
}

// ErrInsufficientFunds means a withdrawal was bigger than the balance.
var ErrInsufficientFunds = errors.New("cannot withdraw, insufficient funds")

// Deposit adds amount to the wallet.
func (w *Wallet) Deposit(amount Bitcoin) {
	w.balance += amount
}

// Withdraw takes amount out of the wallet, unless there isn't enough.
func (w *Wallet) Withdraw(amount Bitcoin) error {
	if amount > w.balance {
		return ErrInsufficientFunds
	}
	w.balance -= amount
	return nil
}

// Balance returns how much is in the wallet.
func (w *Wallet) Balance() Bitcoin {
	return w.balance
}
