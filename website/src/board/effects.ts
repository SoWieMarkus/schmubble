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

export const DOUBLE_CHARACTER_EFFECT_INDEX = "1";
export const TRIPLE_CHARACTER_EFFECT_INDEX = "2";
export const DOUBLE_WORD_EFFECT_INDEX = "3";
export const TRIPLE_WORD_EFFECT_INDEX = "4";
export const BORDER_CELL = "#";
export const START_EFFECT_INDEX = "S";
export const EMPTY_CELL = ".";
export const EffectMapping: Record<string, Effect | null> = {};

EffectMapping[DOUBLE_CHARACTER_EFFECT_INDEX] = DoubleCharacterEffect;
EffectMapping[TRIPLE_CHARACTER_EFFECT_INDEX] = TripleCharacterEffect;
EffectMapping[DOUBLE_WORD_EFFECT_INDEX] = DoubleWordEffect;
EffectMapping[TRIPLE_WORD_EFFECT_INDEX] = TripleWordEffect;
EffectMapping[START_EFFECT_INDEX] = StartEffect;
EffectMapping[EMPTY_CELL] = null;