import z from "zod";

export const BotSchema = z.object({
    id: z.number().int().min(1),
    name: z.string().min(1),
    targetScore: z.number().int().min(0),
    avatar: z.string()
});

export type Bot = z.infer<typeof BotSchema>;