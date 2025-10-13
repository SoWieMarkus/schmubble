import { Cell, SchmubbleBoard, Tile } from "@schmubble/game";
import {
	calculateEndIndices,
	calculateHorizontalTemplates,
	calculateStartIndices,
	calculateTemplates,
	calculateVerticalTemplates,
} from "./calculate-templates";

const emptyCell: Cell = new Cell(0, 0);
const filledCell: Cell = new Cell(0, 1);
const tileA = Tile.character(1, "A", 1);

filledCell.setTile(tileA);

describe("calculateStartIndices", () => {
	it("returns empty array when no cells given", () => {
		const cells: Cell[] = [];
		expect(calculateStartIndices(cells).length).toBe(0);
	});

	it("finds indices where a new word can start", () => {
		const cells = [filledCell, filledCell, emptyCell, emptyCell, emptyCell, filledCell];
		const startIndices = calculateStartIndices(cells);
		expect(startIndices).toEqual([0, 3, 4]);
	});

	it("finds indices with null cells at start", () => {
		const cells = [null, filledCell, emptyCell, emptyCell, emptyCell, filledCell];
		const startIndices = calculateStartIndices(cells);
		expect(startIndices).toEqual([1, 3, 4]);
	});

	it("finds indices with null cells in between", () => {
		const cells = [null, filledCell, emptyCell, emptyCell, null, emptyCell, filledCell];
		const startIndices = calculateStartIndices(cells);
		expect(startIndices).toEqual([1, 5]);
	});

	it("finds indices with null cells at the end", () => {
		const cells = [null, filledCell, emptyCell, emptyCell, null, emptyCell, null];
		const startIndices = calculateStartIndices(cells);
		expect(startIndices).toEqual([1]);
	});

	it("finds indices with null cells at one before end", () => {
		const cells = [null, filledCell, emptyCell, emptyCell, null, emptyCell];
		const startIndices = calculateStartIndices(cells);
		expect(startIndices).toEqual([1]);
	});

	it("test empty row", () => {
		const cells = [emptyCell, emptyCell, emptyCell, emptyCell, emptyCell];
		expect(calculateStartIndices(cells)).toEqual([0, 1, 2, 3]);

		const cellsWithNullAtTheEnd = [emptyCell, emptyCell, emptyCell, emptyCell, emptyCell, null];
		expect(calculateStartIndices(cellsWithNullAtTheEnd)).toEqual([0, 1, 2, 3]);
	});
});

describe("calculateEndIndices", () => {
	it("returns empty array when no cells given", () => {
		const cells: Cell[] = [];
		expect(calculateEndIndices(cells, 1).length).toBe(0);
	});

	it("test empty row", () => {
		const cells = [emptyCell, emptyCell, emptyCell, emptyCell, emptyCell];
		expect(calculateEndIndices(cells, 0)).toEqual([1, 2, 3, 4]);

		const cellsWithNullAtTheEnd = [emptyCell, emptyCell, emptyCell, emptyCell, emptyCell, null];
		expect(calculateEndIndices(cellsWithNullAtTheEnd, 0)).toEqual([1, 2, 3, 4]);
	});

	it("returns empty array when startIndex outside of the range of the cells is given", () => {
		const cells: Cell[] = [filledCell];
		expect(calculateEndIndices(cells, 1).length).toBe(0);
	});

	it("finds indices where a new word can end", () => {
		const cells = [filledCell, filledCell, emptyCell, emptyCell, emptyCell, filledCell];
		expect(calculateEndIndices(cells, 3)).toEqual([5]);
	});

	it("finds indices where a new word can end", () => {
		const cells = [filledCell, filledCell, emptyCell, emptyCell, emptyCell, filledCell, emptyCell];
		expect(calculateEndIndices(cells, 3)).toEqual([5, 6]);
	});

	it("finds indices where a new word can end with last index", () => {
		const cells = [filledCell, filledCell, emptyCell, emptyCell, emptyCell, filledCell, emptyCell];
		expect(calculateEndIndices(cells, 6)).toEqual([]);
	});

	it("finds indices where a new word can end with null values", () => {
		const cells = [filledCell, filledCell, null, emptyCell, emptyCell, null, emptyCell];
		expect(calculateEndIndices(cells, 0)).toEqual([1]);
		expect(calculateEndIndices(cells, 3)).toEqual([4]);
	});

	it("finds indices where a new word can end with null at the end", () => {
		const cells = [filledCell, filledCell, null, emptyCell, emptyCell, filledCell, null];
		expect(calculateEndIndices(cells, 0)).toEqual([1]);
		expect(calculateEndIndices(cells, 3)).toEqual([5]);
	});

	it("finds indices where a new word can end with null at the end", () => {
		const cells = [filledCell, filledCell, null, emptyCell, null, filledCell, null];
		expect(calculateEndIndices(cells, 0)).toEqual([1]);
		expect(calculateEndIndices(cells, 3)).toEqual([]);
	});
});

describe("calculate vertical and horizontal templates", () => {
	const board = new SchmubbleBoard("...\n...\n...");

	const tileT = Tile.character(1, "t", 1);
	const tileD = Tile.character(2, "d", 1);
	const tileO = Tile.character(3, "o", 2);

	board.setTile(0, 1, tileT);
	board.setTile(1, 0, tileD);
	board.setTile(1, 1, tileO);

	it("generates some horizontal templates", () => {
		expect(calculateHorizontalTemplates(board).length).toBeGreaterThan(0);
	});

	it("generates proper horizontal templates", () => {
		const horizontal = calculateHorizontalTemplates(board);
		expect(horizontal.map(({ cells }) => cells.map((cell) => cell.getTile()))).toEqual([
			[null, tileT],
			[null, tileT, null],
			[tileT, null],
			[tileD, tileO, null],
			[null, null],
			[null, null, null],
			[null, null],
		]);
	});

	it("generates some vertical templates", () => {
		expect(calculateVerticalTemplates(board).length).toBeGreaterThan(0);
	});

	it("generates proper vertical templates", () => {
		const vertical = calculateVerticalTemplates(board);
		expect(vertical.map(({ cells }) => cells.map((cell) => cell.getTile()))).toEqual([
			[null, tileD],
			[null, tileD, null],
			[tileD, null],
			[tileT, tileO, null],
			[null, null],
			[null, null, null],
			[null, null],
		]);
	});
});

describe("calculateTemplates", () => {
	it("Generates all templates for an empty board", () => {
		const board = SchmubbleBoard.getDefault();
		expect(calculateTemplates(board).length).toEqual(54);
	});
});
