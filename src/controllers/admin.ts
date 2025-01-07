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

    const id = Validation.validateRequiresAuthentication(request);
    const adminUser = await database.user.findFirst({
        where: {
            id,
            role: Roles.ADMIN
        }
    });
    if (adminUser === null) {
        throw createHttpError(400, "You do not have permission to change admin status.");
    }

    if (adminUser.id === id) {
        throw createHttpError(400, "You cannot change your own admin status.");
    }

    const { password, role, userId } = ChangeUserRoleSchema.parse(request.body);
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

