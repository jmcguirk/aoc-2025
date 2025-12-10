package main

import (
	"bufio"
	"os"
	"strings"
)

type Problem7A struct {
}

func (this *Problem7A) Solve() {
	Log.Info("Problem 7A solver beginning!")

	file, err := os.Open("source-data/input-day-07a.txt")
	if err != nil {
		Log.FatalError(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	canonicalGrid := &IntegerGrid2D{}
	canonicalGrid.Init()
	row := 0
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line != "" {
			for i, char := range line {
				canonicalGrid.SetValue(i, row, int(char))
			}
			row++
		}
	}
	Log.Info("\n%s", canonicalGrid.PrintAscii())

	xMin := canonicalGrid.MinRow()
	xMax := canonicalGrid.MaxRow()

	yMin := canonicalGrid.MinCol()
	yMax := canonicalGrid.MaxCol()

	frontier := make([]*IntVec2, 0)

	for j := yMin; j <= yMax; j++ {
		for i := xMin; i <= xMax; i++ {
			if canonicalGrid.GetValue(i, j) == 'S' {
				next := &IntVec2{}
				next.Y = j
				next.X = i
				frontier = append(frontier, next)
			}
		}
	}
	splits := 0
	nextGrid := canonicalGrid.Clone()
	for {
		//Log.Info("%d", len(frontier))
		if len(frontier) == 0 {
			break
		}
		nextFrontier := make([]*IntVec2, 0)
		newGrid := nextGrid.Clone()
		for _, next := range frontier {
			belowY := next.Y + 1
			if belowY <= yMax {

				if newGrid.GetValue(next.X, belowY) == '.' { // Empty space, just traverse it
					newGrid.SetValue(next.X, belowY, int('|'))
					nextV := &IntVec2{}
					nextV.Y = belowY
					nextV.X = next.X
					nextFrontier = append(nextFrontier, nextV)
				} else if newGrid.GetValue(next.X, belowY) == '^' { // Splitter encountered
					leftX := next.X - 1
					rightX := next.X + 1
					splits++
					if newGrid.GetValue(leftX, belowY) == '.' { // Left is empty, fill that
						newGrid.SetValue(leftX, belowY, int('|'))
						nextV := &IntVec2{}
						nextV.Y = belowY
						nextV.X = leftX
						nextFrontier = append(nextFrontier, nextV)
					}
					if newGrid.GetValue(rightX, belowY) == '.' { // Left is empty, fill that
						newGrid.SetValue(rightX, belowY, int('|'))
						nextV := &IntVec2{}
						nextV.Y = belowY
						nextV.X = rightX
						nextFrontier = append(nextFrontier, nextV)
					}
				}
			}
		}
		nextGrid = newGrid
		frontier = nextFrontier
	}

	Log.Info("\n%s", nextGrid.PrintAscii())
	Log.Info("Recorded %d splits", splits)
}
