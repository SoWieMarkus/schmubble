import type { RequestHandler } from "express";
import createHttpError from "http-errors";
import jwt from "jsonwebtoken";
import { z } from "zod";
import { database } from "../database";
import { isUserBanned } from "../utils/ban";
import { hasUserAllowedRole, Role, Roles } from "../utils/role";
import { env } from "../utils";


export const requiresAuthentication = (role: Role = "USER", allowBanned = false, needsDashboardAccess = false): RequestHandler => {
    return async (request, response, next) => {
        const token = request.headers.authorization;
        if (token === undefined) {
            return next(createHttpError(401, "Please provide a valid token."));
        }

        jwt.verify(token, env.JWT_SECRET, async (error, decoded) => {
            const DecodedSchema = z.object({
                userId: z.string(),
                dashboardAccess: z.boolean(),
                exp: z.number(),
            });

            console.log(error);

            if (error !== null) {
                return next(createHttpError(401, "Please provide a valid token."));
            }

            const { success, data, error: test } = DecodedSchema.safeParse(decoded);
            if (!success) {
                console.log(test);
                return next(createHttpError(401, "Please provide a valid token."));
            }

            const { exp, userId: id, dashboardAccess } = data;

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

            if (needsDashboardAccess && !dashboardAccess) {
                return next(createHttpError(401, "You are not allowed to access this resource."));
            }

            request.userId = id;
            next();
        });

    }
}


export const requiresClientAuthentication = requiresAuthentication(Roles.USER, false, false);
export const requiresUserAllowBanAuthentication = requiresAuthentication(Roles.USER, true, false);
export const requiresAdminAuthentication = requiresAuthentication(Roles.ADMIN, false, true);
export const requiresModeratorAuthentication = requiresAuthentication(Roles.MODERATOR, false, true);