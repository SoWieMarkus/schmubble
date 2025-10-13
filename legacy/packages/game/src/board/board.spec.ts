import { assertIsDefined } from "@schmubble/shared";
import { SCRABBLE_BOARD_MAX_SIZE, SCRABBLE_BOARD_MIN_SIZE } from "../constants";
import { Coordinates, Direction } from "../matrix";
import { SchmubbleBoard } from "./board";
import {
	DoubleCharacterEffect,
	DoubleWordEffect,
	StartEffect,
	TripleCharacterEffect,
	TripleWordEffect,
} from "./effect";
import { Tile } from "./tile";

describe("ScrabbleBoard", () => {
	it("should initialize an empty board correctly", () => {
		const boardString = "  \n  \n  ";
		const board = new SchmubbleBoard(boardString);

		expect(board.get(0, 0)).toBeNull();
		expect(board.get(1, 0)).toBeNull();
		expect(board.get(2, 0)).toBeNull();
	});

	it("should initialize a board with effects correctly", () => {
		const boardString = "1.\n2.\n3.\n4.\nS.";
		const board = new SchmubbleBoard(boardString);

		expect(board.get(0, 0)?.getEffect()).toBe(DoubleCharacterEffect);
		expect(board.get(1, 0)?.getEffect()).toBe(TripleCharacterEffect);
		expect(board.get(2, 0)?.getEffect()).toBe(DoubleWordEffect);
		expect(board.get(3, 0)?.getEffect()).toBe(TripleWordEffect);
		expect(board.get(4, 0)?.getEffect()).toBe(StartEffect);
	});

	it("should throw an error for invalid board sizes", () => {
		expect(() => new SchmubbleBoard("")).toThrow(
			`Board must be at least ${SCRABBLE_BOARD_MIN_SIZE}x${SCRABBLE_BOARD_MIN_SIZE}`,
		);
		expect(() => new SchmubbleBoard("\n")).toThrow(
			`Board must be at least ${SCRABBLE_BOARD_MIN_SIZE}x${SCRABBLE_BOARD_MIN_SIZE}`,
		);
		expect(() => new SchmubbleBoard(" \n ")).toThrow(
			`Board must be at least ${SCRABBLE_BOARD_MIN_SIZE}x${SCRABBLE_BOARD_MIN_SIZE}`,
		);
		expect(() => new SchmubbleBoard("...")).toThrow(
			`Board must be at least ${SCRABBLE_BOARD_MIN_SIZE}x${SCRABBLE_BOARD_MIN_SIZE}`,
		);
		expect(new SchmubbleBoard(".\n...").amountColumns).toBe(3);
		expect(() => new SchmubbleBoard("..................................\n..................................")).toThrow(
			`Board must be at most ${SCRABBLE_BOARD_MAX_SIZE}x${SCRABBLE_BOARD_MAX_SIZE}`,
		);
		expect(
			() =>
				new SchmubbleBoard(
					"..\n..\n..\n..\n..\n..\n..\n..\n..\n..\n..\n..\n..\n..\n..\n..\n..\n..\n..\n..\n..\n..\n..\n..\n..\n..\n..\n..\n..\n..\n..\n..\n..",
				),
		).toThrow(`Board must be at most ${SCRABBLE_BOARD_MAX_SIZE}x${SCRABBLE_BOARD_MAX_SIZE}`);
	});

	it("should throw an error for invalid characters", () => {
		const boardString = "X.\n..";
		expect(() => new SchmubbleBoard(boardString)).toThrow("Invalid character X at row 0 and column 0");
	});

	it("should handle non-square boards correctly", () => {
		const boardString = "1 22\n3 4";
		const board = new SchmubbleBoard(boardString);

		expect(board.get(0, 0)?.getEffect()).toBe(DoubleCharacterEffect);
		expect(board.get(0, 1)).toBeNull();
		expect(board.get(0, 2)?.getEffect()).toBe(TripleCharacterEffect);
		expect(board.get(0, 3)?.getEffect()).toBe(TripleCharacterEffect);
		expect(board.get(1, 0)?.getEffect()).toBe(DoubleWordEffect);
		expect(board.get(1, 1)).toBeNull();
		expect(board.get(1, 2)?.getEffect()).toBe(TripleWordEffect);
		expect(board.get(1, 3)).toBeNull();
	});

	it("should correctly identify adjacent tiles", () => {
		const boardString = "...\n...\n...";
		const board = new SchmubbleBoard(boardString);
		board.setTile(1, 1, Tile.character(1, "a", 1));

		expect(board.hasAdjacentTile(new Coordinates(0, 0))).toBe(false);
		expect(board.hasAdjacentTile(new Coordinates(0, 1))).toBe(true);
		expect(board.hasAdjacentTile(new Coordinates(0, 2))).toBe(false);

		expect(board.hasAdjacentTile(new Coordinates(1, 0))).toBe(true);
		expect(board.hasAdjacentTile(new Coordinates(1, 1))).toBe(false);
		expect(board.hasAdjacentTile(new Coordinates(1, 2))).toBe(true);

		expect(board.hasAdjacentTile(new Coordinates(2, 0))).toBe(false);
		expect(board.hasAdjacentTile(new Coordinates(2, 1))).toBe(true);
		expect(board.hasAdjacentTile(new Coordinates(2, 2))).toBe(false);
	});

	it("should correctly identify adjacent tiles in a specific direction", () => {
		const boardString = "...\n...\n...";
		const board = new SchmubbleBoard(boardString);
		board.setTile(1, 1, Tile.character(1, "a", 1));

		expect(board.hasAdjacentTileInDirection(new Coordinates(0, 0), Direction.UP)).toBe(false);
		expect(board.hasAdjacentTileInDirection(new Coordinates(0, 0), Direction.DOWN)).toBe(false);
		expect(board.hasAdjacentTileInDirection(new Coordinates(0, 0), Direction.LEFT)).toBe(false);
		expect(board.hasAdjacentTileInDirection(new Coordinates(0, 0), Direction.RIGHT)).toBe(false);

		expect(board.hasAdjacentTileInDirection(new Coordinates(0, 1), Direction.UP)).toBe(false);
		expect(board.hasAdjacentTileInDirection(new Coordinates(0, 1), Direction.DOWN)).toBe(true);
		expect(board.hasAdjacentTileInDirection(new Coordinates(0, 1), Direction.LEFT)).toBe(false);
		expect(board.hasAdjacentTileInDirection(new Coordinates(0, 1), Direction.RIGHT)).toBe(false);

		expect(board.hasAdjacentTileInDirection(new Coordinates(0, 2), Direction.UP)).toBe(false);
		expect(board.hasAdjacentTileInDirection(new Coordinates(0, 2), Direction.DOWN)).toBe(false);
		expect(board.hasAdjacentTileInDirection(new Coordinates(0, 2), Direction.LEFT)).toBe(false);
		expect(board.hasAdjacentTileInDirection(new Coordinates(0, 2), Direction.RIGHT)).toBe(false);

		expect(board.hasAdjacentTileInDirection(new Coordinates(1, 0), Direction.UP)).toBe(false);
		expect(board.hasAdjacentTileInDirection(new Coordinates(1, 0), Direction.DOWN)).toBe(false);
		expect(board.hasAdjacentTileInDirection(new Coordinates(1, 0), Direction.LEFT)).toBe(false);
		expect(board.hasAdjacentTileInDirection(new Coordinates(1, 0), Direction.RIGHT)).toBe(true);

		expect(board.hasAdjacentTileInDirection(new Coordinates(1, 1), Direction.UP)).toBe(false);
		expect(board.hasAdjacentTileInDirection(new Coordinates(1, 1), Direction.DOWN)).toBe(false);
		expect(board.hasAdjacentTileInDirection(new Coordinates(1, 1), Direction.LEFT)).toBe(false);
		expect(board.hasAdjacentTileInDirection(new Coordinates(1, 1), Direction.RIGHT)).toBe(false);

		expect(board.hasAdjacentTileInDirection(new Coordinates(1, 2), Direction.UP)).toBe(false);
		expect(board.hasAdjacentTileInDirection(new Coordinates(1, 2), Direction.DOWN)).toBe(false);
		expect(board.hasAdjacentTileInDirection(new Coordinates(1, 2), Direction.LEFT)).toBe(true);
		expect(board.hasAdjacentTileInDirection(new Coordinates(1, 2), Direction.RIGHT)).toBe(false);

		expect(board.hasAdjacentTileInDirection(new Coordinates(2, 0), Direction.UP)).toBe(false);
		expect(board.hasAdjacentTileInDirection(new Coordinates(2, 0), Direction.DOWN)).toBe(false);
		expect(board.hasAdjacentTileInDirection(new Coordinates(2, 0), Direction.LEFT)).toBe(false);
		expect(board.hasAdjacentTileInDirection(new Coordinates(2, 0), Direction.RIGHT)).toBe(false);

		expect(board.hasAdjacentTileInDirection(new Coordinates(2, 1), Direction.UP)).toBe(true);
		expect(board.hasAdjacentTileInDirection(new Coordinates(2, 1), Direction.DOWN)).toBe(false);
		expect(board.hasAdjacentTileInDirection(new Coordinates(2, 1), Direction.LEFT)).toBe(false);
		expect(board.hasAdjacentTileInDirection(new Coordinates(2, 1), Direction.RIGHT)).toBe(false);

		expect(board.hasAdjacentTileInDirection(new Coordinates(2, 2), Direction.UP)).toBe(false);
		expect(board.hasAdjacentTileInDirection(new Coordinates(2, 2), Direction.DOWN)).toBe(false);
		expect(board.hasAdjacentTileInDirection(new Coordinates(2, 2), Direction.LEFT)).toBe(false);
		expect(board.hasAdjacentTileInDirection(new Coordinates(2, 2), Direction.RIGHT)).toBe(false);
	});

	it("test default board", () => {
		const board = SchmubbleBoard.getDefault();
		expect(board.get(7, 7)?.getEffect()).toBe(StartEffect);
		expect(board.amountColumns).toBe(15);
		expect(board.amountRows).toBe(15);
	});

	it("should correctly identify the start tile", () => {
		const board = SchmubbleBoard.getDefault();
		const cell = board.get(7, 7);
		assertIsDefined(cell, "Start cell should not be null");
		expect(board.starts).toContain(cell);
	});

	it("should get cell from getExistingCell", () => {
		const board = new SchmubbleBoard(".. \n ..");
		const nonEmptyCell = board.getExistingCell(0, 1);
		expect(nonEmptyCell).not.toBeNull();
		expect(() => board.getExistingCell(0, 2)).toThrow("Cell at row 0 and column 2 is empty");
		expect(() => board.getExistingCell(0, 3)).toThrow("The cell at row 0 and column 3 does not exist");
	});
});
