import { Cell } from "./cell";
import { DoubleCharacterEffect } from "./effect";
import { Tile } from "./tile";

describe("Cell", () => {
	const tileA = Tile.character(1, "a", 1);

	it("getEffect and getUnsafeEffect should return the same value if no tile is placed.", () => {
		const cell = new Cell(0, 0);
		cell.setEffect(DoubleCharacterEffect);
		expect(cell.getEffect()).toBe(DoubleCharacterEffect);
		expect(cell.getUnsafeEffect()).toBe(DoubleCharacterEffect);
	});

	it("getEffect should return null when tile is locked.", () => {
		const cell = new Cell(0, 0);
		cell.setEffect(DoubleCharacterEffect);
		cell.setTile(tileA, true);
		expect(cell.getEffect()).toBeNull();
		expect(cell.getUnsafeEffect()).toBe(DoubleCharacterEffect);
	});

	it("getEffect should not return null when tile is not locked.", () => {
		const cell = new Cell(0, 0);
		cell.setEffect(DoubleCharacterEffect);
		cell.setTile(tileA, false);
		expect(cell.getEffect()).toBe(DoubleCharacterEffect);
		expect(cell.getUnsafeEffect()).toBe(DoubleCharacterEffect);
	});

	it("getEffect should return null when effect is null.", () => {
		const cell = new Cell(0, 0);
		cell.setTile(tileA, false);
		expect(cell.getEffect()).toBeNull();
		expect(cell.getUnsafeEffect()).toBeNull();
	});

	it("setTile should set the tile and lock it.", () => {
		const cell = new Cell(0, 0);
		cell.setTile(tileA);
		expect(cell.getTile()).toBe(tileA);
		expect(cell.isLocked()).toBe(true);
	});

	it("setTile with false locked flag should set the tile and not lock it.", () => {
		const cell = new Cell(0, 0);
		cell.setTile(tileA, false);
		expect(cell.getTile()).toBe(tileA);
		expect(cell.isLocked()).toBe(false);
	});

	it("removeTile should remove the tile and unlock it.", () => {
		const cell = new Cell(0, 0);
		cell.setTile(tileA);
		expect(cell.getTile()).toBe(tileA);
		expect(cell.isLocked()).toBe(true);
		cell.removeTile();
		expect(cell.getTile()).toBeNull();
		expect(cell.isLocked()).toBe(false);
	});

	it("isEmpty should return true when no tile is set.", () => {
		const cell = new Cell(0, 0);
		expect(cell.isEmpty).toBe(true);
	});

	it("isEmpty should return false when tile is set.", () => {
		const cell = new Cell(0, 0);
		cell.setTile(tileA);
		expect(cell.isEmpty).toBe(false);
	});

	it("lock should throw an error when cell is empty.", () => {
		const cell = new Cell(0, 0);
		expect(() => cell.lock()).toThrow("Cannot lock an empty cell");
	});

	it("lock should lock the cell.", () => {
		const cell = new Cell(0, 0);
		cell.setTile(tileA, false);
		expect(cell.isLocked()).toBe(false);
		cell.lock();
		expect(cell.isLocked()).toBe(true);
	});
});
