package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

type Problem6A struct {
}

func (this *Problem6A) Solve() {
	Log.Info("Problem 6A solver beginning!")

	file, err := os.Open("source-data/input-day-06a.txt")
	if err != nil {
		Log.FatalError(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	columns := make([][]int, 0)
	ops := make([]string, 0)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			row := make([]int, 0)
			parts := strings.Split(line, " ")
			for _, part := range parts {
				if part == "" {
					continue
				}
				if part == "*" || part == "+" {
					ops = append(ops, part)
				} else {
					val, err := strconv.Atoi(part)
					if err != nil {
						Log.FatalError(err)
					}
					row = append(row, val)
				}

			}
			if len(row) > 0 {
				columns = append(columns, row)
			}
		}
	}
	checkSum := 0
	for i, op := range ops {
		sum := 0
		if op == "*" {
			sum = 1
		}
		for _, row := range columns {
			if op == "*" {
				sum *= row[i]
			} else {
				sum += row[i]
			}
		}
		checkSum += sum
	}
	Log.Error("Calculation complete - %d", checkSum)
}
