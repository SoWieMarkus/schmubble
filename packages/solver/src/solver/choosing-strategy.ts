import type { PossibleMove } from "../board/possible-move";
import type { ChoosingStrategyTarget } from "./config";

export type Result = {
	move: PossibleMove;
	others: PossibleMove[];
};

export const getBestMove = (moves: PossibleMove[]): Result => {
	moves.sort((a, b) => b.score - a.score);
	return { move: moves[0], others: moves.slice(1) };
};

export const getRandomMove = (moves: PossibleMove[]): Result => {
	const index = Math.floor(Math.random() * moves.length);
	return { move: moves[index], others: moves.filter((_, i) => i !== index) };
};

export const getTargetMove = (
	moves: PossibleMove[],
	{ target, currentPoints, currentMove }: ChoosingStrategyTarget,
): Result => {
	moves.sort((a, b) => b.score - a.score);
	const currentAverage = currentPoints / currentMove;
	const closest = moves.reduce((closest, move) => {
		const average = (currentPoints + move.score) / (currentMove + 1);
		const currentDifference = Math.abs(currentAverage - target);
		const newDifference = Math.abs(average - target);

		if (newDifference < currentDifference) {
			return move;
		}

		return closest;
	}, moves[0]);
	return { move: closest, others: moves.filter((move) => move !== closest) };
};
