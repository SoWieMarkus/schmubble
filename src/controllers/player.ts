import type { RequestHandler } from "express";
import { Validation } from "../utils";
import { database } from "../database";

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
