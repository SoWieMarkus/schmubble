import type { SchmubbleBoard, Tile } from "@schmubble/game";
import type { Trie } from "../trie/trie";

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
	board: SchmubbleBoard;
	rack: Tile[];
	strategy: ChoosingStrategy;
};
