import { Board, Bot, Game, GamePlayer, User } from "@prisma/client";
import { ScrabbleBoard, Tile, Trie } from "@sowiemarkus/scrabble-solver";
import { TilesConfig } from "./config";
import { Dictionaries } from "./trie";

type Player = GamePlayer & { bot: Bot | null, user: User | null };
type GameState = Game & { board: Board, players: Player[] };

type ScrabbleCreateConfig = {
    board: ScrabbleBoard;
    tiles: Tile[];
    trie: Trie;
    players: Player[];
}


export const checkIfAllPlayersAccepted = (players: Player[]): boolean => {
    return players.every(player => player.accepted);
}




export class Scrabble {

    public static load(game: GameState): Scrabble {
        const board = new ScrabbleBoard(game.board.board);
        const players = game.players;
        const tiles: Tile[] = [];
        const trie = Dictionaries[game.locale];
        return new Scrabble({ board, tiles, trie, players });
    }

    public static calculateInitialState(config: TilesConfig): Uint8Array {
        const tiles: Tile[] = [];
        return new Uint8Array();
    }

    private readonly board: ScrabbleBoard;
    private readonly tiles: Tile[];
    private readonly trie: Trie;
    private readonly players: Player[];
    private currentPlayerIndex = 0;

    private constructor(config: ScrabbleCreateConfig) {
        this.board = config.board;
        this.tiles = config.tiles;
        this.trie = config.trie;
        this.players = config.players;
    }

    public allPlayersAnsweredRequest(): boolean {
        for (const player of this.players) {
            if (player.accepted === null) {
                return false;
            }
        }
        return true;
    }

    public amountOfActivePlayers() {
        return this.players.filter(player => player.accepted === true && !player.forfeit).length;
    }

    public move() {

    }

    public pass() {

    }

    public exchange() {
    }

    public save(): { currentPlayerIndex: number, round: number, tiles: Uint8Array } {
        return {
            currentPlayerIndex: this.currentPlayerIndex,
            round: 0,
            tiles: new Uint8Array()
        };
    }


}