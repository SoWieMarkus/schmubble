import type { RequestHandler } from "express";
import createHttpError from "http-errors";
import jwt from "jsonwebtoken";
import { env } from "../utils";
import { database } from "../database";
import { z } from "zod";
import { hasUserAllowedRole, Role, Roles } from "../utils/role";
import { isUserBanned } from "../utils/ban";


export const requiresAuthentication = (role: Role = "USER", allowBanned = false): RequestHandler => {
    return async (request, response, next) => {
        const token = request.headers.authorization;
        if (token === undefined) {
            return next(createHttpError(401, "Please provide a valid token."));
        }

        jwt.verify(token, env.JWT_SECRET, async (error, decoded) => {
            const DecodedSchema = z.object({
                userId: z.string(),
                exp: z.number(),
            });

            if (error !== null) {
                return next(createHttpError(401, "Please provide a valid token."));
            }

            const { success, data } = DecodedSchema.safeParse(decoded);
            if (!success) {
                return next(createHttpError(401, "Please provide a valid token."));
            }

            const { exp, userId: id } = data;

            const user = await database.user.findUnique({
                where: { id }
            });

            if (user === null) {
                return next(createHttpError(401, "User with the provided token doesn't exist."));
            }

            if (exp <= Date.now() / 1000) {
                return next(createHttpError(401, "Token has expired."));
            }

            if (!hasUserAllowedRole(user, role)) {
                return next(createHttpError(401, "You are not allowed to access this resource."));
            }

            if (!allowBanned) {
                const ban = await isUserBanned(id);
                if (ban !== null) {
                    return next(createHttpError(403, `You are banned until ${ban.expires}.`));
                }
            }

            request.userId = id;
            next();
        });

    }
}


export const requiresUserAuthentication = requiresAuthentication(Roles.USER);
export const requiresAdminAuthentication = requiresAuthentication(Roles.ADMIN);
export const requiresModeratorAuthentication = requiresAuthentication(Roles.MODERATOR);