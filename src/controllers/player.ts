import type { RequestHandler } from "express";
import { z } from "zod";
import { database } from "../database";
import { ProfilePictureQuery, Validation } from "../utils";
import createHttpError from "http-errors";

export const getMe: RequestHandler = async (request, response) => {
    const id = Validation.validateRequiresAuthentication(request);
    const player = await database.player.findUnique({
        where: { id },
        include: { statistics: true, profilePicture: ProfilePictureQuery }
    });
    response.status(200).json(player);
}

export const getPlayer: RequestHandler = async (request, response) => {
    const id = Validation.validateUserId(request);
    const player = await database.player.findUnique({
        where: { id },
        include: { statistics: true, profilePicture: ProfilePictureQuery }
    });
    if (player === null) {
        throw createHttpError(404, "Player not found.");
    }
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
        include: { profilePicture: ProfilePictureQuery },
        take: PLAYER_PAGE_SIZE,
        skip: PLAYER_PAGE_SIZE * pageInt
    });
    response.status(200).json(players ?? []);
}

export const updatePlayer: RequestHandler = async (request, response) => {
    const id = Validation.validateRequiresAuthentication(request);
    const UpdatePlayerSchema = z.object({
        displayName: Validation.UsernameSchema,
        profilePicture: z.string().optional()
    });
    const { displayName, profilePicture } = UpdatePlayerSchema.parse(request.body);


    if (profilePicture !== undefined) {
        const profilePictureExists = await database.profilePicture.findUnique({
            where: { name: profilePicture }
        });

        if (!profilePictureExists) {
            throw createHttpError(404, "Profile picture does not exist.");
        }
    }

    const player = await database.player.update({
        where: { id },
        data: {
            displayName,
            profilePicture: profilePicture ? { connect: { name: profilePicture } } : undefined
        },
        include: { profilePicture: true },
    });
    response.status(200).json(player);
}
