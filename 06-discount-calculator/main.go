package main

import "fmt"

func main() {
	var price int
	fmt.Println("請輸入消費金額")
	fmt.Scan(&price)
	if price >= 2000 {
		discountprice := price * 90 / 100
		fmt.Println("優惠後金額：", discountprice)
	} else if price >= 1000 {
		discountprice := price * 95 / 100
		fmt.Println("優惠後金額：", discountprice)
	} else {
		fmt.Println("未達折扣門檻")
	}
}
