import { Trie } from "@sowiemarkus/scrabble-solver";
import fs from "node:fs";
import { Locale } from "./locale";

const loadDictionary = (fileName: string) => {
    const dictionary = fs.readFileSync(`./assets/dictionaries/${fileName}`, "utf-8");
    return Trie.import(dictionary);
}

export const Dictionaries: { [key in Locale]: Trie } = {
    [Locale.DE]: loadDictionary("de.dict"),
    [Locale.EN]: loadDictionary("en.dict"),
}
