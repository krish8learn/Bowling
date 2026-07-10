package main

import (
	"Bowling/bowling"
	"fmt"
)

func main() {
	rolls := []int{5, 3, 10, 4, 6} // total => 38
	result, err := bowling.BowlingScore(rolls)
	if err != nil {
		fmt.Println("unable to calculate score due to invalid input: ", err)
	}

	fmt.Println("your score:", result)
}
