package main

import (
	"bufio"
	"math"
	"os"
	"strconv"
	"strings"
)

type Problem10A struct {
}

type FactoryState struct {
	CurrentState []int
	JoltageState []int
	Cost         int
	Depth        int
	Ruleset      *FactoryRuleset
	DebugStr     string
	Score        SCORE
}

type FactoryRuleset struct {
	TargetState []int
	Buttons     []*FactoryButton
	Voltages    []int
}

func (this *FactoryState) Hash() int {
	sum := 0
	for i, v := range this.CurrentState {
		sum += v * ((i + 1) * 10)
	}
	return sum
}

func (this *FactoryButton) Str() string {
	buffer := "("
	for i, v := range this.Toggles {
		if i > 0 {
			buffer += ","
		}
		buffer += strconv.Itoa(v)
	}
	buffer += ")"
	return buffer
}

func (this *FactoryState) Str() string {
	buff := ""
	for _, v := range this.CurrentState {
		if v == 0 {
			buff += "."
		} else {
			buff += "#"
		}
	}
	return buff
}

func (this *FactoryState) Clone() *FactoryState {
	state := &FactoryState{}
	state.Ruleset = this.Ruleset
	state.CurrentState = make([]int, len(this.CurrentState))
	for i, v := range this.CurrentState {
		state.CurrentState[i] = v
	}
	if this.DebugStr != "" {
		state.DebugStr = this.DebugStr
	}
	state.Cost = this.Cost
	state.Depth = this.Depth
	return state
}

func (this *FactoryState) GenerateSuccessorStates() []*FactoryState {
	res := make([]*FactoryState, 0)
	for _, v := range this.Ruleset.Buttons {
		newState := this.Clone()
		newState.Cost++ // Likely to change with B
		newState.Depth++
		for _, toggle := range v.Toggles {
			if newState.CurrentState[toggle] == 0 {
				newState.CurrentState[toggle] = 1
			} else {
				newState.CurrentState[toggle] = 0
			}
		}
		if newState.DebugStr != "" {
			newState.DebugStr += v.Str()
		}
		res = append(res, newState)
	}
	return res
}

func (this *FactoryState) IsCompleteState() bool {
	for i, v := range this.CurrentState {
		if v != this.Ruleset.TargetState[i] {
			return false
		}
	}
	return true
}

func (this *FactoryRuleset) GenerateInitialState() *FactoryState {
	state := &FactoryState{}
	state.Cost = 0
	state.Depth = 0
	state.Ruleset = this
	state.CurrentState = make([]int, len(this.TargetState))
	return state
}

func (this *FactoryRuleset) Describe() string {
	buff := ""
	buff += "["
	for i := 0; i < len(this.TargetState); i++ {
		if this.TargetState[i] == 0 {
			buff += "."
		} else {
			buff += "#"
		}
	}
	buff += "] "
	for i, button := range this.Buttons {
		if i > 0 {
			buff += " "
		}
		buff += "("
		for j, toggle := range button.Toggles {
			if j > 0 {
				buff += ","
			}
			buff += strconv.Itoa(toggle)
		}
		buff += ")"
	}
	buff += " {"
	for i := 0; i < len(this.Voltages); i++ {
		if i > 0 {
			buff += ","
		}
		buff += strconv.Itoa(this.Voltages[i])
	}
	buff += "}"
	return buff
}

type FactoryButton struct {
	Index   int
	Toggles []int
}

func (this *Problem10A) ParseFactoryRuleset(line string) *FactoryRuleset {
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

func (this *Problem10A) Solve() {
	Log.Info("Problem 10A solver beginning!")

	file, err := os.Open("source-data/input-day-10a.txt")
	if err != nil {
		Log.FatalError(err)
	}
	defer file.Close()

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
	for z, rule := range rules {
		Log.Info("Processing rule #%d", z)
		initial := rule.GenerateInitialState()
		initial.DebugStr += "D-"
		frontier := make([]*FactoryState, 0)
		frontier = append(frontier, initial)

		bestCosts := make(map[string]int)
		statesExplored := 0
		//statesPrinted := 0
		bestDepth := math.MaxInt32
		for {
			if len(frontier) <= 0 {
				//Log.Info("Search complete!")
				break
			}
			next := frontier[0]
			statesExplored++
			frontier = frontier[1:]
			if next.Depth > bestDepth {
				continue
			}
			hash := next.Str()
			best, exists := bestCosts[hash]
			if exists {
				if best <= next.Depth {
					continue
				}
			}
			//Log.Info(next.DebugStr + "-" + next.Str())
			bestCosts[hash] = next.Depth

			if next.IsCompleteState() {
				//Log.Error("SUCCESS")
				if next.Depth < bestDepth {
					bestDepth = next.Depth
				}
				continue
			}
			successorStates := next.GenerateSuccessorStates()
			frontier = append(successorStates, frontier...)
		}
		checkSum += bestDepth
	}
	Log.Info("Checksum %d", checkSum)

	/*
		for _, rule := range rules {
			Log.Info(rule.Describe())
		}*/
	//Log.Info("Problem 10 solver end")
}
