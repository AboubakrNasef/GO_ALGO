package recursive

import (
	"reflect"
	"sort"
	"testing"
)

func TestStringAnagram(t *testing.T) {
	tests := []struct {
		input string
		want  []string
	}{
		{"abc", []string{"abc", "acb", "bac", "bca", "cab", "cba"}},
		{"aab", []string{"aab", "aba", "baa"}},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := StringAnagram(tt.input)
			sort.Strings(got)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("StringAnagram(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
