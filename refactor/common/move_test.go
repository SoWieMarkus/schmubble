package common

import "testing"

func TestMove_Validate(t *testing.T) {

	tests := []struct {
		Name     string
		Move     Move
		Expected bool
	}{
		{
			Name: "No sub moves",
			Move: Move{
				SubMoves: []SubMove{},
			},
			Expected: false,
		},
		{
			Name: "Duplicate sub move",
			Move: Move{
				SubMoves: []SubMove{
					{
						Row:    1,
						Column: 1,
					},
					{
						Row:    1,
						Column: 1,
					},
				},
			},
			Expected: false,
		},
		{
			Name: "All same row",
			Move: Move{
				SubMoves: []SubMove{
					{
						Row:    1,
						Column: 1,
					},
					{
						Row:    1,
						Column: 2,
					},
					{
						Row:    1,
						Column: 3,
					},
				},
			},
			Expected: true,
		},
		{
			Name: "All same column",
			Move: Move{
				SubMoves: []SubMove{
					{
						Row:    1,
						Column: 1,
					},
					{
						Row:    2,
						Column: 1,
					},
					{
						Row:    3,
						Column: 1,
					},
				},
			},
			Expected: true,
		},
		{
			Name: "Only one tile",
			Move: Move{
				SubMoves: []SubMove{
					{
						Row:    1,
						Column: 1,
					},
				},
			},
			Expected: true,
		},
		{
			Name: "Not same row and column",
			Move: Move{
				SubMoves: []SubMove{
					{
						Row:    1,
						Column: 1,
					},
					{
						Row:    2,
						Column: 2,
					},
				},
			},
			Expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			result := tt.Move.Validate()
			if result != tt.Expected {
				t.Errorf("Validate() = %v; want %v", result, tt.Expected)
			}
		})
	}
}
