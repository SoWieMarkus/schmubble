import { Board } from "./board";
import { Placement } from "./placement";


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
                return { coordinate: { row, column }, effect: null, tile: null, locked: true };
            }
            return null;
        });
        expect(board.get(1, 2)).toEqual({ coordinate: { row: 1, column: 2 }, effect: null, tile: null, locked: true });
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
                return { coordinate: { row, column }, effect: null, tile: null, locked: true };
            }
            return null;
        });

        const values = [];
        for (const value of board) {
            values.push(value);
        }

        expect(values).toEqual([
            null, null, null, null, null,
            { coordinate: { row: 1, column: 0 }, effect: null, tile: null, locked: true },
            { coordinate: { row: 1, column: 1 }, effect: null, tile: null, locked: true },
            { coordinate: { row: 1, column: 2 }, effect: null, tile: null, locked: true },
            { coordinate: { row: 1, column: 3 }, effect: null, tile: null, locked: true },
            { coordinate: { row: 1, column: 4 }, effect: null, tile: null, locked: true },
            null, null, null, null, null,
            { coordinate: { row: 3, column: 0 }, effect: null, tile: null, locked: true },
            { coordinate: { row: 3, column: 1 }, effect: null, tile: null, locked: true },
            { coordinate: { row: 3, column: 2 }, effect: null, tile: null, locked: true },
            { coordinate: { row: 3, column: 3 }, effect: null, tile: null, locked: true },
            { coordinate: { row: 3, column: 4 }, effect: null, tile: null, locked: true },
            null, null, null, null, null,
        ]);
    });

    it("should throw an error if trying to get a cell that does not exist", () => {
        const board = new Board(5, 5, () => null);
        expect(() => board.get(5, 5)).toThrowError("The cell at row 5 and column 5 does not exist");
    });

    it("should set tiles correctly", () => {
        const board = new Board(5, 5, (row, column) => ({ coordinate: { row, column }, effect: null, tile: null, locked: false }));
        const tileA = { isJoker: false, score: 1, letter: "A" };
        const tileB = { isJoker: false, score: 3, letter: "B" };
        const placements: Placement[] = [
            { coordinate: { row: 0, column: 0 }, tile: tileA },
            { coordinate: { row: 1, column: 1 }, tile: tileB }
        ];

        board.setTile(true, ...placements);

        expect(board.get(0, 0)?.tile).toEqual(tileA);
        expect(board.get(1, 1)?.tile).toEqual(tileB);

        expect(() => board.setTile(true, { coordinate: { row: -1, column: -1 }, tile: tileA })).toThrowError("The cell at row -1 and column -1 does not exist");
    });
});