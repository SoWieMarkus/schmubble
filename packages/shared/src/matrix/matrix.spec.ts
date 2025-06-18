import { Coordinates } from "./coordinates";
import { Matrix } from "./matrix";

describe("Matrix", () => {
	it("should initialize with the correct number of rows and columns", () => {
		const matrix = new Matrix<number>(3, 4, () => 0);
		expect(matrix.amountRows).toBe(3);
		expect(matrix.amountColumns).toBe(4);
		expect(matrix.cells.length).toBe(3);
		expect(matrix.cells[0].length).toBe(4);
		expect(matrix.cells[1].length).toBe(4);
		expect(matrix.cells[2].length).toBe(4);
	});

	it("should correctly identify if a coordinate is inside the matrix", () => {
		const matrix = new Matrix<number>(3, 4, () => 0);
		expect(matrix.inside(0, 0)).toBe(true);
		expect(matrix.inside(2, 3)).toBe(true);
		expect(matrix.inside(0, -1)).toBe(false);
		expect(matrix.inside(-1, 0)).toBe(false);
		expect(matrix.inside(3, 0)).toBe(false);
		expect(matrix.inside(0, 4)).toBe(false);
	});

	it("should throw an error if rows or columns are less than or equal to 0", () => {
		expect(() => new Matrix<number>(0, 4, () => 0)).toThrow("The amount of rows and columns must be greater than 0");
		expect(() => new Matrix<number>(3, 0, () => 0)).toThrow("The amount of rows and columns must be greater than 0");
	});

	it("should throw an error if rows or columns are not integers", () => {
		expect(() => new Matrix<number>(3.5, 4, () => 0)).toThrow("The amount of rows and columns must be an integer");
		expect(() => new Matrix<number>(3, 4.5, () => 0)).toThrow("The amount of rows and columns must be an integer");
	});

	it("should throw an error if rows or columns exceed Number.MAX_SAFE_INTEGER", () => {
		expect(() => new Matrix<number>(Number.MAX_SAFE_INTEGER + 1, 4, () => 0)).toThrow(
			"The amount of rows and columns must be less than Number.MAX_SAFE_INTEGER",
		);
		expect(() => new Matrix<number>(3, Number.MAX_SAFE_INTEGER + 1, () => 0)).toThrow(
			"The amount of rows and columns must be less than Number.MAX_SAFE_INTEGER",
		);
	});

	it("should get and set values correctly", () => {
		const matrix = new Matrix<number | null>(3, 4, () => 0);
		matrix.set(1, 2, 5);
		expect(matrix.get(1, 2)).toBe(5);
		matrix.set(1, 2, null);
		expect(matrix.get(1, 2)).toBeNull();
	});

	it("should iterate over all cells", () => {
		const matrix = new Matrix<number>(2, 2, () => 0);
		matrix.set(0, 0, 1);
		matrix.set(0, 1, 2);
		matrix.set(1, 0, 3);
		matrix.set(1, 1, 4);

		const values = [];
		for (const value of matrix) {
			values.push(value);
		}

		expect(values).toEqual([1, 2, 3, 4]);
	});

	it("should throw an error if trying to get or set a cell that does not exist", () => {
		const matrix = new Matrix<number>(2, 2, () => 0);
		expect(() => matrix.get(2, 2)).toThrow("The cell at row 2 and column 2 does not exist");
		expect(() => matrix.set(2, 2, 5)).toThrow("The cell at row 2 and column 2 does not exist");
	});

	it("should get and set values by coordinates correctly", () => {
		const matrix = new Matrix<number | null>(3, 4, () => 0);
		const coordinates = new Coordinates(1, 2);
		matrix.setByCoordinates(coordinates, 5);
		expect(matrix.getByCoordinates(coordinates)).toBe(5);
		matrix.setByCoordinates(coordinates, null);
		expect(matrix.getByCoordinates(coordinates)).toBeNull();
	});

	it("should get the correct row", () => {
		const matrix = new Matrix<number>(3, 4, () => 0);
		matrix.set(1, 0, 1);
		matrix.set(1, 1, 2);
		matrix.set(1, 2, 3);
		matrix.set(1, 3, 4);
		expect(matrix.getRow(1)).toEqual([1, 2, 3, 4]);
	});

	it("should throw an error if trying to get a row that does not exist", () => {
		const matrix = new Matrix<number>(3, 4, () => 0);
		expect(() => matrix.getRow(3)).toThrow("There is no row with index 3");
	});

	it("should get the correct column", () => {
		const matrix = new Matrix<number>(3, 4, () => 0);
		matrix.set(0, 2, 1);
		matrix.set(1, 2, 2);
		matrix.set(2, 2, 3);
		expect(matrix.getColumn(2)).toEqual([1, 2, 3]);
	});

	it("should throw an error if trying to get a column that does not exist", () => {
		const matrix = new Matrix<number>(3, 4, () => 0);
		expect(() => matrix.getColumn(4)).toThrow("There is no column with index 4");
	});
});
