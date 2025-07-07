import {
	Axes,
	type Axis,
	type Cell,
	Constants,
	getScoreFromCells,
	type SchmubbleBoard,
} from "@schmubble/game";
import type { Trie } from "../trie/trie";
import { Template } from "./template";

export const getPrefix = (board: SchmubbleBoard, start: Cell, axis: Axis) => {
	const prefix: Cell[] = [];
	let currentCoordinate = start.coordinates;
	while (board.hasAdjacentTileInDirection(currentCoordinate, axis.backward)) {
		currentCoordinate = currentCoordinate.move(axis.backward);
		const previousCell = board.getByCoordinates(currentCoordinate);
		if (previousCell === null) {
			throw new Error("Illegal State: Cell is null");
		}
		prefix.unshift(previousCell);
	}
	return prefix;
};

export const getSuffix = (board: SchmubbleBoard, start: Cell, axis: Axis) => {
	const suffix: Cell[] = [];
	let currentCoordinate = start.coordinates;
	while (board.hasAdjacentTileInDirection(currentCoordinate, axis.forward)) {
		currentCoordinate = currentCoordinate.move(axis.forward);
		const nextCell = board.getByCoordinates(currentCoordinate);
		if (nextCell === null) {
			throw new Error("Illegal State: Cell is null");
		}
		suffix.push(nextCell);
	}
	return suffix;
};

export class PossibleMove {
	public readonly template: Template;
	public readonly adjacentWords: Template[];
	public readonly board: SchmubbleBoard;
	public readonly score: number;

	public static from(board: SchmubbleBoard, trie: Trie) {
		const unlockedCellsWithTiles = board.getUnlockedCellsWithTiles();

		if (unlockedCellsWithTiles.length === 0) return null;

		if (unlockedCellsWithTiles.length === 1) {
			const cell = unlockedCellsWithTiles[0];
			const adjacent = board.getFirstAdjacentTile(cell.coordinates);
			if (adjacent === null) {
				return null;
			}
			unlockedCellsWithTiles.push(adjacent);
		}

		// Check if all tiles are on the same row or column
		const sameRow = unlockedCellsWithTiles.every((cell) => cell.row === unlockedCellsWithTiles[0].row);
		const sameColumn = unlockedCellsWithTiles.every((cell) => cell.column === unlockedCellsWithTiles[0].column);

		if (!sameRow && !sameColumn) return null;

		const axis = sameRow ? Axes.HORIZONTAL : Axes.VERTICAL;

		// sort the cells by their position
		unlockedCellsWithTiles.sort((a, b) => {
			if (axis === Axes.HORIZONTAL) {
				return a.column - b.column;
			}
			return a.row - b.row;
		});

		const start = unlockedCellsWithTiles[0];

		// Get all adjacent tiles before the start cell of the template
		// to create the prefix of the word
		const prefix = getPrefix(board, start, axis);

		// get all adjacent tiles after the start cell
		const suffix = getSuffix(board, start, axis);

		const wordCells = [...prefix, start, ...suffix];

		// check if all unlocked tiles are part of the word
		// otherwise we would have a gap in the word
		if (!unlockedCellsWithTiles.every((cell) => wordCells.includes(cell))) {
			return null;
		}

		const template = new Template(board, wordCells, axis);
		if (!template.valid) {
			return null;
		}

		const newWord = template.toString();

		if (!trie.hasWord(newWord) || !template.getAdjacentWords().every((template) => trie.hasWord(template.toString()))) {
			return null;
		}

		return new PossibleMove(template, template.toString());
	}

	constructor(
		template: Template,
		public readonly word: string,
	) {
		this.template = template.clone();
		this.adjacentWords = template.getAdjacentWords();
		this.board = template.board;

		const isBingo = template.getAmountOfNonLockedCells() === Constants.RACK_SIZE;
		const bonus = isBingo ? Constants.BINGO_SCORE : 0;
		this.score =
			bonus +
			this.adjacentWords.reduce(
				(score, template) => score + getScoreFromCells(template.cells),
				getScoreFromCells(template.cells),
			);
	}

	public getHash() {
		return this.template.cells
			.filter((cell) => !cell.isLocked())
			.map((cell) => {
				const tile = cell.getTile();
				const { row, column } = cell;
				if (tile === null) {
					return [row, column, Constants.EMPTY_CELL].join(",");
				}
				const blank = tile.isJoker ? "!" : "";
				return [row, column, tile.character + blank].join(",");
			})
			.join("-");
	}

	public print(showEffects = false) {
		const RESET = "\x1b[0m";
		const YELLOW = "\x1b[33m";
		const BG_MAGENTA = "\x1b[45m";

		const display = new Array(this.board.amountRows)
			.fill(null)
			.map(() => new Array(this.board.amountColumns).fill(null));
		const highlights = new Array(this.board.amountRows)
			.fill(null)
			.map(() => new Array(this.board.amountColumns).fill(""));

		for (const cell of this.template.board) {
			if (cell === null) continue;
			const tile = cell.getTile();

			if (tile !== null) {
				display[cell.row][cell.column] = tile.character;
				continue;
			}
			const effect = cell.getEffect();
			if (effect === null || !showEffects) {
				display[cell.row][cell.column] = Constants.EMPTY_CELL;
				continue;
			}
			highlights[cell.row][cell.column] = Constants.EffectColor[effect.type];
		}

		for (const word of this.adjacentWords) {
			for (const cell of word.cells) {
				highlights[cell.row][cell.column] = BG_MAGENTA;
			}
		}

		for (const cell of this.template.cells) {
			if (cell.isLocked()) {
				highlights[cell.row][cell.column] = BG_MAGENTA;
				continue;
			}
			const tile = cell.getTile();
			if (tile !== null) {
				display[cell.row][cell.column] = tile.isJoker ? Constants.JOKER_CHARACTER : tile.character;
			}
			highlights[cell.row][cell.column] = BG_MAGENTA + YELLOW;
		}

		let result = "";

		for (let row = 0; row < this.board.amountRows; row++) {
			let line = "";
			for (let column = 0; column < this.board.amountColumns; column++) {
				const letter = display[row][column];
				const highlight = highlights[row][column];
				line += (highlight ?? "") + (letter ?? Constants.BORDER_CELL) + RESET;
			}
			result += `${line}\n`;
		}

		result += `\n\nWord: ${this.word}\nScore: ${this.score}\n`;
		console.log(result);
	}

	public getTiles() {
		return this.template.cells
			.filter((cell) => !cell.isLocked() && !cell.isEmpty)
			.map((cell) => {
				const tile = cell.getTile();
				if (tile === null) {
					throw new Error("Illegal State: Tile is null");
				}
				return {
					coordinates: cell.coordinates,
					tile,
				};
			});
	}
}
