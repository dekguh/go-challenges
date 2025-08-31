package challenges

import "fmt"

type BankAccountShape interface {
	GetBalance() float64
	GetBankDetail()
	TopupBalance(amount float64)
}

type BankAccount struct {
	Balance     float64
	NameAccount string
	Level       string
}

func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}

func (b *BankAccount) GetBankDetail() {
	fmt.Println(b.NameAccount, b.Level)
}

func (b *BankAccount) TopupBalance(amount float64) {
	b.Balance += amount
}

func NewBankAccount(name string, level string, balance float64) BankAccount {
	return BankAccount{
		Balance:     balance,
		NameAccount: name,
		Level:       level,
	}
}

func BankSystem() {
	bankAccountKadek := NewBankAccount("Kadek", "Silver", 0)
	bankAccountKurni := NewBankAccount("Kurni", "Gold", 0)

	fmt.Println(bankAccountKadek.GetBalance())
	bankAccountKadek.GetBankDetail()
	bankAccountKadek.TopupBalance(200)
	fmt.Println(bankAccountKadek.GetBalance())

	fmt.Println(bankAccountKurni.GetBalance())
	bankAccountKurni.GetBankDetail()
	bankAccountKurni.TopupBalance(400)
	fmt.Println(bankAccountKurni.GetBalance())

	if bankAccountKadek.GetBalance() > bankAccountKurni.GetBalance() {
		fmt.Println("Kadek has more balance than Kurni")
	} else {
		fmt.Println("Kurni has more balance than Kadek")
	}
}
