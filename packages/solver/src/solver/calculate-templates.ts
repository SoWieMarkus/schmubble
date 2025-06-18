import { Axes, type Axis } from "@schmubble/shared";
import type { Cell, ScrabbleBoard } from "../board";
import { Template } from "../board/template";

export const calculateStartIndices = (cells: (Cell | null)[]): number[] => {
	if (cells.length === 0) return [];
	const startIndices: number[] = [];

	// last cell can never be a start index
	// every cell after a null cell can be a start index
	// here it doesn't matter if the cell has a tile, because then the tile will be the start of the word
	// otherwise the cell before the current cell must be empty (so a new word starts, and not a continuation of the previous word)
	for (let startIndex = 0; startIndex < cells.length - 1; startIndex++) {
		const currentCell = cells[startIndex];
		const nextCell = cells[startIndex + 1];

		if (currentCell === null || nextCell === null) {
			continue;
		}

		if (startIndex === 0) {
			startIndices.push(startIndex);
			continue;
		}

		const previousCell = cells[startIndex - 1];
		if (previousCell === null || previousCell.isEmpty) {
			startIndices.push(startIndex);
		}
	}

	return startIndices;
};

export const calculateEndIndices = (cells: (Cell | null)[], startIndex: number) => {
	const hasNoCells = cells.length === 0;
	const isOutsideRange = startIndex >= cells.length - 1;
	// check if immediately the first cell is null
	// otherwise "filled null filled empty" with startindex 0 would return [3] which is incorrect
	// basically we would be at a border with a word length of 1.
	const nextCellIsNull = cells[startIndex + 1] === null;
	if (hasNoCells || isOutsideRange || nextCellIsNull) return [];

	const endIndices: number[] = [];

	let foundNull = false;

	// if the next cell is empty, then the word can end there, otherwise it would connect to the next word
	// word will end if the next cell is null because then we reached a border
	// if we reach a border we can't continue the word any further and we break
	for (let endIndex = startIndex + 1; endIndex < cells.length - 1; endIndex++) {
		const nextCell = cells[endIndex + 1];

		if (nextCell === null) {
			foundNull = true;
			endIndices.push(endIndex);
			break;
		}

		if (nextCell.isEmpty) {
			endIndices.push(endIndex);
		}
	}

	// if not found null (border inside the board), then the last cell is always a valid end index
	// the last cell is also not null, because then the loop would have stopped
	if (!foundNull) {
		const lastIndex = cells.length - 1;
		endIndices.push(lastIndex);
	}

	return endIndices;
};

export const calculateTemplate = (board: ScrabbleBoard, cells: (Cell | null)[], axis: Axis) => {
	const startIndices = calculateStartIndices(cells);
	return startIndices.flatMap((startIndex) => {
		const endIndices = calculateEndIndices(cells, startIndex);
		const templates = [];
		for (const endIndex of endIndices) {
			const templateCells = cells.slice(startIndex, endIndex + 1);
			if (templateCells.includes(null)) {
				throw new Error("Illegal State: Template contains null cells");
			}
			const template = new Template(board, templateCells as Cell[], axis);

			if (!template.valid) continue;
			templates.push(template);
		}

		return templates;
	});
};

export const calculateHorizontalTemplates = (board: ScrabbleBoard) => {
	const horizontalVectors = Array.from({ length: board.amountRows }, (_, index) => board.getRow(index));
	return horizontalVectors.flatMap((row) => calculateTemplate(board, row, Axes.HORIZONTAL));
};

export const calculateVerticalTemplates = (board: ScrabbleBoard) => {
	const verticalVectors = Array.from({ length: board.amountColumns }, (_, index) => board.getColumn(index));
	return verticalVectors.flatMap((column) => calculateTemplate(board, column, Axes.VERTICAL));
};

export const calculateTemplates = (board: ScrabbleBoard) => {
	const horizontal = calculateHorizontalTemplates(board);
	const vertical = calculateVerticalTemplates(board);
	return [...horizontal, ...vertical];
};
