package bowling

import "fmt"

/*
Core Concepts of Bowling
Objective of Game:Roll the ball to knock down pin as much as possible. Total 10 pins available.
Frame : We can consider this as chances, each frame has two balls to roll.
Spare : We roll two balls, knock all pins, get 10 points + whatever we get from the next 1st roll in next frame as bonus
Strike : All pins are down by 1 roll, getting 10 points + whatever we get from the next frame
*/

const (
	maxpins       = 10
	maxframes     = 10
	rollsPerFrame = 2
)

func BowlingScore(rolls []int) (int, error) {

	// error case
	if err := isValidScore(rolls); err != nil {
		return 0, err
	}

	// iterate through frames 10 times
	indexScore, totalScore := 0, 0
	for frame := 0; frame < maxframes && indexScore < len(rolls); frame++ {

		switch {
		case isStrike(rolls, indexScore):
			totalScore += maxpins + calculateScore(rolls, indexScore+1, 2) // the whole frame(2 rolls) can be added as bonus
			indexScore++
		case isSpare(rolls, indexScore):
			totalScore += maxpins + calculateScore(rolls, indexScore+2, 1) // 1st roll in next frame can be added as bonus
			indexScore += rollsPerFrame
		default:
			totalScore += calculateScore(rolls, indexScore, 2) // basic score for below 10 for 2 rolls
			indexScore += rollsPerFrame
		}
	}
	return totalScore, nil
}

func isValidScore(rolls []int) error {
	for index, score := range rolls {
		if score < 0 || score > maxpins {
			return fmt.Errorf("invalid score %v at %v index", score, index)
		}
	}
	return nil
}

func isStrike(rolls []int, indexScore int) bool {
	return rolls[indexScore] == maxpins
}

func isSpare(rolls []int, indexScore int) bool {
	return indexScore+1 < len(rolls) && rolls[indexScore]+rolls[indexScore+1] == maxpins
}

func calculateScore(rolls []int, indexScore int, countUpto int) int {

	sum := 0
	for idx := range countUpto {
		if indexScore+idx < len(rolls) {
			sum += rolls[indexScore+idx]
		}
	}

	return sum
}
