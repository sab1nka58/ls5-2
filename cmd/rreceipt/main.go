package main

import (
	"fmt"
	"ls5-2/internal"
	"ls5-2/internal/commission"
	"strings"
)

func main() {
	var name1 string
	var surname1 string
	var name2 string
	var surname2 string
	var card string
	var sum int
	var comm int
	var cardType int

	fmt.Print("Имя отправителя: ")
	fmt.Scan(&name1)
	fmt.Print("Фамилия отправителя: ")
	fmt.Scan(&surname1)
	fmt.Print("Имя получателя: ")
	fmt.Scan(&name2)
	fmt.Print("Фамилия получателя: ")
	fmt.Scan(&surname2)

	for {
		fmt.Print("Номер карты получателя: ")
		fmt.Scanln(&card)

		if len(card) == 16 {
			break
		}

		fmt.Println("❌ Неверный номер карты! Кол-во цифр должно быть 16")
	}
	fmt.Print("Введите сумму:")
	fmt.Scan(&sum)
	for {
		if sum >= 500 || sum <= 15000000 {
			break
		}
		fmt.Println(" Неверная сумма! Минимум 500, максимум 15000000")
	}

	fmt.Print("Alif карта? (1-да/0-нет):")
	fmt.Scan(&cardType)
	if cardType == 0 {
		comm = commission.OtherCard(sum)
	} else {
		comm = commission.AlifCard(sum)
	}
	total := sum + comm

	transactionID := internal.Transaction()
	dateTime := internal.Data()

	fmt.Println("\n========= Электронный чек =========")
	fmt.Println("Отправитель:      ", strings.ToUpper(name1), strings.ToUpper(surname1))
	fmt.Println("Получатель:       ", strings.ToUpper(name2), strings.ToUpper(surname2))
	fmt.Println("Номер транзакции: ", transactionID)
	fmt.Println("Счет зачисления:  ", "UZCARD**"+card[12:16])
	fmt.Println("Сумма:            ", sum, "сум")
	fmt.Println("Дата и время:     ", dateTime)
	fmt.Println("Сумма:            ", sum, "сум")
	fmt.Println("Комиссия:         ", comm, "сум")
	fmt.Println("Итого:            ", total, "сум")
	fmt.Println("AO ALIF TECH Лицензия ЦБ РУз № 000010")
	fmt.Println("Статус:            Исполнено")
	fmt.Println("====================================")
}
