package main

import "fmt"

func main() {
	var name string
	var phone string
	var service string

	fmt.Print("請輸入姓名：")
	fmt.Scan(&name)

	fmt.Print("請輸入電話：")
	fmt.Scan(&phone)

	fmt.Print("請輸入服務：")
	fmt.Scan(&service)

	fmt.Println("-------")
	fmt.Println("姓名：", name)
	fmt.Println("電話：", phone)
	fmt.Println("服務：", service)
}
