package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

type Problem2B struct {
}

func (this *Problem2B) Test() {
	str := "12"
	res := this.IsSuperSusRangeMarker(str, 2)
	Log.Fatal("Early exit. %s is %t", str, res)
}

func (this *Problem2B) Solve() {
	Log.Info("Problem 21B solver beginning!")

	//this.Test()

	file, err := os.Open("source-data/input-day-02b.txt")
	if err != nil {
		Log.FatalError(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	checkSum := int64(0)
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
					str := strconv.Itoa(i)
					start := 1
					end := (len(str) / 2) + 1

					invalid := false
					for {
						if this.IsSuperSusRangeMarker(str, start) {
							Log.Error("Sus range marker %d %d", i, start)
							checkSum += int64(i)
							invalid = true
							break
						}
						if invalid {
							break
						}
						start++
						if start > end {
							break
						}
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

func (this *Problem2B) IsSuperSusRangeMarker(marker string, skip int) bool {
	if skip > len(marker)/2 {
		return false
	}

	log := marker == "1011" && false
	if log {
		Log.Error("Checking range marker %s with skip %d", marker, skip)
	}

	if (len(marker) % skip) != 0 {
		if log {
			Log.Error("Early exit")
		}
		return false
	}
	max := len(marker)
	for index, _ := range marker {
		if index >= max || index+skip >= max {
			Log.Error("Exit  range marker %s", marker)
			break
		}
		offset := index + skip
		for {
			if log {
				Log.Error("%d, %d", index, offset)
			}
			if marker[index] != marker[offset] {
				if log {
					Log.Error("FAIL 1 %d %d", index, offset)
				}
				return false
			}
			offset += skip
			if offset >= len(marker) {
				break
			}
		}

	}
	return true
}
