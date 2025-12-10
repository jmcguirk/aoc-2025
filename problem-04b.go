package main

import (
	"bufio"
	"os"
	"strings"
)

type Problem4B struct {
}

func (this *Problem4B) Solve() {
	Log.Info("Problem 4B solver beginning!")

	file, err := os.Open("source-data/input-day-04b.txt")
	if err != nil {
		Log.FatalError(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	checkSum := 0
	x := 0
	y := 0
	grid := &IntegerGrid2D{}
	grid.Init()
	checkGrid := IntegerGrid2D{}
	checkGrid.Init()
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			//Log.Error(line)
			for _, char := range line {
				if char == '.' {
					grid.SetValue(x, y, 0)

				} else if char == '@' {
					grid.SetValue(x, y, 1)
				}
				checkGrid.SetValue(x, y, 0)
				x++
			}
			x = 0
			y++
		}

	}

	for {
		nextGrid := grid.Clone()
		numReduce := 0
		xMin := grid.MinRow()
		xMax := grid.MaxRow()

		yMin := grid.MinCol()
		yMax := grid.MaxCol()

		tar := 4

		for j := yMin; j <= yMax; j++ {
			for i := xMin; i <= xMax; i++ {
				x := i
				y := j
				log := false
				if y == 0 && x == 2 {
					log = true
				}
				if grid.GetValue(x, y) == 0 {
					continue
				}
				numNeighbors := 0
				for n := -1; n <= 1; n++ {
					for m := -1; m <= 1; m++ {
						if n == 0 && m == 0 {
							continue
						}
						dX := x + n
						dY := y + m
						if grid.GetValue(dX, dY) > 0 {
							numNeighbors++
						}
					}
				}
				if log {
					//Log.Info("Found %d neighbors at %d, %d", numNeighbors, x, y)
				}
				if numNeighbors < tar {
					checkSum++
					checkGrid.SetValue(x, y, 1)
					nextGrid.SetValue(x, y, 0)
					numReduce++
				}
			}
		}
		if numReduce == 0 {
			break
		}
		grid = nextGrid
	}

	//Log.Info("\n%s", checkGrid.PrintAscii())
	Log.Info("Problem 4B solver end! %d", checkSum)
}
