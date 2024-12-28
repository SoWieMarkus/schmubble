import type { RequestHandler } from "express";
import { Validation } from "../utils";
import { database } from "../database";
import { z } from "zod";

export const getMe: RequestHandler = async (request, response) => {
    const id = Validation.validateRequiresAuthentication(request);
    const player = await database.player.findUnique({
        where: { id },
        include: { statistics: true }
    });
    response.status(200).json(player);
}

export const getPlayer: RequestHandler = async (request, response) => {
    const id = Validation.validateUserId(request);
    const player = await database.player.findUnique({
        where: { id },
        include: { statistics: true }
    });
    response.status(200).json(player);
}

const PLAYER_PAGE_SIZE = 25;

export const getPlayers: RequestHandler = async (request, response) => {
    const PlayerQuerySchema = z.object({
        query: z.string().optional(),
        page: z.string()
    });
    const { query, page } = PlayerQuerySchema.parse(request.query);

    const pageInt = Validation.validatePage(page);
    const players = await database.player.findMany({
        where: {
            OR: [
                { displayName: { contains: query } },
                { user: { username: { contains: query } } }
            ]
        },
        take: PLAYER_PAGE_SIZE,
        skip: PLAYER_PAGE_SIZE * pageInt
    });
    response.status(200).json(players ?? []);
}
