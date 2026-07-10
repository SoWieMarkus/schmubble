import { Effect } from "./effects";
import { Tile } from "./tile";

export interface WordCell {
    effect: Effect | null;
    tile: Tile;
    locked: boolean;
}