import type { Request } from "express";
import createHttpError from "http-errors";
import { z } from "zod";

export const validateUserId = (request: Request) => {
    const UserIdSchema = z.object({ userId: z.string() });
    const { userId } = UserIdSchema.parse(request.params);
    return userId;
};

export const validateRequiresAuthentication = (request: Request) => {
    const { userId } = request;
    if (userId === undefined) {
        throw createHttpError(403, "Please provide a valid token.");
    }
    return userId;
};

