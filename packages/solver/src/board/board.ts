import { type Coordinates, Direction, Matrix } from "@schmubble/shared";
import {
	BORDER_CELL,
	DEFAULT_SCRABBLE_BOARD,
	EffectMapping,
	SCRABBLE_BOARD_MAX_SIZE,
	SCRABBLE_BOARD_MIN_SIZE,
	START_EFFECT_INDEX,
} from "../constants";
import { Cell } from "./cell";
import type { Tile } from "./tile";

export type TileMove = {
	coordinates: Coordinates;
	tile: Tile;
};

export class ScrabbleBoard extends Matrix<Cell | null> {
	public readonly starts: Cell[] = [];

	constructor(board: string) {
		const cells = board.split("\n").map((row) => row.split(""));
		const amountRows = cells.length;
		const amountColumns = Math.max(...cells.map((row) => row.length));

		if (amountRows < SCRABBLE_BOARD_MIN_SIZE || amountColumns < SCRABBLE_BOARD_MIN_SIZE) {
			throw new Error(`Board must be at least ${SCRABBLE_BOARD_MIN_SIZE}x${SCRABBLE_BOARD_MIN_SIZE}`);
		}

		if (amountRows > SCRABBLE_BOARD_MAX_SIZE || amountColumns > SCRABBLE_BOARD_MAX_SIZE) {
			throw new Error(`Board must be at most ${SCRABBLE_BOARD_MAX_SIZE}x${SCRABBLE_BOARD_MAX_SIZE}`);
		}

		super(amountRows, amountColumns, (row, column) => {
			const value = cells[row][column];
			if (value === BORDER_CELL || value === undefined) {
				return null;
			}

			const cell = new Cell(row, column);
			const effect = EffectMapping[value];
			if (effect === undefined) {
				throw new Error(`Invalid character ${value} at row ${row} and column ${column}`);
			}

			cell.setEffect(effect);
			return cell;
		});

		for (const cell of this) {
			if (cell === null) continue;
			if (cell.getEffect() === EffectMapping[START_EFFECT_INDEX]) {
				this.starts.push(cell);
			}
		}
	}

	public getAmountOfTiles() {
		let count = 0;
		for (const cell of this) {
			if (cell?.isEmpty) continue;
			count++;
		}
		return count;
	}

	public get isEmpty() {
		return this.getAmountOfTiles() === 0;
	}

	public isStartCell(cell: Cell) {
		for (const start of this.starts) {
			if (cell.row === start.row && cell.column === start.column) {
				return true;
			}
		}
		return false;
	}

	public hasAdjacentTile(coordinates: Coordinates) {
		const hasTileUp = this.hasAdjacentTileInDirection(coordinates, Direction.UP);
		const hasTileDown = this.hasAdjacentTileInDirection(coordinates, Direction.DOWN);
		const hasTileLeft = this.hasAdjacentTileInDirection(coordinates, Direction.LEFT);
		const hasTileRight = this.hasAdjacentTileInDirection(coordinates, Direction.RIGHT);

		return hasTileUp || hasTileDown || hasTileLeft || hasTileRight;
	}

	public getFirstAdjacentTile(coordinates: Coordinates) {
		if (this.hasAdjacentTileInDirection(coordinates, Direction.UP)) {
			return this.getByCoordinates(coordinates.move(Direction.UP));
		}

		if (this.hasAdjacentTileInDirection(coordinates, Direction.DOWN)) {
			return this.getByCoordinates(coordinates.move(Direction.DOWN));
		}

		if (this.hasAdjacentTileInDirection(coordinates, Direction.LEFT)) {
			return this.getByCoordinates(coordinates.move(Direction.LEFT));
		}

		if (this.hasAdjacentTileInDirection(coordinates, Direction.RIGHT)) {
			return this.getByCoordinates(coordinates.move(Direction.RIGHT));
		}

		return null;
	}

	public hasAdjacentTileInDirection(coordinates: Coordinates, direction: Direction) {
		const adjacentCoordinates = coordinates.move(direction);
		if (!this.inside(adjacentCoordinates.row, adjacentCoordinates.column)) return false;
		const cell = this.getByCoordinates(adjacentCoordinates);
		return cell !== null && !cell.isEmpty;
	}

	public setTile(row: number, column: number, tile: Tile, locked = true) {
		const cell = this.get(row, column);
		if (cell === null) {
			throw new Error(`Cell at row ${row} and column ${column} is null`);
		}
		cell.setTile(tile, locked);
	}

	public getExistingCell(row: number, column: number) {
		const cell = this.get(row, column);
		if (cell === null) throw new Error(`Cell at row ${row} and column ${column} is empty`);
		return cell;
	}

	public static getDefault() {
		return new ScrabbleBoard(DEFAULT_SCRABBLE_BOARD);
	}

	public getUnlockedCellsWithTiles() {
		const cells: Cell[] = [];
		for (const cell of this) {
			if (cell !== null && !cell.isLocked() && !cell.isEmpty) {
				cells.push(cell);
			}
		}
		return cells;
	}

	public lock() {
		for (const cell of this) {
			if (cell !== null && !cell.isEmpty) {
				cell.lock();
			}
		}
	}
}
