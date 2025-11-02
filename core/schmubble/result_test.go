package schmubble

import "testing"

func TestSchmubbleResult_IsDraw(t *testing.T) {
	tests := []struct {
		name   string
		result SchmubbleResult
		want   bool
	}{
		{
			name: "Single Winner",
			result: SchmubbleResult{
				Winner: []Player{&player{ID: 1}},
				Score:  100,
			},
			want: false,
		},
		{
			name: "Multiple Winners (Draw)",
			result: SchmubbleResult{
				Winner: []Player{&player{ID: 1}, &player{ID: 2}},
				Score:  80,
			},
			want: true,
		},
		{
			name: "No Winners",
			result: SchmubbleResult{
				Winner: []Player{},
				Score:  0,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.result.IsDraw(); got != tt.want {
				t.Errorf("SchmubbleResult.IsDraw() = %v, want %v", got, tt.want)
			}
		})
	}
}
