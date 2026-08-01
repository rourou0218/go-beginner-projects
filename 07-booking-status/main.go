package main

import "fmt"

func main() {
	var hour int

	fmt.Print("請輸入時段（0～23）：")
	fmt.Scan(&hour)

	isBooked := hour == 14

	if isBooked {
		fmt.Println("此時段已預約")
	} else {
		fmt.Println("預約成功")
	}
}
