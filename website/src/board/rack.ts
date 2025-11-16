import { Tile } from "./tile";

export const RACK_SIZE = 7;

// TODO: Test me
export class Rack {

    private readonly tiles: (Tile | null)[];

    constructor(tiles: Tile[]) {
        this.tiles = new Array(7).fill(null);
        if (tiles.length > RACK_SIZE) {
            throw new Error(`Rack can only hold ${RACK_SIZE} tiles`);
        }
        for (let i = 0; i < tiles.length; i++) {
            this.tiles[i] = tiles[i];
        }
    }

    public pop(index: number): Tile {
        if (index < 0 || index >= RACK_SIZE) {
            throw new Error(`Index must be between 0 and ${RACK_SIZE - 1}`);
        }
        const tile = this.tiles[index];
        if (tile === null) {
            throw new Error(`No tile at index ${index} to pop`);
        }
        this.tiles[index] = null;
        return tile;
    }

    public push(tile: Tile): void {
        const emptyIndex = this.tiles.findIndex(t => t === null);
        if (emptyIndex === -1) {
            throw new Error("Rack is full");
        }
        this.tiles[emptyIndex] = tile;
    }

    *[Symbol.iterator](): IterableIterator<Tile | null> {
        for (const tile of this.tiles) {
            yield tile;
        }
    }

    public getTileAtIndex(index: number): Tile | null {
        if (index < 0 || index >= RACK_SIZE) {
            throw new Error(`Index must be between 0 and ${RACK_SIZE - 1}`);
        }
        return this.tiles[index];
    }
}