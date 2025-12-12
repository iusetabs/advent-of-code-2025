package day1

import (
	"testing"

	"github.com/iusetabs/advent-of-code-2025/day1"
)

func TestSample(t *testing.T) {
	expectedLastNumber, expectedTimesZero := 32, 3
	filename, inputDescription := "../sample.txt", "sample input"

	timesCurrentNumberWasZero, currentNumber := day1.PartOne(filename)
	if currentNumber != expectedLastNumber {
		t.Errorf("For the %s, expected last number to be %d but got %d", inputDescription, expectedLastNumber, currentNumber)
	}
	if timesCurrentNumberWasZero != expectedTimesZero {
		t.Errorf("For the %s, expected times current number was zero to be %d but got %d", inputDescription, expectedTimesZero, timesCurrentNumberWasZero)
	}
}

func TestInput(t *testing.T) {
	expectedLastNumber, expectedTimesZero := 22, 1034
	filename, inputDescription := "../input.txt", "part one input"

	timesCurrentNumberWasZero, currentNumber := day1.PartOne(filename)
	if currentNumber != expectedLastNumber {
		t.Errorf("For the %s, expected last number to be %d but got %d", inputDescription, expectedLastNumber, currentNumber)
	}
	if timesCurrentNumberWasZero != expectedTimesZero {
		t.Errorf("For the %s, expected times current number was zero to be %d but got %d", inputDescription, expectedTimesZero, timesCurrentNumberWasZero)
	}
}
