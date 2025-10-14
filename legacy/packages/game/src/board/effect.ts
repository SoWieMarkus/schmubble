export type Effect = {
	characterMultiplier: number;
	wordMultiplier: number;
	type: "triple-word" | "double-word" | "triple-character" | "double-character" | "start";
};

export const TripleWordEffect: Effect = {
	characterMultiplier: 1,
	wordMultiplier: 3,
	type: "triple-word",
};

export const DoubleWordEffect: Effect = {
	characterMultiplier: 1,
	wordMultiplier: 2,
	type: "double-word",
};

export const TripleCharacterEffect: Effect = {
	characterMultiplier: 3,
	wordMultiplier: 1,
	type: "triple-character",
};

export const DoubleCharacterEffect: Effect = {
	characterMultiplier: 2,
	wordMultiplier: 1,
	type: "double-character",
};

export const StartEffect: Effect = {
	characterMultiplier: 1,
	wordMultiplier: 2,
	type: "start",
};
