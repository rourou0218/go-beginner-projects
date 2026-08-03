package main

import "fmt"

func main() {
	totalReps := 0

	for set := 1; set <= 4; set++ {
		fmt.Println("第", set, "組")

		var reps int
		fmt.Println("這組做了幾下？")
		fmt.Scan(&reps)
		fmt.Println("這組做了", reps, "下")

		if reps >= 10 {
			fmt.Println("做得很棒棒呦")
		} else {
			fmt.Println("齁偷懶這樣長不出肌肉呦")
		}

		if set == 4 {
			fmt.Println("訓練完成")
		}
		totalReps += reps
		fmt.Println("目前總共做了", totalReps, "下")
	}
}
