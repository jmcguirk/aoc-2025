package main

import (
	"bufio"
	"math"
	"os"
	"strings"
)

type Problem3B struct {
}

func (this *Problem3B) Solve() {
	Log.Info("Problem 3B solver beginning!")

	file, err := os.Open("source-data/input-day-03b.txt")
	if err != nil {
		Log.FatalError(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	checkSum := 0
	maxLen := 12
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			bestIndex := 0
			sum := 0
			for i := 0; i < maxLen; i++ {
				digit, nextIndex := this.FindBestNextDigit(line, bestIndex, maxLen-i)
				bestIndex = nextIndex + 1
				sum += digit * int(math.Pow10(maxLen-i-1))
			}

			checkSum += sum
		}
	}
	Log.Info("Problem 3A solver end! %d", checkSum)
}

func (this *Problem3B) FindBestNextDigit(baseString string, startIndex int, offset int) (int, int) {

	best := -1
	bestIndex := -1
	len := len(baseString)
	for index, char := range baseString {
		if index < startIndex {
			continue
		}
		if index+offset > len {
			break
		}
		val := int(char - '0')
		if val > best {
			best = val
			bestIndex = index
		}
	}
	return best, bestIndex
}

/*
func (this *Problem3B) Explore(baseString string, multiplier int, strIndex int) int {

	if strIndex == len(baseString) {
		return 0
	}
	if multiplier == 0 {
		return 1
	}
	thisVal := int(math.Pow10(multiplier)) * int(baseString[strIndex]-'0')

	// "Left" we include this number and continue our children
	leftSum := thisVal + this.Explore(baseString, multiplier-1, strIndex+1)
	// "Right we don't include this number and continue our children
	rightSum := -1
	if multiplier >= len(baseString)-strIndex+1 {
		rightSum = this.Explore(baseString, multiplier, strIndex+1)
	}

	Log.Error("Explore finished %d %d", leftSum, rightSum)
	if leftSum > rightSum {
		return leftSum
	}
	return rightSum
}*/
