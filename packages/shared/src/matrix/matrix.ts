import type { Coordinates } from "./coordinates";

export class Matrix<T> {
	public readonly cells: T[][];

	constructor(
		public readonly amountRows: number,
		public readonly amountColumns: number,
		initialize: (row: number, column: number) => T,
	) {
		if (amountRows <= 0 || amountColumns <= 0) {
			throw new Error("The amount of rows and columns must be greater than 0");
		}

		if (amountRows % 1 !== 0 || amountColumns % 1 !== 0) {
			throw new Error("The amount of rows and columns must be an integer");
		}

		if (amountColumns > Number.MAX_SAFE_INTEGER || amountRows > Number.MAX_SAFE_INTEGER) {
			throw new Error("The amount of rows and columns must be less than Number.MAX_SAFE_INTEGER");
		}

		this.cells = [];
		for (let row = 0; row < amountRows; row++) {
			const rowArray: T[] = [];
			for (let column = 0; column < amountColumns; column++) {
				rowArray.push(initialize(row, column));
			}
			this.cells.push(rowArray);
		}
	}

	public inside(row: number, column: number): boolean {
		return row >= 0 && row < this.amountRows && column >= 0 && column < this.amountColumns;
	}

	public get(row: number, column: number): T {
		if (!this.inside(row, column)) {
			throw new Error(`The cell at row ${row} and column ${column} does not exist`);
		}
		return this.cells[row][column];
	}

	public set(row: number, column: number, value: T): void {
		if (!this.inside(row, column)) {
			throw new Error(`The cell at row ${row} and column ${column} does not exist`);
		}
		this.cells[row][column] = value;
	}

	public getByCoordinates({ row, column }: Coordinates) {
		return this.get(row, column);
	}

	public setByCoordinates({ row, column }: Coordinates, value: T) {
		this.set(row, column, value);
	}

	public foreach(callback: (row: number, column: number, value: T) => void) {
		for (let row = 0; row < this.amountRows; row++) {
			for (let column = 0; column < this.amountColumns; column++) {
				callback(row, column, this.get(row, column));
			}
		}
	}

	*[Symbol.iterator](): IterableIterator<T> {
		for (let row = 0; row < this.amountRows; row++) {
			for (let column = 0; column < this.amountColumns; column++) {
				yield this.get(row, column);
			}
		}
	}

	public getRow(index: number) {
		if (index < 0 || index >= this.amountRows) {
			throw new Error(`There is no row with index ${index}`);
		}
		return this.cells[index];
	}

	public getColumn(index: number) {
		if (index < 0 || index >= this.amountColumns) {
			throw new Error(`There is no column with index ${index}`);
		}
		return this.cells.map((row) => row[index]);
	}
}
