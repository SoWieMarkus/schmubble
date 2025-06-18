import { calculateTemplates } from "./calculate-templates";
import { getBestMove, getRandomMove, getTargetMove } from "./choosing-strategy";
import type { SolveConfig } from "./config";
import { fillTemplate } from "./fill-template";
import { filterPossibleMoves } from "./filter-moves";

export const solve = (config: SolveConfig) => {
	const templates = calculateTemplates(config.board);
	const unfilteredPossibleMoves = templates.flatMap((template) => fillTemplate(template, config));
	const possibleMoves = filterPossibleMoves(unfilteredPossibleMoves);

	if (possibleMoves.length === 0) {
		return null;
	}

	const { strategy } = config;
	switch (strategy.type) {
		case "random":
			return getRandomMove(possibleMoves);
		case "best":
			return getBestMove(possibleMoves);
		case "target":
			return getTargetMove(possibleMoves, strategy);
	}
};
