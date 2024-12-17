import { env, Log } from "./utils";
import app from "./app";
import fs from "node:fs";
import { Trie } from "./engine/trie/trie";

Log.info("Booting...");

const words = fs.readFileSync("./words/de.txt", "utf-8").split("\n").map(word => word.toLowerCase());
Log.info("Read words.");
const trie = Trie.fromWords(words);
Log.info("Init trie");
const exported = trie.export()
Log.complete("Done.");
fs.writeFileSync("./words/test.dict", exported);
Log.complete("Done export.");




//app.listen(env.PORT, () => Log.complete(`Running on port "${env.PORT}"`));
