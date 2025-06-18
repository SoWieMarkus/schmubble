import type { ScrabbleBoard, Tile } from "../board";
import type { Trie } from "./trie";

export type ChoosingStrategyRandom = {
	type: "random";
};

export type ChoosingStrategyBest = {
	type: "best";
};

export type ChoosingStrategyTarget = {
	type: "target";
	target: number;
	currentPoints: number;
	currentMove: number;
};

export type ChoosingStrategy = ChoosingStrategyRandom | ChoosingStrategyBest | ChoosingStrategyTarget;

export type SolveConfig = {
	trie: Trie;
	board: ScrabbleBoard;
	rack: Tile[];
	strategy: ChoosingStrategy;
};
