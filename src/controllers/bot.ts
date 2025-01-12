import { RequestHandler } from "express";
import { z } from "zod";
import { database } from "../database";
import { ProfilePictureQuery, Validation } from "../utils";
import createHttpError from "http-errors";

const BotSchema = z.object({
    displayName: z.string(),
    averageScore: z.number(),
    isPublic: z.boolean().optional(),
    profilePicture: z.string().optional()
});

export const createBot: RequestHandler = async (request, response) => {
    const { displayName, averageScore, isPublic, profilePicture } = BotSchema.parse(request.body);
    // TODO check if profile picture exists
    const bot = await database.bot.create({
        data: {
            displayName,
            averageScore,
            isPublic,
            profilePicture: { connect: { name: profilePicture } }
        }
    });
    response.status(201).json(bot);
}

export const updateBot: RequestHandler = async (request, response) => {
    const botId = Validation.validateBotId(request);
    const { displayName, averageScore, isPublic, profilePicture } = BotSchema.parse(request.body);
    // TODO check if profile picture exists
    const bot = await database.bot.update({
        where: { id: botId },
        data: {
            displayName,
            averageScore,
            isPublic,
            profilePicture: { connect: { name: profilePicture } }
        }
    });
    response.status(200).json(bot);
}

export const getBot: RequestHandler = async (request, response) => {
    const botId = Validation.validateBotId(request);
    const bot = await database.bot.findUnique({
        where: { id: botId, isPublic: true },
        include: { profilePicture: ProfilePictureQuery }
    });

    if (bot === null) {
        throw createHttpError(404, "Bot not found.");
    }

    response.status(200).json(bot);
}

const BOT_PAGE_SIZE = 25;

export const getBots: RequestHandler = async (request, response) => {
    const BotQuerySchema = z.object({
        query: z.string().optional(),
        page: z.string()
    });
    const { query, page } = BotQuerySchema.parse(request.query);

    const pageInt = Validation.validatePage(page);
    const bots = await database.bot.findMany({
        where: {
            isPublic: true,
            displayName: { contains: query }
        },
        include: { profilePicture: ProfilePictureQuery },
        take: BOT_PAGE_SIZE,
        skip: BOT_PAGE_SIZE * pageInt
    });
    response.status(200).json(bots ?? []);
}
