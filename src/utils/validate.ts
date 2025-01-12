import type { Request } from "express";
import createHttpError from "http-errors";
import { z } from "zod";

export const UsernameSchema = z.string().trim().min(3).max(30);
export const PasswordSchema = z.string().trim().min(8).max(256);
export const EmailSchema = z.string().trim().email();

export const validateUserId = (request: Request) => {
    const UserIdSchema = z.object({ userId: z.string() });
    const { userId } = UserIdSchema.parse(request.params);
    return userId;
};

export const validateSkinId = (request: Request) => {
    const SkinIdSchema = z.object({ skinId: z.string() });
    const { skinId } = SkinIdSchema.parse(request.params);
    const id = Number.parseInt(skinId);
    if (Number.isNaN(id) && id >= 0) {
        throw createHttpError(400, "skinId must be a number.");
    }
    return id;
};

export const validateBotId = (request: Request) => {
    const BotIdSchema = z.object({ botId: z.string() });
    const { botId } = BotIdSchema.parse(request.params);
    const id = Number.parseInt(botId);
    if (Number.isNaN(id) && id >= 0) {
        throw createHttpError(400, "botId must be a number.");
    }
    return id;
};

export const validateGameId = (request: Request) => {
    const GameIdSchema = z.object({ gameId: z.string() });
    const { gameId } = GameIdSchema.parse(request.params);
    return gameId;
}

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

