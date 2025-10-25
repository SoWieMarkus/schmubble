import z from "zod";
import { UserProfileSchema } from "./user";


export const SchmubbleGameSchema = z.object({
    id: z.number(),
    started: z.boolean(),
    active: z.boolean(),
    currentTurnIndex: z.number(),
    language: z.string(),
    createdAt: z.coerce.date(),
    creatorID: z.number(),
})

export const GameWithCreatorSchema = SchmubbleGameSchema.extend({
    creator: UserProfileSchema
})

export type Game = z.infer<typeof SchmubbleGameSchema>;
export type GameWithCreator = z.infer<typeof GameWithCreatorSchema>;

export const SchmubbleUserStatisticsSchema = z.object({
    userID: z.number(),
    gamesPlayed: z.number(),
    gamesWon: z.number(),
    gamesLost: z.number(),
    gamesDrawn: z.number(),
    gamesForfeited: z.number(),
    bestWord: z.string().nullable(),
    bestWordScore: z.number().nullable(),
    bestWordDate: z.coerce.date().nullable(),
    bestGameScore: z.number().nullable(),
    bestGameDate: z.coerce.date().nullable(),
    currentWinStreak: z.number(),
    longestWinStreak: z.number(),
    bingos: z.number(),
    totalPoints: z.number(),
    totalWordsPlayed: z.number(),
});

export type SchmubbleUserStatistics = z.infer<typeof SchmubbleUserStatisticsSchema>;