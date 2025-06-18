import type { Tile } from "./tile";

export class Rack {
	public readonly tiles: Tile[] = [];

	public remove(tile: Tile) {
		const index = this.tiles.indexOf(tile);
		if (index === -1) {
			throw new Error("Tile not found in rack");
		}
		this.tiles.splice(index, 1);
	}
}
