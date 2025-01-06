import { RequestHandler } from "express";
import { z } from "zod";
import { database } from "../database";
import { Validation } from "../utils";

const BotSchema = z.object({
    displayName: z.string(),
    averageScore: z.number(),
    public: z.boolean().optional(),
    profilePicture: z.number().optional()
});

export const createBot: RequestHandler = async (request, response) => {
    const { displayName, averageScore, public: isPublic, profilePicture } = BotSchema.parse(request.body);
    const bot = await database.bot.create({
        data: {
            displayName,
            averageScore,
            public: isPublic,
            profilePicture: { connect: { id: profilePicture } }
        }
    });
    response.status(201).json(bot);
}

export const updateBot: RequestHandler = async (request, response) => {
    const botId = Validation.validateBotId(request);
    const { displayName, averageScore, public: isPublic, profilePicture } = BotSchema.parse(request.body);
    const bot = await database.bot.update({
        where: { id: botId },
        data: {
            displayName,
            averageScore,
            public: isPublic,
            profilePicture: { connect: { id: profilePicture } }
        }
    });
    response.status(200).json(bot);
}

export const getBot: RequestHandler = async (request, response) => {
    const botId = Validation.validateBotId(request);
    const bot = await database.bot.findUnique({
        where: { id: botId }
    });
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
            displayName: { contains: query }
        },
        take: BOT_PAGE_SIZE,
        skip: BOT_PAGE_SIZE * pageInt
    });
    response.status(200).json(bots ?? []);
}
