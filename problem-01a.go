package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

type Problem1A struct {
}

func (this *Problem1A) Solve() {
	Log.Info("Problem 1A solver beginning!")

	file, err := os.Open("source-data/input-day-01a.txt")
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
			mag = mag % 100
			if err != nil {
				Log.Error("Caught error while parsing mag: " + err.Error())
				continue
			}

			if dir == 'R' {
				dialFace += mag
				dialFace = dialFace % 100
			} else {
				newFace := dialFace - mag
				if newFace < 0 {
					//Log.Error("Face is negative")
					dialFace = 100 + newFace
				} else {
					dialFace = newFace
				}
			}
			Log.Error("%s - %d", line, dialFace)
			if dialFace == 0 {
				zerod++
			}
		}
	}

	Log.Info("Final dial face %d - zero count %d", dialFace, zerod)
}
