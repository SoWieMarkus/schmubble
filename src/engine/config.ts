import { Locale } from "./locale";

export type TileConfig = {
    character: string;
    score: number;
    amount: number;
}

export type TilesConfig = {
    tiles: TileConfig[];
    joker: number;
}


export const Config: { [key in Locale]: TilesConfig } = {
    [Locale.DE]: {
        joker: 2,
        tiles: [
            {
                character: "A",
                score: 1,
                amount: 5
            },
            {
                character: "Ä",
                score: 6,
                amount: 1
            },
            {
                character: "B",
                score: 3,
                amount: 2
            },
            {
                character: "C",
                score: 4,
                amount: 2
            },
            {
                character: "D",
                score: 1,
                amount: 4
            },
            {
                character: "E",
                score: 1,
                amount: 15
            },
            {
                character: "F",
                score: 4,
                amount: 2
            },
            {
                character: "G",
                score: 2,
                amount: 3
            },
            {
                character: "H",
                score: 2,
                amount: 4
            },
            {
                character: "I",
                score: 1,
                amount: 6
            },
            {
                character: "J",
                score: 6,
                amount: 1
            },
            {
                character: "K",
                score: 4,
                amount: 2
            },
            {
                character: "L",
                score: 2,
                amount: 3
            },
            {
                character: "M",
                score: 3,
                amount: 4
            },
            {
                character: "N",
                score: 1,
                amount: 9
            },
            {
                character: "O",
                score: 2,
                amount: 3
            },
            {
                character: "Ö",
                score: 8,
                amount: 1
            },
            {
                character: "P",
                score: 4,
                amount: 1
            },
            {
                character: "Q",
                score: 10,
                amount: 1
            },
            {
                character: "R",
                score: 1,
                amount: 6
            },
            {
                character: "S",
                score: 1,
                amount: 7
            },
            {
                character: "T",
                score: 1,
                amount: 6
            },
            {
                character: "U",
                score: 1,
                amount: 6
            },
            {
                character: "Ü",
                score: 6,
                amount: 1
            },
            {
                character: "V",
                score: 6,
                amount: 1
            },
            {
                character: "W",
                score: 3,
                amount: 1
            },
            {
                character: "X",
                score: 8,
                amount: 1
            },
            {
                character: "Y",
                score: 10,
                amount: 1
            },
            {
                character: "Z",
                score: 3,
                amount: 1
            },
        ]
    },
    [Locale.EN]: {
        joker: 2,
        tiles: [
            {
                character: "A",
                score: 1,
                amount: 9
            },
            {
                character: "B",
                score: 3,
                amount: 2
            },
            {
                character: "C",
                score: 3,
                amount: 2
            },
            {
                character: "D",
                score: 2,
                amount: 4
            },
            {
                character: "E",
                score: 1,
                amount: 12
            },
            {
                character: "F",
                score: 4,
                amount: 2
            },
            {
                character: "G",
                score: 2,
                amount: 3
            },
            {
                character: "H",
                score: 4,
                amount: 2
            },
            {
                character: "I",
                score: 1,
                amount: 9
            },
            {
                character: "J",
                score: 8,
                amount: 1
            },
            {
                character: "K",
                score: 5,
                amount: 1
            },
            {
                character: "L",
                score: 1,
                amount: 4
            },
            {
                character: "M",
                score: 3,
                amount: 2
            },
            {
                character: "N",
                score: 1,
                amount: 6
            },
            {
                character: "O",
                score: 1,
                amount: 8
            },
            {
                character: "P",
                score: 3,
                amount: 2
            },
            {
                character: "Q",
                score: 10,
                amount: 1
            },
            {
                character: "R",
                score: 1,
                amount: 6
            },
            {
                character: "S",
                score: 1,
                amount: 4
            },
            {
                character: "T",
                score: 1,
                amount: 6
            },
            {
                character: "U",
                score: 1,
                amount: 4
            },
            {
                character: "V",
                score: 4,
                amount: 2
            },
            {
                character: "W",
                score: 4,
                amount: 2
            },
            {
                character: "X",
                score: 8,
                amount: 1
            },
            {
                character: "Y",
                score: 4,
                amount: 2
            },
            {
                character: "Z",
                score: 10,
                amount: 1
            },
        ]
    }
}