package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

type Problem2A struct {
}

func (this *Problem2A) Solve() {
	Log.Info("Problem 21A solver beginning!")

	file, err := os.Open("source-data/input-day-02a-test.txt")
	if err != nil {
		Log.FatalError(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	checkSum := 0
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			ranges := strings.Split(line, ",")
			for _, rangeRaw := range ranges {
				rangeSplit := strings.Split(rangeRaw, "-")
				rangeLowerS := strings.TrimSpace(rangeSplit[0])
				rangeLower, err := strconv.Atoi(rangeLowerS)
				if err != nil {
					Log.FatalError(err)
				}
				rangeUpperS := strings.TrimSpace(rangeSplit[1])
				rangeUpper, err := strconv.Atoi(rangeUpperS)
				if err != nil {
					Log.FatalError(err)
				}
				i := rangeLower
				for {
					if this.IsSusRangeMarker(strconv.Itoa(i)) {
						Log.Error("Invalid range marker %d", i)
						checkSum += i
					}
					i++
					if i > rangeUpper {
						break
					}
				}
			}
		}
	}
	Log.Info("Solver completed - checking sum of all ranges %d", checkSum)
}

func (this *Problem2A) IsSusRangeMarker(marker string) bool {

	if len(marker)%2 != 0 {
		return false
	}
	start := 0
	middle := len(marker) / 2

	for {
		if marker[start] != marker[middle] {
			return false
		}
		start++
		middle++
		if middle >= len(marker) {
			break
		}
	}
	return true
}
