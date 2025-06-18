import { Coordinates } from "@schmubble/shared";
import { EMPTY_CELL } from "../constants";
import type { Effect } from "./effect";
import type { Tile } from "./tile";

export class Cell {
	public readonly coordinates: Coordinates;

	constructor(
		public readonly row: number,
		public readonly column: number,
	) {
		this.coordinates = new Coordinates(row, column);
	}

	private tile: Tile | null = null;
	private effect: Effect | null = null;
	private locked = false;

	public get isEmpty(): boolean {
		return this.tile === null;
	}

	public setTile(tile: Tile, isLocked = true) {
		this.tile = tile;
		this.locked = isLocked;
	}

	public removeTile() {
		this.tile = null;
		this.locked = false;
	}

	public setEffect(effect: Effect | null) {
		this.effect = effect;
	}

	/**
	 * @returns the effect of the cell if it is not locked
	 */

	public getEffect() {
		if (this.isLocked()) return null;
		return this.effect;
	}

	/**
	 * @returns the effect of the cell without checking if it is locked
	 */
	public getUnsafeEffect() {
		return this.effect;
	}

	public isLocked() {
		return this.locked;
	}

	public lock() {
		if (this.isEmpty) throw new Error("Cannot lock an empty cell");
		this.locked = true;
	}

	public toString() {
		return this.tile === null ? EMPTY_CELL : this.tile.character;
	}

	public clone() {
		const cell = new Cell(this.row, this.column);
		if (this.tile !== null) {
			cell.setTile(this.tile.clone(), this.locked);
		}
		cell.effect = this.effect;
		return cell;
	}

	public getTile() {
		return this.tile;
	}
}
