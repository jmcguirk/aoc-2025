package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

type Problem1B struct {
}

func (this *Problem1B) Solve() {
	Log.Info("Problem 1B solver beginning!")

	file, err := os.Open("source-data/input-day-01b.txt")
	if err != nil {
		Log.FatalError(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	dialFace := 50
	zerod := 0
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			dir := line[0]
			magstr := line[1:]
			mag, err := strconv.Atoi(magstr)
			if err != nil {
				Log.Error("Caught error while parsing mag: " + err.Error())
				continue
			}
			if dir == 'R' {
				newFace := dialFace + mag

				if newFace >= 100 {
					zerod = zerod + (newFace / 100)
				}
				dialFace = newFace % 100
			} else {
				remainingMag := mag
				firstSpin := true
				startedOnZero := false
				if dialFace == 0 {
					startedOnZero = true
				}
				for {
					thisMag := 100
					if remainingMag < 100 {
						thisMag = remainingMag
						remainingMag = 0
					} else {
						remainingMag = remainingMag - 100
					}
					newFace := dialFace - thisMag
					if newFace < 0 {
						//Log.Error("Face is negative")

						if !startedOnZero || !firstSpin {
							zerod++
						}
						dialFace = 100 + newFace

					} else {
						dialFace = newFace
						if newFace == 0 {
							zerod++
						}
					}
					firstSpin = false
					if remainingMag == 0 {
						break
					}
				}

			}
			//Log.Error("%s - %d", line, dialFace)
		}
	}
	Log.Info("Final dial face %d - zero count %d", dialFace, zerod)
}
