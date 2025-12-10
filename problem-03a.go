package main

import (
	"bufio"
	"os"
	"strings"
)

type Problem3A struct {
}

func (this *Problem3A) Solve() {
	Log.Info("Problem 1A solver beginning!")

	file, err := os.Open("source-data/input-day-03a.txt")
	if err != nil {
		Log.FatalError(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	checkSum := 0
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			best := -1
			for i, v := range line {
				for j, v2 := range line {
					if j <= i {
						continue
					}
					vi := int(v - '0')
					vi2 := int(v2 - '0')
					sum := (vi * 10) + vi2
					if sum > best {
						best = sum
					}
				}

			}
			//Log.Error("%d", best)
			checkSum += best
		}
	}
	Log.Info("Problem 3A solver end! %d", checkSum)
}
