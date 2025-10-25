import z from "zod";

export const UserProfileSchema = z.object({
    userID: z.number(),
    displayName: z.string(),
    avatar: z.string(),
    elo: z.number(),
    online: z.boolean(),
    createdAt: z.coerce.date()
});

export type UserProfile = z.infer<typeof UserProfileSchema>;