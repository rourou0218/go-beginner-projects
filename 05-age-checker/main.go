package main

import "fmt"

func main() {
	var age int

	fmt.Print("請輸入年齡：")
	fmt.Scan(&age)

	if age >= 18 {
		fmt.Println("成年")
	}
}
