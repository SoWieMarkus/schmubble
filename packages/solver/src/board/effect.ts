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

const BG_YELLOW = "\x1b[43m";
const BG_RED = "\x1b[41m";
const BG_CYAN = "\x1b[46m";
const BG_BLUE = "\x1b[44m";

export const EffectColor = {
	"triple-word": BG_RED,
	"double-word": BG_YELLOW,
	"triple-character": BG_BLUE,
	"double-character": BG_CYAN,
	start: BG_YELLOW,
};
