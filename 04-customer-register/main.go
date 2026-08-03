package main

import "fmt"

func main() {
	var name string
	fmt.Println("請輸入名字")
	fmt.Scan(&name)
	fmt.Println("你好", name)
}
