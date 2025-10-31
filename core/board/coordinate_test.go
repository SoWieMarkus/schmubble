package board

import (
	"reflect"
	"testing"
)

func TestDirection_Up(t *testing.T) {
	direction := Up()
	if direction.RowDelta != -1 || direction.ColumnDelta != 0 {
		t.Errorf("Up() = %v; want RowDelta -1 and ColumnDelta 0", direction)
	}

	opposite := direction.Opposite()
	if opposite.RowDelta != 1 || opposite.ColumnDelta != 0 {
		t.Errorf("Opposite() = %v; want RowDelta 1 and ColumnDelta 0", opposite)
	}
}

func TestDirection_Down(t *testing.T) {
	direction := Down()
	if direction.RowDelta != 1 || direction.ColumnDelta != 0 {
		t.Errorf("Down() = %v; want RowDelta 1 and ColumnDelta 0", direction)
	}

	opposite := direction.Opposite()
	if opposite.RowDelta != -1 || opposite.ColumnDelta != 0 {
		t.Errorf("Opposite() = %v; want RowDelta -1 and ColumnDelta 0", opposite)
	}
}

func TestDirection_Left(t *testing.T) {
	direction := Left()
	if direction.RowDelta != 0 || direction.ColumnDelta != -1 {
		t.Errorf("Left() = %v; want RowDelta 0 and ColumnDelta -1", direction)
	}

	opposite := direction.Opposite()
	if opposite.RowDelta != 0 || opposite.ColumnDelta != 1 {
		t.Errorf("Opposite() = %v; want RowDelta 0 and ColumnDelta 1", opposite)
	}
}

func TestDirection_Right(t *testing.T) {
	direction := Right()
	if direction.RowDelta != 0 || direction.ColumnDelta != 1 {
		t.Errorf("Right() = %v; want RowDelta 0 and ColumnDelta 1", direction)
	}

	opposite := direction.Opposite()
	if opposite.RowDelta != 0 || opposite.ColumnDelta != -1 {
		t.Errorf("Opposite() = %v; want RowDelta 0 and ColumnDelta -1", opposite)
	}
}

func TestAxis_Values(t *testing.T) {
	tests := []struct {
		Name               string
		Axis               Axis
		ExpectedForward    Direction
		ExpectedBackward   Direction
		ExpectedOrthogonal Axis
		ExpectError        bool
	}{
		{
			Name:               "Horizontal",
			Axis:               Horizontal(),
			ExpectedForward:    Right(),
			ExpectedBackward:   Left(),
			ExpectedOrthogonal: Vertical(),
			ExpectError:        false,
		},
		{
			Name:               "Vertical",
			Axis:               Vertical(),
			ExpectedForward:    Down(),
			ExpectedBackward:   Up(),
			ExpectedOrthogonal: Horizontal(),
			ExpectError:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			if tt.Axis.Forward != tt.ExpectedForward {
				t.Errorf("%s.Forward = %v; want %v", tt.Name, tt.Axis.Forward, tt.ExpectedForward)
			}
			if tt.Axis.Backward != tt.ExpectedBackward {
				t.Errorf("%s.Backward = %v; want %v", tt.Name, tt.Axis.Backward, tt.ExpectedBackward)
			}
			orthogonal := tt.Axis.Orthogonal()
			if orthogonal != tt.ExpectedOrthogonal {
				t.Errorf("%s.Orthogonal() = %v; want %v", tt.Name, orthogonal, tt.ExpectedOrthogonal)
			}
		})
	}
}

