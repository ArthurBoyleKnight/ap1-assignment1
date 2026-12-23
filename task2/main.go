package main

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
)

type Money int

func (m Money) String() string {
	sign := ""
	n := int(m)
	if n < 0 {
		sign, n = "-", -n
	}
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + " " + s[i:]
	}
	return sign + s + " KZT"
}

const MaxBooks = 3
const FinePerDay Money = 100

type Account struct {
	Name     string
	Borrowed []int
	Fines    Money
}

func (a *Account) Borrow(id int) error {
	if a.Fines > 0 {
		return fmt.Errorf("%s has unpaid fines of %v", a.Name, a.Fines)
	}
	if len(a.Borrowed) >= MaxBooks {
		return fmt.Errorf("%s has reached the limit of %d books", a.Name, MaxBooks)
	}
	if slices.Contains(a.Borrowed, id) {
		return fmt.Errorf("book %d is already borrowed by %s", id, a.Name)
	}
	a.Borrowed = append(a.Borrowed, id)
	return nil
}

func (a *Account) Return(id, daysLate int) error {
	i := slices.Index(a.Borrowed, id)
	if i < 0 {
		return fmt.Errorf("%s has not borrowed book %d", a.Name, id)
	}
	a.Borrowed = slices.Delete(a.Borrowed, i, i+1)
	a.Fines += Money(daysLate) * FinePerDay
	return nil
}

func (a *Account) Pay(amount Money) (change Money, err error) {
	if amount <= 0 {
		return 0, errors.New("amount must be positive")
	}
	if amount > a.Fines {
		change = amount - a.Fines
		a.Fines = 0
		return change, nil
	}
	a.Fines -= amount
	return 0, nil
}

func (a Account) String() string {
	return fmt.Sprintf("%s: %d book(s) %v, fines %v", a.Name, len(a.Borrowed), a.Borrowed, a.Fines)
}

func printError(err error) {
	if err != nil {
		fmt.Println("error:", err)
	}
}

func main() {
	fmt.Println(Money(1250000), "|", Money(-500), "|", Money(0), "|", Money(999))

	a := &Account{Name: "Aruzhan"}
	for _, id := range []int{101, 205, 101, 310, 412} {
		printError(a.Borrow(id))
	}
	fmt.Println(a)

	printError(a.Return(205, 4))
	printError(a.Return(999, 0))
	fmt.Println(a)

	printError(a.Borrow(500))
	for _, amount := range []Money{300, 1000} {
		change, err := a.Pay(amount)
		fmt.Printf("paid %v, change: %v %v\n", amount, change, err)
	}
	printError(a.Borrow(500))
	fmt.Println(a)
}