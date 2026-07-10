import { Cell } from "./cell";
import { Coordinate } from "./coordinate";
import { EffectMapping } from "./effects";
import { Placement } from "./placement";
import { Tile } from "./tile";

export const SCRABBLE_BOARD_MIN_SIZE = 5;
export const SCRABBLE_BOARD_MAX_SIZE = 30;

export class Board {

    public readonly cells: (Cell | null)[][];

    constructor(
        public readonly amountRows: number,
        public readonly amountColumns: number,
        initialize: (row: number, column: number) => Cell | null,
    ) {
        if (amountRows < SCRABBLE_BOARD_MIN_SIZE || amountColumns < SCRABBLE_BOARD_MIN_SIZE) {
            throw new Error("The amount of rows and columns must be greater than or equal to 5");
        }

        if (amountRows % 1 !== 0 || amountColumns % 1 !== 0) {
            throw new Error("The amount of rows and columns must be an integer");
        }

        if (amountColumns > SCRABBLE_BOARD_MAX_SIZE || amountRows > SCRABBLE_BOARD_MAX_SIZE) {
            throw new Error("The amount of rows and columns must be less than or equal to 30");
        }

        this.cells = [];
        for (let row = 0; row < amountRows; row++) {
            const rowArray: (Cell | null)[] = [];
            for (let column = 0; column < amountColumns; column++) {
                rowArray.push(initialize(row, column));
            }
            this.cells.push(rowArray);
        }
    }

    public static fromString(representation: string) {
        const cells = representation.split("\n").map((row) => row.split(""));
        const amountRows = cells.length;
        const amountColumns = Math.max(...cells.map((row) => row.length));

        if (amountRows < SCRABBLE_BOARD_MIN_SIZE || amountColumns < SCRABBLE_BOARD_MIN_SIZE) {
            throw new Error(`Board must be at least ${SCRABBLE_BOARD_MIN_SIZE}x${SCRABBLE_BOARD_MIN_SIZE}`);
        }

        if (amountRows > SCRABBLE_BOARD_MAX_SIZE || amountColumns > SCRABBLE_BOARD_MAX_SIZE) {
            throw new Error(`Board must be at most ${SCRABBLE_BOARD_MAX_SIZE}x${SCRABBLE_BOARD_MAX_SIZE}`);
        }

        const board = new Board(amountRows, amountColumns, (row, column) => {
            const value = cells[row][column];
            if (value === undefined) {
                throw new Error(`Row ${row} is shorter than expected`);
            }

            if (value === "#") {
                return null
            }

            const effect = EffectMapping[value];
            if (effect === undefined) {
                throw new Error(`Invalid character ${value} at row ${row} and column ${column}`);
            }
            return {
                coordinate: { row, column },
                effect: effect,
                tile: null,
                locked: false,
            }
        });

        return board;
    }

    public inside(row: number, column: number): boolean {
        return row >= 0 && row < this.amountRows && column >= 0 && column < this.amountColumns;
    }

    public get(row: number, column: number): Cell | null {
        if (!this.inside(row, column)) {
            throw new Error(`The cell at row ${row} and column ${column} does not exist`);
        }
        return this.cells[row][column];
    }

    public getByCoordinates({ row, column }: Coordinate) {
        return this.get(row, column);
    }

    public foreach(callback: (row: number, column: number, value: Cell | null) => void) {
        for (let row = 0; row < this.amountRows; row++) {
            for (let column = 0; column < this.amountColumns; column++) {
                callback(row, column, this.get(row, column));
            }
        }
    }

    *[Symbol.iterator](): IterableIterator<Cell | null> {
        for (let row = 0; row < this.amountRows; row++) {
            for (let column = 0; column < this.amountColumns; column++) {
                yield this.get(row, column);
            }
        }
    }

    // TODO: Test me
    public setTile(lock: boolean, ...placement: Placement[]) {
        for (const p of placement) {
            const cell = this.getByCoordinates(p.coordinate);
            if (cell === null) {
                throw new Error(`Cannot place tile at row ${p.coordinate.row} and column ${p.coordinate.column} because there is no cell`);
            }
            if (cell.locked) {
                continue;
            }

            // Need to build a new cell here so that the angular change detection is triggered.
            this.cells[p.coordinate.row][p.coordinate.column] = {
                effect: cell.effect,
                coordinate: p.coordinate,
                tile: p.tile,
                locked: lock,
            }
        }
    }

    // TODO: Test me
    public removeTile(...coordinates: Coordinate[]) {
        for (const coord of coordinates) {
            const cell = this.getByCoordinates(coord);
            if (cell === null) {
                throw new Error(`Cannot remove tile at row ${coord.row} and column ${coord.column} because there is no cell`);
            }
            if (cell.locked) {
                continue;
            }
            // Need to build a new cell here so that the angular change detection is triggered.
            this.cells[coord.row][coord.column] = {
                effect: cell.effect,
                coordinate: coord,
                tile: null,
                locked: false,
            }
        }
    }

    // TODO: Test me
    public getTile(coordinate: Coordinate) {
        const cell = this.getByCoordinates(coordinate);
        if (cell === null) {
            throw new Error(`Cannot get tile at row ${coordinate.row} and column ${coordinate.column} because there is no cell`);
        }
        return cell.tile;
    }

    public returnTiles(): Tile[] {
        const tiles: Tile[] = [];
        this.foreach((row, column, cell) => {
            if (cell === null || cell.tile === null || cell.locked) {
                return;
            }
            tiles.push(cell.tile);
            this.removeTile({ row, column });
        });
        return tiles;
    }

    public getPlacedTiles() {
        const placements = [];
        for (const cell of this) {
            if (cell === null || cell.tile === null || cell.locked) continue;
            const coordinate = cell.coordinate;
            const tile = cell.tile;
            placements.push({ coordinate, tile });
        }
        return placements;
    }

    public validate() {
        const placedTiles = this.getPlacedTiles();
        if (placedTiles.length === 0) return false;

        for (const placement of placedTiles) {

        }

        // Check consecutive (there can be other tiles in between)
        // Check adjacent
        // Check start
        // Check same row / column
        // Check score
        // Highlight tiles
        // Validate words locally?
        return true
    }
}

