import bcrypt from "bcryptjs";
import { RequestHandler } from "express";
import createHttpError from "http-errors";
import { z } from "zod";
import { database } from "../database";
import { Validation } from "../utils";
import { PlayerWithProfilePictureQuery } from "../utils/query";
import { Roles, RoleSchema } from "../utils/role";

export const changeUserRole: RequestHandler = async (request, response) => {

    const ChangeUserRoleSchema = z.object({
        password: z.string(),
        role: RoleSchema,
        userId: z.string()
    });

    const adminId = Validation.validateRequiresAuthentication(request);
    const adminUser = await database.user.findFirst({
        where: {
            id: adminId,
            role: Roles.ADMIN
        }
    });
    if (adminUser === null) {
        throw createHttpError(400, "You do not have permission to change admin status.");
    }

    const { password, role, userId } = ChangeUserRoleSchema.parse(request.body);

    if (adminId === userId) {
        throw createHttpError(400, "You cannot change your own admin status.");
    }

    const passwordCorrect = await bcrypt.compare(password, adminUser.password);
    if (!passwordCorrect) {
        throw createHttpError(400, "Password is incorrect.");
    }

    const user = await database.user.update({
        where: { id: userId },
        data: {
            role
        }
    });
    response.status(200).json({ role: user.role });
}

export const getUserDetails: RequestHandler = async (request, response) => {
    const userId = Validation.validateUserId(request);
    const user = await database.user.findUnique({
        where: {
            id: userId
        },
        select: {
            ban: {
                include: {
                    moderator: {
                        include: {
                            player: PlayerWithProfilePictureQuery
                        }
                    }
                },
                orderBy: {
                    expires: "desc"
                }
            },
            id: true,
            createdAt: true,
            player: PlayerWithProfilePictureQuery,
            role: true,
            verified: true
        }
    });
    if (user === null) {
        throw createHttpError(404, "User not found.");
    }
    response.status(200).json(user);
}

const PLAYER_PAGE_SIZE = 25;

export const getUsers: RequestHandler = async (request, response) => {
    const PlayerQuerySchema = z.object({
        query: z.string().optional(),
        page: z.string()
    });
    const { query, page } = PlayerQuerySchema.parse(request.query);

    const pageInt = Validation.validatePage(page);
    const players = await database.user.findMany({
        where: {
            OR: [
                { username: { contains: query } },
                { player: { displayName: { contains: query } } }
            ]
        },
        select: {
            ban: {
                include: {
                    moderator: {
                        include: {
                            player: PlayerWithProfilePictureQuery
                        }
                    }
                },
                orderBy: {
                    expires: "desc"
                }
            },
            id: true,
            createdAt: true,
            player: PlayerWithProfilePictureQuery,
            role: true,
            verified: true
        },
        take: PLAYER_PAGE_SIZE,
        skip: PLAYER_PAGE_SIZE * pageInt
    });
    response.status(200).json(players ?? []);
}

