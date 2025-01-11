const Trie = require("@sowiemarkus/scrabble-solver").Trie
const fs = require("node:fs");
const path = require("node:path");

const wordFiles = fs.readdirSync("./assets/words").filter(file => path.extname(file) === ".txt");

for (const file of wordFiles) {
    const words = fs.readFileSync(path.join("./assets/words", file), "utf-8").split("\r\n").map(word => word.toLowerCase());
    const trie = Trie.fromWords(words);
    const exported = trie.export();
    const outputFileName = path.join("./assets/dictionaries", `${path.basename(file, ".txt")}.dict`);
    fs.writeFileSync(outputFileName, exported);
}
