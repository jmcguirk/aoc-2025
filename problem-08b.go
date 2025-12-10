package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Problem8B struct {
}

func (this *Problem8B) Solve() {
	Log.Info("Problem 8A solver beginning!")

	file, err := os.Open("source-data/input-day-08a.txt")
	if err != nil {
		Log.FatalError(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	graph := UndirectedGraph{}
	graph.Init()

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			lineParts := strings.Split(line, ",")
			X, _ := strconv.Atoi(lineParts[0])
			Y, _ := strconv.Atoi(lineParts[1])
			Z, _ := strconv.Atoi(lineParts[2])
			label := fmt.Sprintf("%d,%d,%d", X, Y, Z)
			graph.GetOrCreateNode(label)
		}
	}

	Log.Error("Processing Nodes %d", len(graph.Nodes))
	nodes := graph.Nodes
	nodesFlat := make([]*Node, 0)
	for _, node := range nodes {
		nodesFlat = append(nodesFlat, node)
	}

	allPairs := make([]*NodePair, 0)
	for i := 0; i < len(nodesFlat); i++ {
		for j := i + 1; j < len(nodesFlat); j++ {
			a := nodesFlat[i]
			b := nodesFlat[j]
			lineParts := strings.Split(a.Label, ",")
			aX, _ := strconv.Atoi(lineParts[0])
			aY, _ := strconv.Atoi(lineParts[1])
			aZ, _ := strconv.Atoi(lineParts[2])

			lineParts = strings.Split(b.Label, ",")
			bX, _ := strconv.Atoi(lineParts[0])
			bY, _ := strconv.Atoi(lineParts[1])
			bZ, _ := strconv.Atoi(lineParts[2])

			dist := math.Sqrt(math.Pow(float64(aX-bX), 2) + math.Pow(float64(aY-bY), 2) + math.Pow(float64(aZ-bZ), 2))

			nodePair := &NodePair{}
			nodePair.NodeA = a
			nodePair.NodeB = b
			nodePair.Distance = dist
			allPairs = append(allPairs, nodePair)
		}

	}
	fullGraphSize := len(nodesFlat)

	sort.SliceStable(allPairs, func(i, j int) bool {
		return allPairs[i].Distance < allPairs[j].Distance
	})
	Log.Error("%d pairs to explore", len(allPairs))
	for _, pair := range allPairs {
		//Log.Error("Pairing %s and %s", pair.NodeA.Label, pair.NodeB.Label)
		graph.CreateEdge(pair.NodeA, pair.NodeB)
		reachable := pair.NodeA.ReachableNodes()
		if len(reachable) == fullGraphSize {
			a := pair.NodeA
			b := pair.NodeB
			lineParts := strings.Split(a.Label, ",")
			aX, _ := strconv.Atoi(lineParts[0])
			lineParts = strings.Split(b.Label, ",")
			bX, _ := strconv.Atoi(lineParts[0])
			checkSum := aX * bX
			Log.Error("Checksum is %d", checkSum)
			break
		}
	}

}
