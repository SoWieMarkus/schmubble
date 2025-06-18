import { type Axis, getOppositeAxis } from "@schmubble/shared";
import type { Cell, ScrabbleBoard } from ".";
import { RACK_SIZE } from "../constants";

export class Template {
	constructor(
		public readonly board: ScrabbleBoard,
		public readonly cells: Cell[],
		public readonly axis: Axis,
	) {}

	public amountOfEmptyCells() {
		let amount = 0;
		for (const cell of this.cells) {
			if (!cell.isEmpty) continue;
			amount++;
		}
		return amount;
	}

	public getAmountOfNonLockedCells() {
		let amount = 0;
		for (const cell of this.cells) {
			if (cell.isLocked()) continue;
			amount++;
		}
		return amount;
	}

	public get valid() {
		const amountOfEmptyCells = this.getAmountOfNonLockedCells();
		const isUsedCellsCountInRange = amountOfEmptyCells >= 1 && amountOfEmptyCells <= RACK_SIZE;
		const hasNonEmptyCells = this.cells.some((cell) => !cell.isEmpty);
		// we don't need to check if the board is empty since we allow multiple start block
		const isStartMove = this.cells.some((cell) => this.board.isStartCell(cell) && cell.isEmpty);
		const collides = this.cells.some((cell) => this.board.hasAdjacentTile(cell.coordinates) && cell.isEmpty);
		return isUsedCellsCountInRange && (hasNonEmptyCells || collides || isStartMove);
	}

	public indexOfFirstEmptyCell() {
		return this.cells.findIndex((cell) => cell.isEmpty);
	}

	public toString() {
		return this.cells.reduce((result, cell) => result + cell.toString(), "");
	}

	public getAdjacentWords() {
		const adjacentTemplates: Template[] = [];
		const orthogonalAxis = getOppositeAxis(this.axis);

		const cellsWithAdjacentWords = this.cells.filter((cell) => {
			const hasAdjacentTileForward = this.board.hasAdjacentTileInDirection(cell.coordinates, orthogonalAxis.forward);
			const hasAdjacentTileBackward = this.board.hasAdjacentTileInDirection(cell.coordinates, orthogonalAxis.backward);
			return !cell.isLocked() && (hasAdjacentTileForward || hasAdjacentTileBackward);
		});

		for (const cell of cellsWithAdjacentWords) {
			const previousCells: Cell[] = [];
			let currentCoordinate = cell.coordinates;

			while (this.board.hasAdjacentTileInDirection(currentCoordinate, orthogonalAxis.backward)) {
				currentCoordinate = currentCoordinate.move(orthogonalAxis.backward);
				const previousCell = this.board.getByCoordinates(currentCoordinate);
				if (previousCell === null) {
					throw new Error("Illegal State: Cell is null");
				}
				previousCells.unshift(previousCell);
			}

			const nextCells: Cell[] = [];

			currentCoordinate = cell.coordinates;
			while (this.board.hasAdjacentTileInDirection(currentCoordinate, orthogonalAxis.forward)) {
				currentCoordinate = currentCoordinate.move(orthogonalAxis.forward);
				const nextCell = this.board.getByCoordinates(currentCoordinate);
				if (nextCell === null) {
					throw new Error("Illegal State: Cell is null");
				}
				nextCells.push(nextCell);
			}

			const cells = [...previousCells, cell, ...nextCells];
			if (cells.length === 1) continue;

			const template = new Template(this.board, cells, orthogonalAxis);
			adjacentTemplates.push(template);
		}
		return adjacentTemplates;
	}

	public clone() {
		const cells = this.cells.map((cell) => cell.clone());
		return new Template(this.board, cells, this.axis);
	}
}
