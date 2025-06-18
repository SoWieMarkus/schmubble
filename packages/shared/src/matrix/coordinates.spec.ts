import { Coordinates } from "./coordinates";
import { Direction } from "./direction";

describe("Coordinates", () => {
	it("should create an instance with given row and column", () => {
		const coordinates = new Coordinates(2, 3);
		expect(coordinates.row).toBe(2);
		expect(coordinates.column).toBe(3);
	});

	it("should return correct coordinates for up", () => {
		const coordinates = new Coordinates(2, 3);
		const up = coordinates.up;
		expect(up.row).toBe(1);
		expect(up.column).toBe(3);
	});

	it("should return correct coordinates for down", () => {
		const coordinates = new Coordinates(2, 3);
		const down = coordinates.down;
		expect(down.row).toBe(3);
		expect(down.column).toBe(3);
	});

	it("should return correct coordinates for left", () => {
		const coordinates = new Coordinates(2, 3);
		const left = coordinates.left;
		expect(left.row).toBe(2);
		expect(left.column).toBe(2);
	});

	it("should return correct coordinates for right", () => {
		const coordinates = new Coordinates(2, 3);
		const right = coordinates.right;
		expect(right.row).toBe(2);
		expect(right.column).toBe(4);
	});

	it("should move correctly", () => {
		const coordinates = new Coordinates(2, 3);
		const right = coordinates.move(Direction.RIGHT);
		expect(right.row).toBe(2);
		expect(right.column).toBe(4);

		const left = coordinates.move(Direction.LEFT);
		expect(left.row).toBe(2);
		expect(left.column).toBe(2);

		const up = coordinates.move(Direction.UP);
		expect(up.row).toBe(1);
		expect(up.column).toBe(3);

		const down = coordinates.move(Direction.DOWN);
		expect(down.row).toBe(3);
		expect(down.column).toBe(3);
	});
});
