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

type Problem8A struct {
}

type NodePair struct {
	NodeA    *Node
	NodeB    *Node
	Distance float64
}

type Subgraph struct {
	Label string
	Nodes []*Node
}

func (this *Problem8A) Solve() {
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
	Log.Error("%d pairs to explore", len(allPairs))
	sort.SliceStable(allPairs, func(i, j int) bool {
		return allPairs[i].Distance < allPairs[j].Distance
	})
	connectionsMade := 0
	maxConnections := 1000
	for _, pair := range allPairs {
		//Log.Error("Pairing %s and %s", pair.NodeA.Label, pair.NodeB.Label)
		graph.CreateEdge(pair.NodeA, pair.NodeB)
		connectionsMade++
		if connectionsMade >= maxConnections {
			break
		}
	}
	Log.Error("Finished adding edges - finding sub graphs")
	subgraphs := make([]*Subgraph, 0)
	for i := 0; i < len(nodesFlat); i++ {
		node := nodesFlat[i]
		if len(node.Edges) <= 0 { // Unconnected subgraph
			subgraph := &Subgraph{}
			subgraph.Label = node.Label
			subgraph.Nodes = []*Node{node}
			subgraphs = append(subgraphs, subgraph)
			continue
		}
		existsInSubgraph := false
		for _, subgraph := range subgraphs {
			for _, existing := range subgraph.Nodes {
				if existing.Label == node.Label {
					existsInSubgraph = true
					break
				}
			}
			if existsInSubgraph {
				break
			}
		}
		if !existsInSubgraph { // We are encountering a new subgraph
			subgraph := &Subgraph{}
			subgraph.Label = node.Label
			reachableNodes := node.ReachableNodes()
			flat := make([]*Node, 0)
			foundSelf := false
			for _, v := range reachableNodes {
				if v.Label == node.Label {
					foundSelf = true
				}
				flat = append(flat, v)
			}
			if !foundSelf {
				flat = append(flat, node)
			}
			subgraph.Nodes = flat
			subgraphs = append(subgraphs, subgraph)
		}
	}
	Log.Error("Found %d subgraphs", len(subgraphs))
	sort.SliceStable(subgraphs, func(i, j int) bool {
		return len(subgraphs[i].Nodes) > len(subgraphs[j].Nodes)
	})
	checksum := 1
	for i := 0; i < 3; i++ {
		checksum *= len(subgraphs[i].Nodes)
	}
	Log.Info("Checksum %d", checksum)
}
