import { Trie, Node } from "./trie";

const words = ["ab", "abcd", "abce", "ace"];
const prefixes = ["", "a", "ab", "abc", "ac", ...words];
const otherWords = ["b", "bc", "ce", "bcd", "bce"];
const otherPrefixes = ["b", "bc", "ce", "bcd", "bce"];
const serializedTrie = "{a{bb{c{de}}c{e}}}";
const trieJson: Node = {
    edges: {
        a: {
            edges: {
                b: {
                    edges: {
                        c: {
                            edges: {
                                d: {
                                    isWord: true,
                                    edges: {}
                                },
                                e: {
                                    isWord: true,
                                    edges: {}
                                }
                            }
                        },
                    },
                    isWord: true
                },
                c: {
                    edges: {
                        e: {
                            isWord: true,
                            edges: {}
                        }
                    }
                }
            }
        }
    }
};

describe("Trie", () => {

    test("Has all the words", () => {
        const trie = Trie.fromWords(words);

        words.forEach((word) => {
            expect(trie.hasWord(word)).toBe(true);
        });
    });

    test("Has all the prefixes", () => {
        const trie = Trie.fromWords(words);

        prefixes.forEach((prefix) => {
            expect(trie.hasPrefix(prefix)).toBe(true);
        });
    });

    test("Does not have other words", () => {
        const trie = Trie.fromWords(words);

        otherWords.forEach((word) => {
            expect(trie.hasWord(word)).toBe(false);
        });
    });

    test("Does not have other prefixes", () => {
        const trie = Trie.fromWords(words);

        otherPrefixes.forEach((word) => {
            expect(trie.hasPrefix(word)).toBe(false);
        });
    });

    test("Finds descendant nodes", () => {
        const trie = Trie.fromWords(words);
        expect(trie.find("abce")).toEqual({ isWord: true, edges: {} });
    });

    test("Adds words", () => {
        const trie = Trie.fromWords(words);

        trie.addWord("xyz");

        expect(trie.hasWord("xyz")).toBe(true);
    });

    test("Exports", () => {
        expect(Trie.fromWords(words).export()).toEqual(serializedTrie);
    });

    test('Imports', () => {
        expect(Trie.import(serializedTrie).root).toEqual(trieJson);
    });
});