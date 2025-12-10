package main

import (
	"bufio"
	"math"
	"os"
	"strconv"
	"strings"
)

type Problem9B struct {
}

type ScanFill struct {
	X1 int
	X2 int
	Y  int
	DY int
}

func (this *Problem9B) Solve() {
	Log.Info("Problem 9B solver beginning!")

	file, err := os.Open("source-data/input-day-09a.txt")
	if err != nil {
		Log.FatalError(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	vectors := make([]IntVec2, 0)
	globalMaxX := -1
	globalMaxY := -1
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			lineParts := strings.Split(line, ",")
			x, _ := strconv.Atoi(lineParts[0])
			y, _ := strconv.Atoi(lineParts[1])
			vectors = append(vectors, IntVec2{x, y})
			if x > globalMaxX {
				globalMaxX = x
			}
			if y > globalMaxY {
				globalMaxY = y
			}
		}
	}
	grid := make([][]int, globalMaxY+1)
	for i := range grid {
		grid[i] = make([]int, globalMaxX+1)
	}
	Log.Info("Allocated array")
	for i, vector := range vectors {
		grid[vector.Y][vector.X] = int('#')
		if i < len(vectors)-1 {
			this.DrawLine(vector, vectors[i+1], grid)
		}
	}
	this.DrawLine(vectors[len(vectors)-1], vectors[0], grid)

	Log.Info("Drew lines")
	//Log.Info("Drew lines %s", this.PrintGrid(grid))

	length := len(vectors)
	startPoint := vectors[0]
	var floodStart *IntVec2
	floodStart = nil
	for i := -1; i <= 1; i++ {
		for j := -1; j <= 1; j++ {
			point := IntVec2{startPoint.X + i, startPoint.Y + j}
			if grid[point.Y][point.X] == 0 {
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
	floodCnt := 0
	for {
		if len(frontier) == 0 {
			break
		}
		next := frontier[0]
		frontier = frontier[1:]
		x := next.X
		y := next.Y

		lx := x
		for {
			if grid[y][lx-1] != 0 {
				break
			}
			grid[y][lx-1] = '#'
			floodCnt++
			lx = lx - 1
		}
		for {
			if grid[y][x] != 0 {
				break
			}
			grid[y][x] = '#'
			floodCnt++
			x = x + 1
			//Log.Error("Flooding %d %d", y, x)
		}

		spanAdded := false
		for scan := lx; scan < x; scan++ {
			if grid[y+1][scan] != 0 {
				spanAdded = false
			} else if !spanAdded {
				neighbor := &IntVec2{}
				neighbor.X = scan
				neighbor.Y = y + 1
				frontier = append(frontier, neighbor)
				spanAdded = true
			}
		}
		spanAdded = false
		for scan := lx; scan < x; scan++ {
			if grid[y-1][scan] != 0 {
				spanAdded = false
			} else if !spanAdded {
				neighbor := &IntVec2{}
				neighbor.X = scan
				neighbor.Y = y - 1
				frontier = append(frontier, neighbor)
				spanAdded = true
			}
		}
	}

	//this.Flood(floodStart.X, floodStart.Y, grid)

	Log.Info("Flood complete - %d cells flooded", floodCnt)
	//Log.Info("Flood complete %s", this.PrintGrid(grid))

	bestArea := 1
	for i, vectorA := range vectors {
		for j := i + 1; j < len(vectors); j++ {
			vectorB := vectors[j]

			dX := int(math.Abs(float64(vectorA.X-vectorB.X))) + 1
			dY := int(math.Abs(float64(vectorA.Y-vectorB.Y))) + 1
			naiveArea := dX * dY
			//Log.Error("Considering test %d,%d and %d,%d - Area %d Current Best Is %d", vectorA.X, vectorA.Y, vectorB.X, vectorB.Y, naiveArea, bestArea)
			if naiveArea > bestArea || bestArea == -1 {
				//Log.Error("Beginning test %d,%d and %d,%d - Area %d", vectorA.X, vectorA.Y, vectorB.X, vectorB.Y, naiveArea)
				corners := make([]IntVec2, 0)
				corners = append(corners, IntVec2{vectorA.X, vectorA.Y})
				corners = append(corners, IntVec2{vectorA.X, vectorB.Y})
				corners = append(corners, IntVec2{vectorB.X, vectorB.Y})
				corners = append(corners, IntVec2{vectorB.X, vectorA.Y})
				cornerInPolygon := true
				for _, corner := range corners {
					if grid[corner.Y][corner.X] == 0 {
						//Log.Error("Fail corner test %d,%d and %d,%d - Area %d", vectorA.X, vectorA.Y, vectorB.X, vectorB.Y, naiveArea)
						cornerInPolygon = false
						break
					}
				}
				if cornerInPolygon {
					minX := MinInt(vectorA.X, vectorB.X)
					maxX := MaxInt(vectorA.X, vectorB.X)

					minY := MinInt(vectorA.Y, vectorB.Y)
					maxY := MaxInt(vectorA.Y, vectorB.Y)

					perimeterValid := true
					// Bottom
					for n := minX; n <= maxX; n++ {
						if grid[maxY][n] == 0 {
							//Log.Error("Fail bottom perimeter test %d,%d and %d,%d - Area %d", vectorA.X, vectorA.Y, vectorB.X, vectorB.Y, naiveArea)
							perimeterValid = false
							break
						}
					}
					if !perimeterValid {
						continue
					}
					// Top
					for n := minX; n <= maxX; n++ {
						if grid[minY][n] == 0 {
							//Log.Error("Fail bottom top test %d,%d and %d,%d - Area %d", vectorA.X, vectorA.Y, vectorB.X, vectorB.Y, naiveArea)
							perimeterValid = false
							break
						}
					}
					if !perimeterValid {
						continue
					}

					// Left
					for n := minY; n <= maxY; n++ {
						//Log.Error("Fail left perimeter test %d,%d and %d,%d - Area %d", vectorA.X, vectorA.Y, vectorB.X, vectorB.Y, naiveArea)
						if grid[n][minX] == 0 {
							perimeterValid = false
							break
						}
					}

					if !perimeterValid {
						continue
					}

					// Right
					for n := minY; n <= maxY; n++ {
						//Log.Error("Fail right perimeter test %d,%d and %d,%d - Area %d", vectorA.X, vectorA.Y, vectorB.X, vectorB.Y, naiveArea)
						if grid[n][maxX] == 0 {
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
				}
			} else {

			}
		}
	}

	// 1610036277 too high
	// 1473551379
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




		//Log.Info("\n%s", grid.PrintAscii())*/

}

func (this *Problem9B) Flood(x int, y int, d [][]int) {
	d[y][x] = '#'
	if d[y][x+1] == 0 {
		this.Flood(x+1, y, d)
	}
	if d[y][x-1] == 0 {
		this.Flood(x-1, y, d)
	}
	if d[y+1][x] == 0 {
		this.Flood(x, y+1, d)
	}
	if d[y-1][x] == 0 {
		this.Flood(x, y-1, d)
	}
}

func (this *Problem9B) PrintGrid(d [][]int) string {
	buff := "\n"
	for _, y := range d {
		for _, x := range y {
			if x == 0 {
				buff += "."
			} else {
				buff += string(rune(x))
			}
		}
		buff += "\n"
	}
	return buff
}

func (this *Problem9B) DrawLine(a IntVec2, b IntVec2, d [][]int) {
	if a.X == b.X { // Vertical line
		if a.Y > b.Y {
			start := a.Y - 1
			end := b.Y + 1
			for {
				if start < end {
					break
				}
				d[start][a.X] = int('#')
				start--
			}
		} else {
			start := a.Y + 1
			end := b.Y - 1
			for {
				if start > end {
					break
				}
				d[start][a.X] = int('#')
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
				d[a.Y][start] = int('#')
				start--
			}
		} else {
			start := a.X + 1
			end := b.X - 1
			for {
				if start > end {
					break
				}
				d[a.Y][start] = int('#')
				start++
			}
		}
	}
}
