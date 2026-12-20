package main

import (
	"errors"
	"fmt"
)

var ErrInvalidAmount = errors.New("неверная сумма")

type Account struct {
	balance int
}
type InsufficientFundsError struct {
	balance, request int
}

func (e InsufficientFundsError) Error() string {
	return fmt.Sprintf("недостаточно средств, было запрошено %d - баланс: %d", e.request, e.balance)
}

func (a *Account) Deposit(amount int) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	a.balance += amount
	return nil
}
func (a *Account) Withdraw(ammount int) error {
	if ammount <= 0 {
		return ErrInvalidAmount
	}
	if ammount <= a.balance {
		a.balance -= ammount
		return nil
	}
	return InsufficientFundsError{a.balance, ammount}
}

func transfer(from, to *Account, amount int) error {
	errwth := from.Withdraw(amount)
	if errwth != nil {
		return fmt.Errorf("попытка перевода: %w", errwth)
	}
	errdps := to.Deposit(amount)
	if errdps != nil {
		return fmt.Errorf("попытка получения перевода: %w", errdps)
	}
	return nil
}

func payRent(a *Account, ammount int) error {
	err := a.Withdraw(ammount)
	if err != nil {
		return fmt.Errorf("оплата аренды: %w", err)
	}
	return nil
}
func average(nums []int) (float64, error) {
	if len(nums) == 0 {
		return 0, errors.New("пустой слайс")
	}
	total := 0

	for _, num := range nums {
		total += num
	}
	result := float64(total) / float64(len(nums))

	return result, nil
}

func main() {
	user1 := Account{300}
	user2 := Account{200}
	transfer(&user1, &user2, 200)
	fmt.Println(user1, user2)
	var target InsufficientFundsError
	user3 := Account{200}
	user4 := Account{300}
	err := transfer(&user3, &user4, 300)
	if errors.As(err, &target) {
		fmt.Printf("не хватило:%d запрошено %d, баланс %d", target.request-target.balance, target.request, target.balance)
	}
	err1 := transfer(&user1, &user2, -5)
	if errors.Is(err1, ErrInvalidAmount) {
		fmt.Println("ошибка совпала")
	} else {
		fmt.Println("другая ошибка")
	}

}
