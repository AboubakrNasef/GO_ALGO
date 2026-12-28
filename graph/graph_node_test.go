package graph

import "testing"

func TestNewGraphNode(t *testing.T) {
	node := NewGraphNode(5)
	if node.Value != 5 {
		t.Errorf("Expected node value to be 5, got %v", node.Value)
	}
}
func TestAddNeighbor(t *testing.T) {
	node1 := NewGraphNode(5)
	node2 := NewGraphNode(10)
	node1.AddNeighbor(node2)
	if len(node1.Neighbors) != 1 {
		t.Errorf("Expected 1 neighbor, got %v", len(node1.Neighbors))
	}
	if node1.Neighbors[0] != node2 {
		t.Errorf("Expected neighbor to be node2, got %v", node1.Neighbors[0])
	}
}

func TestBFS(t *testing.T) {
	node0 := NewGraphNode(0)
	node1 := NewGraphNode(1)
	node2 := NewGraphNode(2)
	node3 := NewGraphNode(3)
	node4 := NewGraphNode(4)
	node5 := NewGraphNode(5)
	node0.AddNeighbor(node1)
	node0.AddNeighbor(node2)
	node1.AddNeighbor(node3)
	node1.AddNeighbor(node4)
	node2.AddNeighbor(node5)
	result := node0.BFS()
	if len(result) != 4 {
		t.Errorf("Expected BFS result length to be 4, got %v", len(result))
	}
}

func TestDFS(t *testing.T) {
	node0 := NewGraphNode(0)
	node1 := NewGraphNode(1)
	node2 := NewGraphNode(2)
	node3 := NewGraphNode(3)
	node4 := NewGraphNode(4)
	node5 := NewGraphNode(5)
	node0.AddNeighbor(node1)
	node0.AddNeighbor(node2)
	node1.AddNeighbor(node3)
	node1.AddNeighbor(node4)
	node2.AddNeighbor(node5)
	result := node0.DFS()
	if len(result) != 5 {
		t.Errorf("Expected DFS result length to be 5, got %v", len(result))
	}
}
