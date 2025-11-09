import { z } from "zod";
import { SchmubbleUserStatisticsSchema } from "./schmubble";

export const ProfileSchema = z.object({
    userID: z.number(),
    displayName: z.string(),
    avatar: z.string(),
    elo: z.number(),
    online: z.boolean(),
    createdAt: z.coerce.date()
});

export type Profile = z.infer<typeof ProfileSchema>;

export const ProfileWithStatisticsSchema = ProfileSchema.extend({
    statistics: SchmubbleUserStatisticsSchema.nullable(),
});

export type ProfileWithStatistics = z.infer<typeof ProfileWithStatisticsSchema>;