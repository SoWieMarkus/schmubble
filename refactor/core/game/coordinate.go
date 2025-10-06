package game

type Direction struct {
	// The change in row when moving in this direction
	RowDelta int
	// The change in column when moving in this direction
	ColumnDelta int
}

var (
	up    = Direction{-1, 0}
	down  = Direction{1, 0}
	left  = Direction{0, -1}
	right = Direction{0, 1}
)

// Get the four cardinal directions
func Up() Direction    { return up }
func Down() Direction  { return down }
func Left() Direction  { return left }
func Right() Direction { return right }

// Get the opposite direction
func (d Direction) Opposite() Direction {
	return Direction{-d.RowDelta, -d.ColumnDelta}
}

type Axis struct {
	// The forward direction of the axis
	Forward Direction
	// The backward direction of the axis
	Backward Direction
	// Name of the axis to help with identification
	name string
}

var (
	horizontal = Axis{Forward: Right(), Backward: Left(), name: "horizontal"}
	vertical   = Axis{Forward: Down(), Backward: Up(), name: "vertical"}
)

// Get the horizontal axis
func Horizontal() Axis {
	return horizontal
}

// Get the vertical axis
func Vertical() Axis {
	return vertical
}

// Get the orthogonal axis
func (a Axis) Orthogonal() Axis {
	switch a.name {
	case "horizontal":
		return vertical
	case "vertical":
		return horizontal
	default:
		panic("Unknown axis")
	}
}

// Represents a coordinate on the board
type Coordinate struct {
	Row    int
	Column int
}

// Move the coordinate in the given direction and return the new coordinate
func (c Coordinate) Move(direction Direction) Coordinate {
	return Coordinate{Row: c.Row + direction.RowDelta, Column: c.Column + direction.ColumnDelta}
}

// Create a deep copy of the coordinate
func (c Coordinate) DeepCopy() Coordinate {
	return Coordinate{Row: c.Row, Column: c.Column}
}
