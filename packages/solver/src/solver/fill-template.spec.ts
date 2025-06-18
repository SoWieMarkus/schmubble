import { Axes } from "@schmubble/shared";
import { ScrabbleBoard } from "../board";
import { Template } from "../board/template";
import { Trie } from "./trie";

describe("fillTemplate", () => {
	const words = ["ab", "bc", "abc", "ad", "ac"];
	const trie = Trie.fromWords(words);
	const emptyBoard = new ScrabbleBoard("...\n.S.\n...");

	const cell00 = emptyBoard.get(0, 0);
	const cell01 = emptyBoard.get(0, 1);
	const cell02 = emptyBoard.get(0, 2);
	const cell10 = emptyBoard.get(1, 0);
	const cell11 = emptyBoard.get(1, 1);
	const cell12 = emptyBoard.get(1, 2);
	const cell20 = emptyBoard.get(2, 0);
	const cell21 = emptyBoard.get(2, 1);
	const cell22 = emptyBoard.get(2, 2);

	if (cell00 === null) throw new Error("Illegal State: Cell can't be null.");
	if (cell01 === null) throw new Error("Illegal State: Cell can't be null.");
	if (cell02 === null) throw new Error("Illegal State: Cell can't be null.");
	if (cell10 === null) throw new Error("Illegal State: Cell can't be null.");
	if (cell11 === null) throw new Error("Illegal State: Cell can't be null.");
	if (cell12 === null) throw new Error("Illegal State: Cell can't be null.");
	if (cell20 === null) throw new Error("Illegal State: Cell can't be null.");
	if (cell21 === null) throw new Error("Illegal State: Cell can't be null.");
	if (cell22 === null) throw new Error("Illegal State: Cell can't be null.");

	const templates = [
		new Template(emptyBoard, [cell01, cell11], Axes.VERTICAL),
		new Template(emptyBoard, [cell11, cell21], Axes.VERTICAL),
		new Template(emptyBoard, [cell01, cell11, cell21], Axes.VERTICAL),
		new Template(emptyBoard, [cell10, cell11], Axes.HORIZONTAL),
		new Template(emptyBoard, [cell11, cell12], Axes.HORIZONTAL),
		new Template(emptyBoard, [cell10, cell11, cell12], Axes.HORIZONTAL),
	];

	it("finds all possible moves on empty board", () => {
		// TODO
	});
});
