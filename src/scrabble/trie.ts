import { Trie } from "@sowiemarkus/scrabble-solver";
import fs from "node:fs";

const dictionary = fs.readFileSync("./dictionaries/de.dict", "utf-8");
export const deTrie = Trie.import(dictionary);