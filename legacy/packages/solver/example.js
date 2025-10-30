const fs = require("fs");
const { Trie, solve } = require("./dist/index");
const { SchmubbleBoard, Tile } = require("@schmubble/game");

const board = SchmubbleBoard.getDefault();
board.setTile(7, 7, Tile.character(1, "a", 1), true);
board.setTile(7, 8, Tile.character(2, "b", 3), true);
board.setTile(7, 9, Tile.character(3, "e", 1), true);
board.setTile(7, 10, Tile.character(3, "r", 1), true);

const rack = [
    Tile.character(4, "t", 1),
    Tile.character(5, "o", 1),
    Tile.character(6, "o", 1),
    Tile.character(7, "l", 1),
    Tile.character(9, "n", 1),
    Tile.joker(8),
    Tile.joker(10)
];

// Load the dictionary and create a trie
// you can also read a list of words from a file and add them to the trie with Trie.fromWords(words)

const dictionaryPath = "../../assets/dictionaries/de.dict";
if (!fs.existsSync(dictionaryPath)) {
    console.error(`❌ Dictionary file not found: ${dictionaryPath}. Run the convert-word-lists script to generate it.`);
    process.exit(1);
}

console.log(`📖 Loading dictionary from: ${dictionaryPath}`);
const dictionary = fs.readFileSync(dictionaryPath, "utf-8");

console.log(`🔗 Importing dictionary into Trie...`);
const trie = Trie.import(dictionary)

console.log(`🧩 Solving board...`);
const result = solve({ board, strategy: { type: "best" }, trie, rack });
if (result !== null) {
    for (const r of result.others) {
        r.print();
    }
    result.move.print();
}