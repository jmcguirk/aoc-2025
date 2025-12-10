package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

type Problem10B struct {
}

type OdometerFace struct {
	CurrentValue         int
	MaximumValue         int
	CanonicalVector      []int
	PrecalculatedVectors [][]int
}

func (this *OdometerFace) GenerateVectors() {
	this.PrecalculatedVectors = make([][]int, this.MaximumValue)
	for i := 0; i < this.MaximumValue; i++ {
		this.PrecalculatedVectors[i] = make([]int, len(this.CanonicalVector))
		for j := 0; j < len(this.CanonicalVector); j++ {
			this.PrecalculatedVectors[i][j] = this.CanonicalVector[j] * i
		}
	}
}

func (this *FactoryState) GenerateSuccessorStatesB() []*FactoryState {
	res := make([]*FactoryState, 0)
	for _, v := range this.Ruleset.Buttons {
		newState := this.Clone()
		newState.Cost++ // Likely to change with B
		newState.Depth++
		for _, toggle := range v.Toggles {
			newState.CurrentState[toggle]++
		}
		/*
			if newState.DebugStr != "" {
				newState.DebugStr += v.Str()
			}*/
		validToExplore := true
		score := 0
		for i, newV := range newState.CurrentState {
			if newV > this.Ruleset.Voltages[i] {
				validToExplore = false
				break
			}
			score += this.Ruleset.Voltages[i] - newV
		}
		newState.Score = SCORE(score)
		if validToExplore {
			res = append(res, newState)
		}

	}
	return res
}

func (this *FactoryState) IsCompleteStateB() bool {
	for i, v := range this.CurrentState {
		if v != this.Ruleset.Voltages[i] {
			return false
		}
	}
	return true
}

func (this *FactoryState) Str2() string {
	buff := ""
	for _, v := range this.CurrentState {
		buff += strconv.Itoa(v)
	}
	return buff
}

func (this *Problem10B) ParseFactoryRuleset(line string) *FactoryRuleset {
	ruleset := &FactoryRuleset{}
	//Log.Info("Parsing line %s", line)
	parts := strings.Split(line, "]")
	front := parts[0]
	front = front[1:]
	ruleset.TargetState = make([]int, 0)
	for _, c := range front {
		if c == '#' {
			ruleset.TargetState = append(ruleset.TargetState, 1)
		} else {
			ruleset.TargetState = append(ruleset.TargetState, 0)
		}
	}
	rest := parts[1]
	parts = strings.Split(rest, "{")
	front = strings.TrimSpace(parts[0])
	buttonSplit := strings.Split(front, " ")
	ruleset.Buttons = make([]*FactoryButton, 0)
	for i, v := range buttonSplit {
		factoryButton := &FactoryButton{}
		factoryButton.Index = i
		factoryButton.Toggles = make([]int, 0)
		trim := v[1 : len(v)-1]
		buttonParts := strings.Split(trim, ",")
		for _, buttonPart := range buttonParts {
			toggle, err := strconv.Atoi(buttonPart)
			if err != nil {
				Log.FatalError(err)
			}
			factoryButton.Toggles = append(factoryButton.Toggles, toggle)
		}
		ruleset.Buttons = append(ruleset.Buttons, factoryButton)
	}
	rest = parts[1]
	rest = rest[:len(rest)-1]
	ruleset.Voltages = make([]int, 0)
	parts = strings.Split(rest, ",")
	for _, v := range parts {
		volt, err := strconv.Atoi(v)
		if err != nil {
			Log.FatalError(err)

		}
		ruleset.Voltages = append(ruleset.Voltages, volt)
	}
	return ruleset
}

func (this *Problem10B) Solve() {
	Log.Info("Problem 10B solver beginning!")

	file, err := os.Open("source-data/input-day-10a.txt")
	if err != nil {
		Log.FatalError(err)
	}
	defer file.Close()

	z3 := &Z3Test{}
	z3.Test()
	scanner := bufio.NewScanner(file)

	rules := make([]*FactoryRuleset, 0)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			rule := this.ParseFactoryRuleset(line)
			rules = append(rules, rule)
		}
	}

	checkSum := 0
	/*
		for z, rule := range rules {
			Log.Info("Processing rule #%d %d", z, len(rule.Voltages))

		}*/
	Log.Info("Checksum %d", checkSum)

	/*
		for _, rule := range rules {
			Log.Info(rule.Describe())
		}*/
	//Log.Info("Problem 10 solver end")
}
