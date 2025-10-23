import z from "zod";

export const GameSchema = z.object({
    id: z.number(),
    language: z.string(),
    createdAt: z.coerce.date(),
    creatorID: z.number(),
})

export const GameWithCreatorSchema = GameSchema.extend({
    creatorID: z.number(),
    creatorDisplayName: z.string(),
    creatorAvatar: z.string(),
    creatorElo: z.number(),
    creatorOnline: z.boolean(),
})

export type Game = z.infer<typeof GameSchema>;
export type GameWithCreator = z.infer<typeof GameWithCreatorSchema>;