package main

import "fmt"

func main() {
	var amount int

	fmt.Print("請輸入金額：")
	fmt.Scan(&amount)

	if amount >= 3000 {
		discountedAmount := amount * 95 / 100
		fmt.Println("95折")
		fmt.Println("優惠後：", discountedAmount)
	} else {
		fmt.Println("未達折扣門檻")
		fmt.Println("應付金額：", amount)
	}
}
