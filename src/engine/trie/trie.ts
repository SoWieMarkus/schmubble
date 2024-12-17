export type Node = {
    isWord?: true
    edges: Record<string, Node>;
}

const OPENING_PARANTHESIS = "{";
const CLOSING_PARANTHESIS = "}"

export class Trie {

    public readonly root: Node = { edges: {} };

    public addWord(word: string, node = this.root): Node {
        let currentNode: Node = node;

        for (const character of word) {

            if (currentNode.edges[character] === undefined) {
                currentNode.edges[character] = { edges: {} };
            }
            currentNode = currentNode.edges[character];
        }

        currentNode.isWord = true;
        return currentNode;
    }

    public find(prefix: string, node = this.root): Node | null {
        let currentNode = node;

        for (const character of prefix) {
            if (currentNode.edges[character] === undefined) {
                return null;
            }
            currentNode = currentNode.edges[character];
        }
        return currentNode;
    }

    public hasWord(word: string, currentNode = this.root): boolean {
        const node = this.find(word, currentNode);
        return node?.isWord !== undefined
    }

    public hasPrefix(prefix: string, currentNode = this.root): boolean {
        const node = this.find(prefix, currentNode);
        if (node === null) return false;
        return Object.keys(node.edges).length > 0 || node.isWord === true;
    }


    public export(node = this.root, character = "") {
        const letters = Object.keys(node.edges).filter((key) => key.length === 1);
        let dictionary = '';

        if (node.isWord) {
            dictionary += character;
        }

        if (letters.length > 0) {
            const edges = letters.map((letter) => this.export(node.edges[letter], letter)).join('')
            const addition = `${character}${OPENING_PARANTHESIS}${edges}${CLOSING_PARANTHESIS}`
            dictionary += addition
        }
        return dictionary;
    }

    public static import(dictionary: string) {
        const stack: Node[] = [];
        const trie = new Trie();
        let node: Node = trie.root;
        let i = 1;

        while (i < dictionary.length - 1) {
            const character = dictionary[i];
            const nextCharacter = dictionary[i + 1];

            ++i;

            if (character === CLOSING_PARANTHESIS) {
                const nextNode = stack.pop();

                if (!nextNode) {
                    throw new Error(`Syntax error: misplaced "${CLOSING_PARANTHESIS}"`);
                }
                node = nextNode;
                continue;
            }

            if (nextCharacter === CLOSING_PARANTHESIS) {
                node.edges[character] = { isWord: true, edges: {} };

                const nextNode = stack.pop();

                if (!nextNode) {
                    throw new Error(`Syntax error: misplaced "${CLOSING_PARANTHESIS}"`);
                }

                node = nextNode;
                ++i;
                continue;
            }
            if (nextCharacter === OPENING_PARANTHESIS) {
                stack.push(node);
                const newNode = node.edges[character] || { edges: {} };
                node.edges[character] = newNode;
                node = newNode;
                ++i;
                continue;
            }
            node.edges[character] = { isWord: true, edges: {} };
        }

        return trie;
    }

    public static fromWords(words: string[]) {
        const trie = new Trie();
        for (const word of words) {
            trie.addWord(word);
        }
        return trie;
    }

}