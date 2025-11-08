import z from "zod";
import { CoordinateSchema } from "./coordinate";
import { TileSchema } from "./tile";

export const PlacementSchema = z.object({
    coordinate: CoordinateSchema,
    tile: TileSchema,
});

export type Placement = z.infer<typeof PlacementSchema>;
