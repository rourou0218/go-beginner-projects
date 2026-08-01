package main

import "fmt"

func main() {
	bookings := []string{
		"09:00 小美",
		"10:00 小花",
		"11:00 小雅",
	}

	for _, booking := range bookings {
		fmt.Println(booking)
	}
}
