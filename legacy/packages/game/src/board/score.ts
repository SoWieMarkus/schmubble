import type { Cell } from "./cell";

export const getScoreFromCells = (cells: Cell[]) => {
	let score = 0;
	let totalMultiplier = 1;

	for (const cell of cells) {
		const tile = cell.getTile();
		if (tile === null) throw new Error("Illegal State: Tile is null");
		const effect = cell.getEffect();
		const characterMultiplier = effect === null ? 1 : effect.characterMultiplier;
		const wordMultiplier = effect === null ? 1 : effect.wordMultiplier;
		const tileScore = tile.score * characterMultiplier;

		score += tileScore;
		totalMultiplier *= wordMultiplier;
	}

	return score * totalMultiplier;
};
