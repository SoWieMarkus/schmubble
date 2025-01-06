import { Trie } from "@sowiemarkus/scrabble-solver";
import fs from "node:fs";
import { Locale } from "./locale";

const loadDictionary = (locale: Locale) => {
    if (locale === Locale.DE) {
        const dictionary = fs.readFileSync("./dictionaries/de.dict", "utf-8");
        return Trie.import(dictionary);
    }
    return null;
}

export const Dictionaries = {
    [Locale.DE]: loadDictionary(Locale.DE)
}