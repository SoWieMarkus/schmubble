const { Trie } = require("@schmubble/solver");
const fs = require("node:fs");
const path = require("node:path");

const INPUT_PATH = "./assets/words";
const OUTPUT_PATH = "./assets/dictionaries";

const wordFiles = fs.readdirSync("./assets/words").filter(file => path.extname(file) === ".txt");


// Create dictionary directory
console.log(`🔄 Converting word lists from ${INPUT_PATH} to dictionaries in ${OUTPUT_PATH}`);
if (!fs.existsSync(OUTPUT_PATH)) {
    console.log(`📁 Creating directory: ${OUTPUT_PATH}`);
    fs.mkdirSync(OUTPUT_PATH);
}

for (const file of wordFiles) {
    console.log(`📄 Processing file: ${file}`);
    const words = fs.readFileSync(path.join(INPUT_PATH, file), "utf-8").split(/\r?\n/).map(word => word.toLowerCase());
    const trie = Trie.fromWords(words);
    const exported = trie.export();
    const outputFileName = path.join(OUTPUT_PATH, `${path.basename(file, ".txt")}.dict`);
    fs.writeFileSync(outputFileName, exported);
    console.log(`✅ Saved dictionary: ${outputFileName}`);
}
