package main

import (
	"bufio"
	"math"
	"os"
	"strconv"
	"strings"
)

type Problem9BPolygon struct {
}

func (this *Problem9BPolygon) Solve() {
	Log.Info("Problem 9B solver beginning!")

	file, err := os.Open("source-data/input-day-09b.txt")
	if err != nil {
		Log.FatalError(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	vectors := make([]IntVec2, 0)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			lineParts := strings.Split(line, ",")
			x, _ := strconv.Atoi(lineParts[0])
			y, _ := strconv.Atoi(lineParts[1])
			vectors = append(vectors, IntVec2{x, y})
		}
	}

	polygonSize := len(vectors)

	grid := &IntegerGrid2D{}
	grid.Init()

	for i, vector := range vectors {
		grid.SetValue(vector.X, vector.Y, int('#'))
		if i < len(vectors)-1 {
			this.DrawLine(vector, vectors[i+1], grid)
		}
	}
	this.DrawLine(vectors[len(vectors)-1], vectors[0], grid)

	debug := false
	bestArea := -1
	for i, vectorA := range vectors {
		for j := i + 1; j < len(vectors); j++ {
			vectorB := vectors[j]
			dX := int(math.Abs(float64(vectorA.X-vectorB.X))) + 1
			dY := int(math.Abs(float64(vectorA.Y-vectorB.Y))) + 1
			naiveArea := dX * dY
			if naiveArea > bestArea || bestArea == -1 || true {
				//calculatedArea := -1
				var debugGrid *IntegerGrid2D
				if debug {
					debugGrid = grid.Clone()
					debugGrid.SetValue(vectorA.X, vectorA.Y, int('$'))
					debugGrid.SetValue(vectorB.X, vectorB.Y, int('$'))
				}
				corners := make([]IntVec2, 0)
				corners = append(corners, IntVec2{vectorA.X, vectorA.Y})
				corners = append(corners, IntVec2{vectorA.X, vectorB.Y})
				corners = append(corners, IntVec2{vectorB.X, vectorB.Y})
				corners = append(corners, IntVec2{vectorB.X, vectorA.Y})
				cornersInPolygon := true
				for _, corner := range corners {
					if !IsInsidePolygon(vectors, polygonSize, corner) {
						if debug {
							Log.Error("Excluding %d,%d %d.%d because their corners were not on the polygon", vectorA.X, vectorA.Y, vectorB.X, vectorB.Y)
							Log.Error("\n%s", debugGrid.PrintAscii())
						}
						cornersInPolygon = false
						break
					}
				}
				if cornersInPolygon {
					minX := MinInt(vectorA.X, vectorB.X)
					maxX := MaxInt(vectorA.X, vectorB.X)

					minY := MinInt(vectorA.Y, vectorB.Y)
					maxY := MaxInt(vectorA.Y, vectorB.Y)

					point := IntVec2{}
					perimeterValid := true
					// Bottom
					for n := minX; n <= maxX; n++ {
						point.X = n
						point.Y = maxY
						if debug {
							//debugGrid.SetValue(point.X, point.Y, int('B'))
						}
						if !IsInsidePolygon(vectors, polygonSize, point) {
							if debug {
								Log.Error("Excluding %d,%d %d.%d because their bottom were not on the polygon", vectorA.X, vectorA.Y, vectorB.X, vectorB.Y)
								Log.Error("\n%s", debugGrid.PrintAscii())
							}
							perimeterValid = false
							break
						}
					}
					if !perimeterValid {
						continue
					}
					// Top
					for n := minX; n <= maxX; n++ {
						point.X = n
						point.Y = minY
						if debug {
							//debugGrid.SetValue(point.X, point.Y, int('T'))
						}
						if !IsInsidePolygon(vectors, polygonSize, point) {
							if debug {
								Log.Error("Excluding %d,%d %d.%d because their top were not on the polygon", vectorA.X, vectorA.Y, vectorB.X, vectorB.Y)
								Log.Error("\n%s", debugGrid.PrintAscii())
							}
							perimeterValid = false
							break
						}
					}
					if !perimeterValid {
						continue
					}

					// Left
					for n := minY; n <= maxY; n++ {
						point.X = minX
						point.Y = n
						if debug {
							//debugGrid.SetValue(point.X, point.Y, int('L'))
						}
						if !IsInsidePolygon(vectors, polygonSize, point) {
							if debug {
								Log.Error("Excluding %d,%d %d.%d because their left were not on the polygon", vectorA.X, vectorA.Y, vectorB.X, vectorB.Y)
								Log.Error("\n%s", debugGrid.PrintAscii())
							}
							perimeterValid = false
							break
						}
					}

					if !perimeterValid {
						continue
					}

					// Right
					for n := minY; n <= maxY; n++ {
						point.X = maxX
						point.Y = n
						if debug {
							//debugGrid.SetValue(point.X, point.Y, int('R'))
						}
						if !IsInsidePolygon(vectors, polygonSize, point) {
							if debug {
								Log.Error("Excluding %d,%d %d.%d because their right were not on the polygon", vectorA.X, vectorA.Y, vectorB.X, vectorB.Y)
								Log.Error("\n%s", debugGrid.PrintAscii())
							}
							perimeterValid = false
							break
						}
					}
					if !perimeterValid {
						continue
					}
					if naiveArea > bestArea {
						bestArea = naiveArea
						Log.Error("New best %d", bestArea)
					}
					//Log.Error("Valid Grid----\n%s", debugGrid.PrintAscii())

					if debug {
						//Log.Info("\n%s", debugGrid.PrintAscii())
					}
				}
				/*
					debug := grid.Clone()
					for _, corner := range corners {
						debug.SetValue(corner.X, corner.Y, '!')
					}
					Log.Info("\n%s", debug.PrintAscii())*/
			}
		}
	}
	// 1610036277 too high
	// 791802 too low
	/*
		grid := &IntegerGrid2D{}
		grid.Init()

		for i, vector := range vectors {
			grid.SetValue(vector.X, vector.Y, int('#'))
			if i < len(vectors)-1 {
				this.DrawLine(vector, vectors[i+1], grid)
			}
		}
		this.DrawLine(vectors[len(vectors)-1], vectors[0], grid)

		length := len(vectors)
		startPoint := vectors[0]
		var floodStart *IntVec2
		floodStart = nil
		for i := -1; i <= 1; i++ {
			for j := -1; j <= 1; j++ {
				point := IntVec2{startPoint.X + i, startPoint.Y + j}
				if grid.GetValue(point.X, point.Y) == 0 {
					if IsInsidePolygon(vectors, length, point) {
						floodStart = &IntVec2{}
						floodStart.X = point.X
						floodStart.Y = point.Y
					}
				}
				if floodStart != nil {
					break
				}
			}
			if floodStart != nil {
				break
			}
		}
		Log.Info("Found flood starting point")

		frontier := make([]*IntVec2, 0)
		frontier = append(frontier, floodStart)
		for {
			if len(frontier) == 0 {
				break
			}
			next := frontier[0]
			frontier = frontier[1:]
			grid.SetValue(next.X, next.Y, int('@'))
			for i := -1; i <= 1; i++ {
				for j := -1; j <= 1; j++ {
					if i == 0 && j == 0 {
						continue
					}
					if grid.GetValue(next.X+i, next.Y+j) == 0 {
						neighbor := &IntVec2{}
						neighbor.X = next.X + i
						neighbor.Y = next.Y + j
						frontier = append(frontier, neighbor)
					}
				}
			}
		}
		Log.Info("Flood complete")
		//Log.Info("\n%s", grid.PrintAscii())*/

}

func (this *Problem9BPolygon) DrawLine(a IntVec2, b IntVec2, d *IntegerGrid2D) {
	if a.X == b.X { // Vertical line
		if a.Y > b.Y {
			start := a.Y - 1
			end := b.Y + 1
			for {
				if start < end {
					break
				}
				d.SetValue(a.X, start, int('X'))
				start--
			}
		} else {
			start := a.Y + 1
			end := b.Y - 1
			for {
				if start > end {
					break
				}
				d.SetValue(a.X, start, int('X'))
				start++
			}
		}
	} else { // Horitzonal Line
		if a.X > b.X {
			start := a.X - 1
			end := b.X + 1
			for {
				if start < end {
					break
				}
				d.SetValue(start, a.Y, int('X'))
				start--
			}
		} else {
			start := a.X + 1
			end := b.X - 1
			for {
				if start > end {
					break
				}
				d.SetValue(start, a.Y, int('X'))
				start++
			}
		}
	}
}
