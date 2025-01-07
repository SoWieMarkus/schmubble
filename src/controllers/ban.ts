import { RequestHandler } from "express";
import { z } from "zod";
import { database } from "../database";
import { Validation } from "../utils";
import { isUserBanned } from "../utils/ban";

export const getBanStatus: RequestHandler = async (request, response) => {
    const id = Validation.validateRequiresAuthentication(request);
    const ban = await isUserBanned(id);
    if (ban === null) {
        response.status(200).json(null);
        return;
    }
    const { reason, expires } = ban;
    response.status(200).json({ reason, expires });
}

export const getBansOfUser: RequestHandler = async (request, response) => {
    const userId = Validation.validateUserId(request);
    const bans = await database.ban.findMany({
        where: {
            userId
        }
    });
    response.status(200).json({ bans });
}

export const ban: RequestHandler = async (request, response) => {
    const BanSchema = z.object({
        userId: z.string(),
        duration: z.number(), // in seconds
        reason: z.string()
    });

    const id = Validation.validateRequiresAuthentication(request);
    const { duration, userId, reason } = BanSchema.parse(request.body);
    const expires = new Date(Date.now() + duration * 1000);
    const ban = await database.user.update({
        where: { id: userId },
        data: {
            ban: {
                create: {
                    expires,
                    reason,
                    moderator: {
                        connect: {
                            id
                        }
                    }
                }
            }
        }
    });
    response.status(200).json(ban);
}

export const removeBan: RequestHandler = async (request, response) => {
    const RemoveBanSchema = z.object({
        banId: z.string()
    });
    const { banId } = RemoveBanSchema.parse(request.body);
    const ban = await database.ban.delete({
        where: { id: banId }
    });
    response.status(200).json(ban);
}