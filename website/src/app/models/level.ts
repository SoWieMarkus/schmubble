import z from "zod";
import { PlacementSchema } from "../../board/placement";
import { TileSchema } from "../../board/tile";

export const LevelOverviewSchema = z.object({
    number: z.number().int().nonnegative(),
    language: z.string(),
    bronzeScore: z.number().int().nonnegative(),
    silverScore: z.number().int().nonnegative(),
    goldScore: z.number().int().nonnegative(),
    championScore: z.number().int().nonnegative(),
    bestScore: z.number().int().nonnegative().nullable(),
});

export type LevelOverview = z.infer<typeof LevelOverviewSchema>;

export const LevelSchema = z.object({
    number: z.number().int().nonnegative(),
    language: z.string(),
    board: z.string(),
    state: PlacementSchema.array(),
    rack: TileSchema.array(),
    bronzeScore: z.number().int().nonnegative(),
    silverScore: z.number().int().nonnegative(),
    goldScore: z.number().int().nonnegative(),
    championScore: z.number().int().nonnegative(),
    bestScore: z.number().int().nonnegative().nullable(),
    bestSolution: PlacementSchema.array().nullable(),
});

export type Level = z.infer<typeof LevelSchema>;