import { z } from "zod";
import { UserProfileSchema } from "./user";
import { SchmubbleUserStatisticsSchema } from "./schmubble";

export const UserProfileWithStatisticsSchema = UserProfileSchema.extend({
    statistics: SchmubbleUserStatisticsSchema.nullable(),
});

export type Profile = z.infer<typeof UserProfileWithStatisticsSchema>;