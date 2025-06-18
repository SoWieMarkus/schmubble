export enum Direction {
	UP = 0,
	DOWN = 1,
	LEFT = 2,
	RIGHT = 3,
}

export const getOppositeDirection = (direction: Direction) => {
	switch (direction) {
		case Direction.UP:
			return Direction.DOWN;
		case Direction.DOWN:
			return Direction.UP;
		case Direction.LEFT:
			return Direction.RIGHT;
		case Direction.RIGHT:
			return Direction.LEFT;
	}
	throw new Error("Unknown direction.");
};

export type Axis = {
	name: "horizontal" | "vertical";
	forward: Direction;
	backward: Direction;
};

export const Axes: Record<string, Axis> = {
	HORIZONTAL: {
		name: "horizontal",
		forward: Direction.RIGHT,
		backward: Direction.LEFT,
	},
	VERTICAL: {
		name: "vertical",
		forward: Direction.DOWN,
		backward: Direction.UP,
	},
};

export const getOppositeAxis = (axis: Axis) => {
	return axis.name === Axes.HORIZONTAL.name ? Axes.VERTICAL : Axes.HORIZONTAL;
};
