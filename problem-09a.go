package main

import (
	"bufio"
	"math"
	"os"
	"strconv"
	"strings"
)

type Problem9A struct {
}

func (this *Problem9A) Solve() {
	Log.Info("Problem 9A solver beginning!")

	file, err := os.Open("source-data/input-day-09a.txt")
	if err != nil {
		Log.FatalError(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	vectors := make([]*IntVec2, 0)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			lineParts := strings.Split(line, ",")
			x, _ := strconv.Atoi(lineParts[0])
			y, _ := strconv.Atoi(lineParts[1])
			vectors = append(vectors, &IntVec2{x, y})
		}
	}
	maxArea := -1
	for i, vectorA := range vectors {
		for j := i + 1; j < len(vectors); j++ {
			vectorB := vectors[j]
			dX := int(math.Abs(float64(vectorA.X-vectorB.X))) + 1
			dY := int(math.Abs(float64(vectorA.Y-vectorB.Y))) + 1
			area := dX * dY
			if area > maxArea {
				Log.Error("New max area discovered %d - %s, %s", area, vectorA.ToString(), vectorB.ToString())
				maxArea = area
			}
		}
	}
	Log.Info("Problem 9A solver end max area is %d", maxArea)
}