func TestCoordinate_Move(t *testing.T) {
	tests := []struct {
		Name          string
		Coordinate    Coordinate
		Direction     Direction
		ExpectedCoord Coordinate
	}{
		{
			Name:          "Move Up",
			Coordinate:    Coordinate{Row: 1, Column: 1},
			Direction:     Up(),
			ExpectedCoord: Coordinate{Row: 0, Column: 1},
		},
		{
			Name:          "Move Down",
			Coordinate:    Coordinate{Row: 1, Column: 1},
			Direction:     Down(),
			ExpectedCoord: Coordinate{Row: 2, Column: 1},
		},
		{
			Name:          "Move Left",
			Coordinate:    Coordinate{Row: 1, Column: 1},
			Direction:     Left(),
			ExpectedCoord: Coordinate{Row: 1, Column: 0},
		},
		{
			Name:          "Move Right",
			Coordinate:    Coordinate{Row: 1, Column: 1},
			Direction:     Right(),
			ExpectedCoord: Coordinate{Row: 1, Column: 2},
		},
		{
			Name:          "Move Up-Left",
			Coordinate:    Coordinate{Row: 1, Column: 1},
			Direction:     Direction{RowDelta: -1, ColumnDelta: -1},
			ExpectedCoord: Coordinate{Row: 0, Column: 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			newCoord := tt.Coordinate.Move(tt.Direction)
			if newCoord != tt.ExpectedCoord {
				t.Errorf("%s.Move(%v) = %v; want %v", tt.Name, tt.Direction, newCoord, tt.ExpectedCoord)
			}

			// Ensure original coordinate is unchanged
			if reflect.DeepEqual(tt.Coordinate, newCoord) {
				t.Errorf("%s.Move() modified the original coordinate", tt.Name)
			}
		})
	}
}

func TestCoordinate_DeepCopy(t *testing.T) {
	coord := Coordinate{Row: 5, Column: 10}
	copied := coord.DeepCopy()
	if copied != coord {
		t.Errorf("DeepCopy() = %v; want %v", copied, coord)
	}

	// Modify the copy and ensure the original is unchanged
	copied.Row += 20
	if copied.Row == coord.Row {
		t.Errorf("Modifying the copy affected the original. Original: %v, Copied: %v", coord, copied)
	}
}

func TestCoordinate_EncodeDecode(t *testing.T) {
	tests := []struct {
		Name       string
		Coordinate Coordinate
	}{
		{
			Name:       "Standard Coordinate",
			Coordinate: Coordinate{Row: 3, Column: 5},
		},
		{
			Name:       "Zero Coordinate",
			Coordinate: Coordinate{Row: 0, Column: 0},
		},
		{
			Name:       "Large Coordinate",
			Coordinate: Coordinate{Row: 100, Column: 200},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			encoded := tt.Coordinate.Encode()
			decoded, err := DecodeCoordinate(encoded)
			if err != nil {
				t.Fatalf("DecodeCoordinate() returned error: %v", err)
			}
			if *decoded != tt.Coordinate {
				t.Errorf("After Encode and Decode, got %v; want %v", decoded, tt.Coordinate)
			}
		})
	}
}

func TestCoordinate_Decode_Invalid(t *testing.T) {
	tests := []struct {
		Name    string
		Encoded string
	}{
		{
			Name:    "Wrong Separator",
			Encoded: "4,7",
		},
		{
			Name:    "Invalid Format",
			Encoded: "4-7",
		},
		{
			Name:    "Non-integer Values",
			Encoded: "a,b",
		},
		{
			Name:    "Complete Nonsense",
			Encoded: "afaefesgfe_fsdghdfgfdi",
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			coord, err := DecodeCoordinate(tt.Encoded)
			if err == nil {
				t.Errorf("DecodeCoordinate(%q) expected error, got nil", tt.Encoded)

			}
			if coord != nil {
				t.Errorf("DecodeCoordinate(%q) expected nil coordinate, got %v", tt.Encoded, coord)
			}
		})
	}
}

func TestAxis_String(t *testing.T) {
	axis := Axis{
		name: "test-axis",
	}
	if axis.String() != "test-axis" {
		t.Errorf("Axis.String() = %s; want %s", axis.String(), "test-axis")
	}
}

func TestCoordinate_String(t *testing.T) {
	coord := Coordinate{Row: 4, Column: 7}
	expected := "(4, 7)"
	if coord.String() != expected {
		t.Errorf("Coordinate.String() = %s; want %s", coord.String(), expected)
	}
}
