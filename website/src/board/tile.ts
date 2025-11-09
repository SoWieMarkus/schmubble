import z from "zod";

export const TileSchema = z.object({
    isJoker: z.boolean(),
    score: z.number().int().min(0),
    letter: z.string().min(1).max(1),
});

export type Tile = z.infer<typeof TileSchema>;