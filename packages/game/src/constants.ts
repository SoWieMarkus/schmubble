import {
	DoubleCharacterEffect,
	DoubleWordEffect,
	type Effect,
	StartEffect,
	TripleCharacterEffect,
	TripleWordEffect,
} from "./board/effect";

export const RACK_SIZE = 7;
export const BINGO_SCORE = 50;
export const DOUBLE_CHARACTER_EFFECT_INDEX = "1";
export const TRIPLE_CHARACTER_EFFECT_INDEX = "2";
export const DOUBLE_WORD_EFFECT_INDEX = "3";
export const TRIPLE_WORD_EFFECT_INDEX = "4";
export const BORDER_CELL = " ";
export const EMPTY_CELL = ".";
export const START_EFFECT_INDEX = "S";
export const JOKER_CHARACTER = "*";
export const DEFAULT_SCRABBLE_BOARD = `4..1...4...1..4
.3...2...2...3.
..3...1.1...3..
1..3...1...3..1
....3.....3....
.2...2...2...2.
..1...1.1...1..
4..1...S...1..4
..1...1.1...1..
.2...2...2...2.
....3.....3....
1..3...1...3..1
..3...1.1...3..
.3...2...2...3.
4..1...4...1..4`;

export const SCRABBLE_BOARD_MIN_SIZE = 2;
export const SCRABBLE_BOARD_MAX_SIZE = 32;

export const EffectMapping: Record<string, Effect | null> = {};
EffectMapping[DOUBLE_CHARACTER_EFFECT_INDEX] = DoubleCharacterEffect;
EffectMapping[TRIPLE_CHARACTER_EFFECT_INDEX] = TripleCharacterEffect;
EffectMapping[DOUBLE_WORD_EFFECT_INDEX] = DoubleWordEffect;
EffectMapping[TRIPLE_WORD_EFFECT_INDEX] = TripleWordEffect;
EffectMapping[START_EFFECT_INDEX] = StartEffect;
EffectMapping[EMPTY_CELL] = null;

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


export const ALPHABET = [
	"a",
	"b",
	"c",
	"d",
	"e",
	"f",
	"g",
	"h",
	"i",
	"j",
	"k",
	"l",
	"m",
	"n",
	"o",
	"p",
	"q",
	"r",
	"s",
	"t",
	"u",
	"v",
	"w",
	"x",
	"y",
	"z",
	"ä",
	"ö",
	"ü",
];
