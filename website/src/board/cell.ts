import { Coordinate } from "./coordinate";
import { Effect } from "./effects";
import { Tile } from "./tile";

interface Cell {
    coordinate: Coordinate;
    effect: Effect | null;
    tile: Tile | null;
    locked: boolean;
}

export type { Cell };
