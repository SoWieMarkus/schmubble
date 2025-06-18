import { Axes, Direction, getOppositeAxis, getOppositeDirection } from "./direction";

describe("Direction", () => {
	it("should return the correct opposite direction", () => {
		expect(getOppositeDirection(Direction.UP)).toBe(Direction.DOWN);
		expect(getOppositeDirection(Direction.DOWN)).toBe(Direction.UP);
		expect(getOppositeDirection(Direction.LEFT)).toBe(Direction.RIGHT);
		expect(getOppositeDirection(Direction.RIGHT)).toBe(Direction.LEFT);
	});
});

describe("Axes", () => {
	it("should return the correct opposite axis", () => {
		const horizontal = Axes.HORIZONTAL;
		const vertical = Axes.VERTICAL;

		expect(getOppositeAxis(horizontal)).toBe(vertical);
		expect(getOppositeAxis(vertical)).toBe(horizontal);
	});
});
