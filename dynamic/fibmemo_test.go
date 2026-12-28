package dp

import "testing"

func TestFibMemo(t *testing.T) {
	tests := []struct {
		input    int
		expected int
	}{
		{10, 55},
		{5, 5},
		{25, 75025},
	}

	for _, tt := range tests {
		memo := make(map[int]int)
		result := FibMemo(tt.input, memo)
		if result != tt.expected {
			t.Errorf("FibMemo(%d) = %v, want %v", tt.input, result, tt.expected)
		}
		t.Logf("FibRec(%d) took %d calls", tt.input, Count)
		Count = 0
	}
}

func TestFibRec(t *testing.T) {
	tests := []struct {
		input    int
		expected int
	}{
		{10, 55},
		{5, 5},
		{25, 75025},
	}

	for _, tt := range tests {
		memo := make(map[int]int)
		result := FibRec(tt.input, memo)
		if result != tt.expected {
			t.Errorf("FibRec(%d) = %v, want %v", tt.input, result, tt.expected)
		}
		t.Logf("FibRec(%d) took %d calls", tt.input, Count)
		Count = 0
	}
}
