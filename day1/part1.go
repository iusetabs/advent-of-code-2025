package day1

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func getNumberFromLine(line string) int {
	number, _ := strconv.Atoi(line[1:])
	return number
}

func handleDialAdjustment(currentNumber int, adjustmentNumber int, adjustmentDirectionRune rune, minOfDial int, maxOfDial int) int {
	newNumber := currentNumber
	if adjustmentDirectionRune == 'L' {
		newNumber = (currentNumber - adjustmentNumber) % maxOfDial

	} else if adjustmentDirectionRune == 'R' {
		newNumber = (currentNumber + adjustmentNumber) % maxOfDial
	}
	if newNumber < minOfDial {
		newNumber = maxOfDial + newNumber
	}
	return newNumber
}

func PartOne(filename string) (int, int) {
	file, err := os.Open(filename)

	if err != nil {
		log.Fatal(err)
	}

	defer func(file *os.File) {
		err := file.Close()
		if err != nil {

		}
	}(file)

	scanner := bufio.NewScanner(file)

	minOfDial, maxOfDial, currentNumber, timesCurrentNumberWasZero := 0, 100, 50, 0

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		adjustmentNumber := getNumberFromLine(line)
		currentNumber = handleDialAdjustment(currentNumber, adjustmentNumber, rune(line[0]), minOfDial, maxOfDial)
		if currentNumber == 0 {
			timesCurrentNumberWasZero++
		}
	}

	fmt.Printf("The dial hit zero %d times\n", timesCurrentNumberWasZero)
	fmt.Printf("Final number on the dial: %d\n", currentNumber)

	return timesCurrentNumberWasZero, currentNumber
}
