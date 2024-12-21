const Trie = require("@sowiemarkus/scrabble-solver").Trie
const fs = require("fs");

const words = fs.readFileSync("./words/de.txt", "utf-8").split("\n").map(word => word.toLowerCase());
const trie = Trie.fromWords(words);
const exported = trie.export()
fs.writeFileSync("./words/test.dict", exported);
