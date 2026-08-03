package main

import "fmt"

func main() {
	var age int
	fmt.Println("請輸入年齡：")
	fmt.Scan(&age)
	if age >= 18 {
		fmt.Println("成年")
	} else if age >= 13 {
		fmt.Println("青少年")
	} else {
		fmt.Println("兒童")
	}
}
