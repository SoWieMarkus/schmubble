import type { Request } from "express";
import createHttpError from "http-errors";
import { z } from "zod";

export const validateUserId = (request: Request) => {
    const UserIdSchema = z.object({ userId: z.string() });
    const { userId } = UserIdSchema.parse(request.params);
    return userId;
};

export const validateSkinId = (request: Request) => {
    const SkinIdSchema = z.object({ skinId: z.number() });
    const { skinId } = SkinIdSchema.parse(request.params);
    return skinId;
};

export const validateRequiresAuthentication = (request: Request) => {
    const { userId } = request;
    if (userId === undefined) {
        throw createHttpError(403, "Please provide a valid token.");
    }
    return userId;
};

export const validatePage = (page: string) => {
    const pageInt = Number.parseInt(page);
    if (Number.isNaN(pageInt) || pageInt < 0) {
        throw createHttpError(400, "Invalid page number.");
    }
    return pageInt;
}

