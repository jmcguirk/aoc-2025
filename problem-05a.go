package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

type Problem5A struct {
	RangeId int
}

func (this *Problem5A) Solve() {
	Log.Info("Problem 5A solver beginning!")

	file, err := os.Open("source-data/input-day-05a.txt")
	if err != nil {
		Log.FatalError(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	didProcessRanges := false
	ranges := make([]*Range, 0)
	values := make([]int, 0)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			if !didProcessRanges { // We are still processing ranges
				lineParts := strings.Split(line, "-")
				rng := &Range{}
				min, err := strconv.Atoi(lineParts[0])
				if err != nil {
					Log.FatalError(err)
				}
				max, err := strconv.Atoi(lineParts[1])
				if err != nil {
					Log.FatalError(err)
				}
				rng.Min = min
				rng.Max = max
				rng.RangeId = this.AssignRangeId()
				ranges = append(ranges, rng)
			} else { // we processed the ranges
				val, err := strconv.Atoi(line)
				if err != nil {
					Log.FatalError(err)
				}
				values = append(values, val)
			}
		} else {
			didProcessRanges = true
		}
	}

	ranges = this.ConsolidateRanges(ranges)
	goodVals := 0
	for _, val := range values {
		foundInRange := false
		for _, rng := range ranges {
			if rng.Min <= val && val <= rng.Max {
				foundInRange = true
				break
			}
		}
		if foundInRange {
			goodVals += 1
		}
	}
	Log.Info("Found %d good values", goodVals)
}

func (this *Problem5A) AssignRangeId() int {
	this.RangeId++
	return this.RangeId
}

func (this *Problem5A) ConsolidateRanges(rngs []*Range) []*Range {
	return rngs
}

type Range struct {
	Min     int
	Max     int
	RangeId int
}
