import type { PossibleMove } from "../board/possible-move";

export const filterPossibleMoves = (moves: PossibleMove[]): PossibleMove[] => {
	const hashes = new Set<string>();
	const uniqueMoves: PossibleMove[] = [];

	for (const move of moves) {
		const hash = move.getHash();

		if (!hashes.has(hash)) {
			hashes.add(hash);
			uniqueMoves.push(move);
		}
	}

	return uniqueMoves;
};
