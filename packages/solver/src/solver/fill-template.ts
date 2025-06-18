import { PossibleMove } from "../board/possible-move";
import type { Template } from "../board/template";
import { ALPHABET, EMPTY_CELL } from "../constants";
import type { SolveConfig } from "./config";

export const fillTemplateRecursive = (
	template: Template,
	possibleMoves: PossibleMove[],
	word: string,
	config: SolveConfig,
) => {
	const { trie, rack } = config;

	if (template.amountOfEmptyCells() === 0) {
		const adjacentWords = template.getAdjacentWords().map((template) => template.toString());
		if (trie.hasWord(word) && adjacentWords.every((word) => trie.hasWord(word))) {
			possibleMoves.push(new PossibleMove(template, word));
		}
		return;
	}

	const indexOfFirstEmptyCell = template.indexOfFirstEmptyCell();
	const indexOfFirstEmptyLetter = word.indexOf(EMPTY_CELL);
	const prefix = word.substring(0, indexOfFirstEmptyLetter);
	const suffix = word.substring(indexOfFirstEmptyLetter + 1);

	for (let tileIndex = 0; tileIndex < rack.length; tileIndex++) {
		const tile = rack[tileIndex];
		template.cells[indexOfFirstEmptyCell].setTile(tile, false);

		const charactersToCheck = tile.isJoker ? ALPHABET : [tile.character];
		const amountOfEmptyCells = template.amountOfEmptyCells();

		for (const character of charactersToCheck) {
			const newWordPrefix = prefix + character;
			const newWord = newWordPrefix + suffix;

			tile.character = character;

			if (amountOfEmptyCells === 0) {
				if (
					trie.hasWord(newWord) &&
					template.getAdjacentWords().every((template) => trie.hasWord(template.toString()))
				) {
					possibleMoves.push(new PossibleMove(template, newWord));
				}
			} else if (trie.hasPrefix(newWordPrefix)) {
				rack.splice(tileIndex, 1);
				fillTemplateRecursive(template, possibleMoves, newWord, config);
				rack.splice(tileIndex, 0, tile);
			}
		}

		template.cells[indexOfFirstEmptyCell].removeTile();
	}
};

export const fillTemplate = (template: Template, config: SolveConfig) => {
	if (template.amountOfEmptyCells() > config.rack.length) return [];

	const possibleMove: PossibleMove[] = [];

	fillTemplateRecursive(template, possibleMove, template.toString(), config);

	return possibleMove;
};
