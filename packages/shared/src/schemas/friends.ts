import z from "zod";

export const answerRequest = z.object({
    friendRequestId: z.string(),
    answer: z.enum(["accept", "reject"]),
});

export const sendRequest = z.object({
    userId: z.string(),
});