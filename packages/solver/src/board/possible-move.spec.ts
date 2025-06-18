import { Axes } from "@schmubble/shared";
import { ScrabbleBoard, Tile } from "../board";
import { Trie } from "../solver/trie";
import { PossibleMove } from "./possible-move";
import { Template } from "./template";

describe("PossibleMove", () => {
	const tileT = Tile.character(1, "t", 1);
	const tileD = Tile.character(2, "d", 1);
	const tileJokerO = new Tile(3, {
		character: "o",
		isJoker: true,
		score: 0,
	});
	const tileO = new Tile(3, {
		character: "o",
		score: 2,
	});

	it("hash possible move", () => {
		const board = new ScrabbleBoard("...\n...\n...");
		board.setTile(0, 1, tileT, false);
		board.setTile(1, 0, tileD, true);
		board.setTile(1, 1, tileJokerO, false);

		const cell1 = board.getExistingCell(0, 1);
		const cell2 = board.getExistingCell(1, 1);

		const template = new Template(board, [cell1, cell2], Axes.VERTICAL);
		const possibleMove = new PossibleMove(template, "to");
		expect(possibleMove.getHash()).toBe("0,1,t-1,1,o!");
	});

	it("has correct score", () => {
		const board = new ScrabbleBoard("...\n...\n...");
		board.setTile(0, 1, tileT, false);
		board.setTile(1, 0, tileD, true);
		board.setTile(1, 1, tileJokerO, false);

		const cell1 = board.getExistingCell(0, 1);
		const cell2 = board.getExistingCell(1, 1);

		const template = new Template(board, [cell1, cell2], Axes.VERTICAL);
		const possibleMove = new PossibleMove(template, "to");
		expect(possibleMove.score).toBe(2);
	});

	it("test from board with single non locked tile", () => {
		const board = new ScrabbleBoard("...\n.S.\n...");
		board.setTile(0, 1, tileT, false);
		board.setTile(1, 0, tileD, true);
		board.setTile(1, 1, tileJokerO, true);

		const trie = Trie.fromWords(["to", "do"]);

		const possibleMove = PossibleMove.from(board, trie);
		expect(possibleMove).not.toBeNull();
		expect(possibleMove?.score).toBe(1);
		expect(possibleMove?.word).toBe("to");
		expect(possibleMove?.template.getAdjacentWords().length).toBe(0);
	});

	it("test from board with no non locked tile", () => {
		const board = new ScrabbleBoard("...\n.S.\n...");
		board.setTile(0, 1, tileT, true);
		board.setTile(1, 0, tileD, true);
		board.setTile(1, 1, tileJokerO, true);

		const trie = Trie.fromWords(["to", "do"]);

		const possibleMove = PossibleMove.from(board, trie);
		expect(possibleMove).toBeNull();
	});

	it("test from board with non locked tile no row / column", () => {
		const board = new ScrabbleBoard("...\n.S.\n...");
		board.setTile(0, 1, tileT, false);
		board.setTile(1, 0, tileD, false);
		board.setTile(1, 1, tileJokerO, true);

		const trie = Trie.fromWords(["to", "do"]);

		const possibleMove = PossibleMove.from(board, trie);
		expect(possibleMove).toBeNull();
	});

	it("test from board with gap", () => {
		const board = new ScrabbleBoard("...\n.S.\n...\n...");
		board.setTile(0, 1, tileT, false);
		board.setTile(1, 1, tileJokerO, false);
		board.setTile(2, 1, tileD, false);

		const trie = Trie.fromWords(["to", "do"]);

		const possibleMove = PossibleMove.from(board, trie);
		expect(possibleMove).toBeNull();
	});

	it("test from board with gap of null cell", () => {
		const board = new ScrabbleBoard("...\n.S.\n...\n. .");
		board.setTile(0, 1, tileT, false);
		board.setTile(1, 1, tileJokerO, false);
		board.setTile(2, 1, tileD, false);

		const trie = Trie.fromWords(["to", "do"]);

		const possibleMove = PossibleMove.from(board, trie);
		expect(possibleMove).toBeNull();
	});

	it("test from board with invalid word", () => {
		const board = new ScrabbleBoard("...\n.S.\n...");
		board.setTile(0, 1, tileT, false);
		board.setTile(1, 1, tileJokerO, false);
		board.setTile(1, 0, tileD, true);

		const trie = Trie.fromWords(["to"]);

		const possibleMove = PossibleMove.from(board, trie);
		expect(possibleMove).toBeNull();
	});

	it("test from board with tile in between", () => {
		const board = new ScrabbleBoard("...\n.S.\n...");
		board.setTile(0, 1, tileT, false);
		board.setTile(1, 1, tileJokerO, true);
		board.setTile(2, 1, tileD, false);

		const trie = Trie.fromWords(["tod"]);

		const possibleMove = PossibleMove.from(board, trie);
		expect(possibleMove).not.toBeNull();
		expect(possibleMove?.score).toBe(2);
		expect(possibleMove?.word).toBe("tod");
		expect(possibleMove?.template.getAdjacentWords().length).toBe(0);
	});

	it("test from board with tile in between", () => {
		const board = new ScrabbleBoard("...\n.S.\n...");
		board.setTile(0, 1, tileT, true);
		board.setTile(1, 1, tileJokerO, true);
		board.setTile(1, 0, tileD, false);
		board.setTile(2, 0, tileO, false);

		const trie = Trie.fromWords(["to", "do"]);

		const possibleMove = PossibleMove.from(board, trie);
		expect(possibleMove).not.toBeNull();
		expect(possibleMove?.score).toBe(4);
		expect(possibleMove?.word).toBe("do");
		expect(possibleMove?.template.getAdjacentWords().length).toBe(1);
	});
});
