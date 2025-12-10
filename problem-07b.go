package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Problem7B struct {
}

type Node7B struct {
	X          int
	Y          int
	Label      string
	PathsCount int

	Left  *Node7B
	Right *Node7B
}

func (this *Problem7B) Solve() {
	Log.Info("Problem 7B solver beginning!")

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
	//Log.Info("\n%s", canonicalGrid.PrintAscii())

	xMin := canonicalGrid.MinRow()
	xMax := canonicalGrid.MaxRow()

	yMin := canonicalGrid.MinCol()
	yMax := canonicalGrid.MaxCol()

	allNodes := make(map[string]*Node7B)

	for j := yMin; j <= yMax; j++ {
		for i := xMin; i <= xMax; i++ {
			if canonicalGrid.GetValue(i, j) == '^' {
				label := fmt.Sprintf("%d,%d", i, j)
				existing, exists := allNodes[label]
				if !exists {
					existing = &Node7B{}
					existing.X = i
					existing.Y = j
					existing.Label = label
					allNodes[label] = existing
				}
				leftX := i - 1
				for z := j; z <= yMax; z++ {
					if canonicalGrid.GetValue(leftX, z) == '^' {
						leftLabel := fmt.Sprintf("%d,%d", leftX, z)
						leftExisting, leftExists := allNodes[leftLabel]
						if !leftExists {
							leftExisting = &Node7B{}
							leftExisting.X = leftX
							leftExisting.Y = z
							leftExisting.Label = leftLabel
							allNodes[leftLabel] = leftExisting
						}
						//Log.Error("%s => %s", existing.Label, leftExisting.Label)
						existing.Left = leftExisting
						break
					}
				}
				rightX := i + 1
				for z := j; z <= yMax; z++ {
					if canonicalGrid.GetValue(rightX, z) == '^' {
						rightLabel := fmt.Sprintf("%d,%d", rightX, z)
						rightExisting, rightExists := allNodes[rightLabel]
						if !rightExists {
							rightExisting = &Node7B{}
							rightExisting.X = rightX
							rightExisting.Y = z
							rightExisting.Label = rightLabel
							allNodes[rightLabel] = rightExisting
						}
						//Log.Error("%s => %s", existing.Label, rightExisting.Label)
						existing.Right = rightExisting
						break
					}
				}

			}
		}
	}
	var root *Node7B
	for j := yMin; j <= yMax; j++ {
		for i := xMin; i <= xMax; i++ {
			if canonicalGrid.GetValue(i, j) == '^' {
				label := fmt.Sprintf("%d,%d", i, j)
				//Log.Error("Checking %s", label)
				existing, exists := allNodes[label]
				if exists {
					//Log.Error("Found root at %d, %d", i, j)
					root = existing
				} else {
					Log.Error("Could not find existing node for label %s", label)
				}
			}
			if root != nil {
				break
			}
		}
		if root != nil {
			break
		}
	}

	// Now we go bottoms up and calculate num
	for j := yMax; j >= yMin; j-- {
		for i := xMax; i >= xMin; i-- {
			if canonicalGrid.GetValue(i, j) == '^' {
				label := fmt.Sprintf("%d,%d", i, j)
				existing, exists := allNodes[label]
				if exists {
					existing.PathsCount = 0
					if existing.Left != nil {
						existing.PathsCount += existing.Left.PathsCount
					} else {
						existing.PathsCount++
					}
					if existing.Right != nil {
						existing.PathsCount += existing.Right.PathsCount
					} else {
						existing.PathsCount++
					}
					//Log.Info("%s - %d", label, existing.PathsCount)
				}
			}
		}
	}
	//Log.Error("Parsed %d nodes", len(allNodes))
	Log.Info("Root has %d paths", root.PathsCount)
}

func (this *Problem7B) Explore(pos *IntVec2, maxY int, grid *IntegerGrid2D, count *int) int {
	nextY := pos.Y + 1
	if nextY >= maxY {
		(*count)++
		curr := (*count)
		if curr%1000000 == 0 {
			Log.Info("%d paths", (*count))
		}

		//str := grid.PrintAscii()
		/*
			_, exists := dedupe[str]
			if exists {
				Log.Error("Duplicated path found")
			}
			dedupe[str] = 1
			//Log.Error("\n%s", grid.PrintAscii())
			return */
		return 0
	}
	if grid.GetValue(pos.X, nextY) == '.' {
		nextPos := &IntVec2{}
		nextPos.X = pos.X
		nextPos.Y = nextY
		//nextGrid := grid.Clone()
		nextGrid := grid
		//nextGrid.SetValue(pos.X, nextY, int('|'))
		return this.Explore(nextPos, maxY, nextGrid, count)
	}
	if grid.GetValue(pos.X, nextY) == '^' {
		leftX := pos.X - 1
		rightX := pos.X + 1
		leftSum := 0
		rightSum := 0
		if grid.GetValue(leftX, nextY) == '.' {
			leftPos := &IntVec2{}
			leftPos.X = leftX
			leftPos.Y = nextY
			nextGrid := grid
			//nextGrid.SetValue(leftX, nextY, int('|'))
			leftSum = 1 + this.Explore(leftPos, maxY, nextGrid, count)
		}
		if grid.GetValue(rightX, nextY) == '.' {
			rightPos := &IntVec2{}
			rightPos.X = rightX
			rightPos.Y = nextY
			nextGrid := grid
			//nextGrid.SetValue(rightX, nextY, int('|'))
			rightSum = 1 + this.Explore(rightPos, maxY, nextGrid, count)
		}
		return leftSum + rightSum
	}
	return 0
}
