import { Direction } from "./direction";

export class Coordinates {
	constructor(
		public readonly row: number,
		public readonly column: number,
	) {}

	public get up() {
		return new Coordinates(this.row - 1, this.column);
	}

	public get down() {
		return new Coordinates(this.row + 1, this.column);
	}

	public get left() {
		return new Coordinates(this.row, this.column - 1);
	}

	public get right() {
		return new Coordinates(this.row, this.column + 1);
	}

	public move(direction: Direction) {
		switch (direction) {
			case Direction.UP:
				return this.up;
			case Direction.DOWN:
				return this.down;
			case Direction.LEFT:
				return this.left;
			case Direction.RIGHT:
				return this.right;
		}
	}
}
