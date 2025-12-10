package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

type Problem5B struct {
	RangeId int
}

func (this *Problem5B) Solve() {
	Log.Info("Problem 5B solver beginning!")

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

	startLen := len(ranges)
	ranges = this.ConsolidateRanges(ranges)
	Log.Info("Merged %d ranges to %d", startLen, len(ranges))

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
	Log.Info("Sanity check - found %d good values", goodVals)
	checkSum := 0
	for _, rng := range ranges {
		checkSum += rng.Max - rng.Min + 1
	}
	//357608232770595 Too low
	Log.Info("Final range sum %d", checkSum)
}

func (this *Problem5B) AssignRangeId() int {
	this.RangeId++
	return this.RangeId
}

func (this *Range) Clone() *Range {
	cpy := &Range{}
	cpy.Min = this.Min
	cpy.Max = this.Max
	return cpy
}

func (this *Problem5B) Consolidate(a *Range, b *Range) *Range {
	if a.Max < b.Min {
		return nil
	}
	if b.Max < a.Min {
		return nil
	}
	merged := &Range{}
	merged.Min = MinInt(a.Min, b.Min)
	merged.Max = MaxInt(a.Max, b.Max)
	merged.RangeId = this.AssignRangeId()
	return merged
}

func (this *Problem5B) ConsolidateRanges(rngs []*Range) []*Range {
	didConsolidateRange := false
	workingSet := make([]*Range, 0)
	workingSet = append(workingSet, rngs...)
	for {
		for _, left := range workingSet {
			for _, right := range workingSet {
				if left.RangeId == right.RangeId {
					continue
				}
				newRange := this.Consolidate(left, right)
				if newRange != nil {
					newSet := make([]*Range, 0)
					newSet = append(newSet, newRange)
					for _, rest := range workingSet {
						if rest.RangeId != left.RangeId && rest.RangeId != right.RangeId {
							newSet = append(newSet, rest)
						}
					}
					workingSet = newSet
					didConsolidateRange = true
					break
				}
			}
			if didConsolidateRange {
				break
			}
		}
		if !didConsolidateRange {
			break
		}
		didConsolidateRange = false
	}
	return workingSet
}
