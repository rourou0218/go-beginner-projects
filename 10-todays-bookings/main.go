package main

import "fmt"

func main() {
	sports := []string{"深蹲 40kg", "硬舉 50kg", "臥推 30kg"}
	sports = append(sports, "引體向上")

	for index, sport := range sports {
		fmt.Println(index+1, sport)
	}
}
