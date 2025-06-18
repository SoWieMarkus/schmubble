import { JOKER_CHARACTER } from "../constants";

export type TileConfig = {
	character: string;
	score: number;
	isJoker?: boolean;
	highlight?: boolean;
	round?: number | null;
	player?: number | null;
};

export class Tile {
	public character: string;
	public isJoker: boolean;
	public player: number | null = null;
	public round: number | null = null;
	public highlight = false;
	public readonly score: number;

	public static character(id: number, character: string, score: number) {
		return new Tile(id, {
			character,
			score,
		});
	}

	public static joker(id: number) {
		return new Tile(id, {
			character: JOKER_CHARACTER,
			score: 0,
			isJoker: true,
		});
	}

	constructor(
		public readonly id: number,
		config: TileConfig,
	) {
		this.character = config.character;
		this.isJoker = config.isJoker ?? false;
		this.score = config.score;
		this.highlight = config.highlight ?? false;
		this.round = config.round ?? null;
		this.player = config.player ?? null;
	}

	public clone() {
		const tile = new Tile(this.id, {
			character: this.character,
			score: this.score,
			isJoker: this.isJoker,
			highlight: this.highlight,
			player: this.player,
			round: this.round,
		});
		return tile;
	}
}
