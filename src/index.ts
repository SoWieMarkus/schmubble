import { Trie } from "@sowiemarkus/scrabble-solver";
import app from "./app";
import { Log, env } from "./utils";

import fs from "node:fs";

const dict = fs.readFileSync("./dictionaries/de.dict", "utf-8");
const trie = Trie.import(dict);
console.log(trie.hasWord("haus"))


Log.info("Booting...");
app.listen(env.PORT, () => Log.complete(`Running on port "${env.PORT}"`));
