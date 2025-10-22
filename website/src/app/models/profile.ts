import { z } from "zod";

export const ProfileSchema = z.object({
    userID: z.number(),
    displayName: z.string(),
    avatar: z.string(),
    elo: z.number(),
    online: z.boolean(),
    createdAt: z.coerce.date(),
    statistics: z.object({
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
    }),
});

export type Profile = z.infer<typeof ProfileSchema>;