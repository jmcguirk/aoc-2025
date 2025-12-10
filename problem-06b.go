package main

import (
	"bufio"
	"os"
	"strconv"
)

type Problem6B struct {
}

type FileRegion struct {
	StartIndex int
	EndIndex   int
	Rows       []string
	Operation  string
	Values     []int
	Sum        int
}

func (this *Problem6B) Solve() {
	Log.Info("Problem 6B solver beginning!")

	file, err := os.Open("source-data/input-day-06b.txt")
	if err != nil {
		Log.FatalError(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	lines := make([]string, 0)
	longestLine := 0
	for scanner.Scan() {
		line := scanner.Text()
		if line != "" {
			lines = append(lines, line)
			if len(line) > longestLine {
				longestLine = len(line)
			}
		}
	}

	padded := make([]string, 0)
	for _, line := range lines {
		for {
			if len(line) == longestLine {
				padded = append(padded, line)
				break
			}
			line += " "
		}
	}

	lines = padded

	firstLine := lines[0]
	regions := make([]*FileRegion, 0)
	for i := 0; i < len(firstLine); i++ {
		fileRegion := &FileRegion{}
		//Log.Info("Starting region generation at index %d %s", i, string(firstLine[i]))
		fileRegion.StartIndex = i
		for j := i + 1; j < len(firstLine); j++ {
			allSpaces := true
			//Log.Error("Looking for all spaces at index %d", j)
			buff := ""
			for k := 0; k < len(lines); k++ {
				//Log.Error("%d, %d, %s %s", k, j, lines[k], string(lines[k][j]))
				buff += string(lines[k][j])
				if lines[k][j] != ' ' {
					allSpaces = false
					break
				}
			}
			fileRegion.EndIndex = j
			if allSpaces {
				//Log.Error("All spaces at index %d", j)
				break
			}
		}
		i = fileRegion.EndIndex
		fileRegion.Rows = make([]string, 0)
		for k := 0; k < len(lines); k++ {
			line := lines[k]
			row := string(line[fileRegion.StartIndex : fileRegion.EndIndex+1])
			fileRegion.Rows = append(fileRegion.Rows, row)
		}
		operationRow := fileRegion.Rows[len(fileRegion.Rows)-1]
		for _, c := range operationRow {
			if c != ' ' {
				fileRegion.Operation = string(c)
			}
		}

		fileRegion.Values = make([]int, 0)
		regionLen := len(fileRegion.Rows[0])
		for n := 0; n < regionLen; n++ {
			strBuff := ""
			for m := 0; m < len(fileRegion.Rows)-1; m++ {
				if fileRegion.Rows[m][n] != ' ' {
					strBuff += string(fileRegion.Rows[m][n])
				}
			}
			if strBuff != "" {
				parsed, err := strconv.Atoi(strBuff)
				if err != nil {
					Log.FatalError(err)
				}
				fileRegion.Values = append(fileRegion.Values, parsed)
			}
		}

		sum := 0
		if fileRegion.Operation == "*" {
			sum = 1
		}
		for _, v := range fileRegion.Values {
			if fileRegion.Operation == "*" {
				sum *= v
			} else {
				sum += v
			}
		}
		fileRegion.Sum = sum

		regions = append(regions, fileRegion)
	}
	totalSum := 0
	for _, v := range regions {
		totalSum += v.Sum
	}
	Log.Error("Found %d file regions. Total sum %d", len(regions), totalSum)

}
