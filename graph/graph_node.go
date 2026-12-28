package graph

import (
	"fmt"
	"slices"

	"algo.net/queue"
)

type GraphNode[T any] struct {
	Value     T
	Neighbors []*GraphNode[T]
}

func NewGraphNode[T any](value T) *GraphNode[T] {
	return &GraphNode[T]{
		Value:     value,
		Neighbors: []*GraphNode[T]{},
	}
}
func (n *GraphNode[T]) AddNeighbor(neighbor *GraphNode[T]) {
	if slices.Contains(n.Neighbors, neighbor) {
		return
	}
	n.Neighbors = append(n.Neighbors, neighbor)
	neighbor.AddNeighbor(n)
}

func (n *GraphNode[T]) BFS() []string {
	visited := make(map[*GraphNode[T]]bool)
	result := []string{}

	if visited[n] {
		return result
	}
	visited[n] = true
	queue := queue.Queue[*GraphNode[T]]{Size: 100}
	queue.Enqueue(n)
	for !queue.IsEmpty() {
		currentNode := queue.Dequeue()
		result = append(result, fmt.Sprintf("%v", currentNode.Value))
		for _, neighbor := range currentNode.Neighbors {
			if !visited[neighbor] {
				visited[neighbor] = true
				queue.Enqueue(neighbor)
			}
		}
	}
	return result
}

func (n *GraphNode[T]) DFS() []string {
	visited := make(map[*GraphNode[T]]bool)
	result := []string{}
	n.dfsHelper(visited, &result)
	return result
}
func (n *GraphNode[T]) dfsHelper(visited map[*GraphNode[T]]bool, result *[]string) {
	if visited[n] {
		return
	}
	visited[n] = true
	*result = append(*result, fmt.Sprintf("%v", n.Value))
	for _, neighbor := range n.Neighbors {
		neighbor.dfsHelper(visited, result)
	}
}
