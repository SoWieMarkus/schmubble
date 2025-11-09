import { Coordinate } from "./coordinate";
import { Board } from "./board";



describe("Board", () => {
    it("should initialize with the correct number of rows and columns", () => {
        const board = new Board(5, 6, () => null);
        expect(board.amountRows).toBe(5);
        expect(board.amountColumns).toBe(6);
        expect(board.cells.length).toBe(5);
        expect(board.cells[0].length).toBe(6);
        expect(board.cells[1].length).toBe(6);
        expect(board.cells[2].length).toBe(6);
    });

    it("should correctly identify if a coordinate is inside the board", () => {
        const board = new Board(5, 5, () => null);
        expect(board.inside(0, 0)).toBe(true);
        expect(board.inside(2, 3)).toBe(true);
        expect(board.inside(0, -1)).toBe(false);
        expect(board.inside(-1, 0)).toBe(false);
        expect(board.inside(5, 0)).toBe(false);
        expect(board.inside(0, 5)).toBe(false);
    });

    it("should throw an error if rows or columns are less than or equal to 0", () => {
        expect(() => new Board(0, 5, () => null)).toThrowError("The amount of rows and columns must be greater than or equal to 5");
        expect(() => new Board(5, 0, () => null)).toThrowError("The amount of rows and columns must be greater than or equal to 5");
    });

    it("should throw an error if rows or columns are not integers", () => {
        expect(() => new Board(5.5, 5, () => null)).toThrowError("The amount of rows and columns must be an integer");
        expect(() => new Board(5, 5.5, () => null)).toThrowError("The amount of rows and columns must be an integer");
    });

    it("should throw an error if rows or columns exceed SCRABBLE_BOARD_MAX_SIZE", () => {
        expect(() => new Board(31, 5, () => null)).toThrowError(
            "The amount of rows and columns must be less than or equal to 30",
        );
        expect(() => new Board(5, 31, () => null)).toThrowError(
            "The amount of rows and columns must be less than or equal to 30",
        );
    });

    it("should get values correctly", () => {
        /*
            #####
            .....
            #####
            .....
            #####
         */
        const board = new Board(5, 5, (row, column) => {
            if (row % 2 === 1) {
                return { coordinate: { row, column }, effect: null, tile: null };
            }
            return null;
        });
        expect(board.get(1, 2)).toEqual({ coordinate: { row: 1, column: 2 }, effect: null, tile: null });
        expect(board.get(2, 2)).toEqual(null);
    });

    it("should iterate over all cells", () => {
        /*
            #####
            .....
            #####
            .....
            #####
        */
        const board = new Board(5, 5, (row, column) => {
            if (row % 2 === 1) {
                return { coordinate: { row, column }, effect: null, tile: null };
            }
            return null;
        });

        const values = [];
        for (const value of board) {
            values.push(value);
        }

        expect(values).toEqual([
            null, null, null, null, null,
            { coordinate: { row: 1, column: 0 }, effect: null, tile: null },
            { coordinate: { row: 1, column: 1 }, effect: null, tile: null },
            { coordinate: { row: 1, column: 2 }, effect: null, tile: null },
            { coordinate: { row: 1, column: 3 }, effect: null, tile: null },
            { coordinate: { row: 1, column: 4 }, effect: null, tile: null },
            null, null, null, null, null,
            { coordinate: { row: 3, column: 0 }, effect: null, tile: null },
            { coordinate: { row: 3, column: 1 }, effect: null, tile: null },
            { coordinate: { row: 3, column: 2 }, effect: null, tile: null },
            { coordinate: { row: 3, column: 3 }, effect: null, tile: null },
            { coordinate: { row: 3, column: 4 }, effect: null, tile: null },
            null, null, null, null, null,
        ]);
    });

    it("should throw an error if trying to get a cell that does not exist", () => {
        const board = new Board(5, 5, () => null);
        expect(() => board.get(5, 5)).toThrowError("The cell at row 5 and column 5 does not exist");
    });

    it("should get the correct row", () => {
        /*
            .....
            #####
            .....
            #####
            .....
        */
        const board = new Board(5, 5, (row, column) => {
            if (row === 2) {
                return { coordinate: { row, column }, effect: null, tile: null };
            }
            return null
        });
        expect(board.getRow(2)).toEqual([
            { coordinate: { row: 2, column: 0 }, effect: null, tile: null },
            { coordinate: { row: 2, column: 1 }, effect: null, tile: null },
            { coordinate: { row: 2, column: 2 }, effect: null, tile: null },
            { coordinate: { row: 2, column: 3 }, effect: null, tile: null },
            { coordinate: { row: 2, column: 4 }, effect: null, tile: null },
        ]);
    });

    it("should throw an error if trying to get a row that does not exist", () => {
        const board = new Board(5, 5, () => null);
        expect(() => board.getRow(6)).toThrowError("There is no row with index 6");
    });

    it("should get the correct column", () => {
        /*
            #.#.#
            #.#.#
            #.#.#
            #.#.#
            #.#.#
        */
        const board = new Board(5, 5, (row, column) => {
            if (column === 2) {
                return { coordinate: { row, column }, effect: null, tile: null };;
            }
            return null
        });
        expect(board.getColumn(2)).toEqual([
            { coordinate: { row: 0, column: 2 }, effect: null, tile: null },
            { coordinate: { row: 1, column: 2 }, effect: null, tile: null },
            { coordinate: { row: 2, column: 2 }, effect: null, tile: null },
            { coordinate: { row: 3, column: 2 }, effect: null, tile: null },
            { coordinate: { row: 4, column: 2 }, effect: null, tile: null },
        ]);
    });

    it("should throw an error if trying to get a column that does not exist", () => {
        const board = new Board(5, 5, () => null);
        expect(() => board.getColumn(6)).toThrowError("There is no column with index 6");
    });
});