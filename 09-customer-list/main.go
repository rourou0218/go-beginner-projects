package main

import "fmt"

func main() {
	sports := []string{"深蹲", "硬舉", "臥推"}
	sports = append(sports, "引體向上")

	for index, sport := range sports {
		fmt.Println(index+1, sport)
	}
}
