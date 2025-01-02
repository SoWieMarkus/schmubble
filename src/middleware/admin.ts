import type { RequestHandler } from "express";
import createHttpError from "http-errors";
import { env } from "../utils";
import jwt from "jsonwebtoken";
import { database } from "../database";
import { z } from "zod";

export const requiresAdminAuthentication: RequestHandler = (
    request,
    response,
    next,
) => {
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
            return next(
                createHttpError(401, "User with the provided token doesn't exist."),
            );
        }

        if (!user.admin) {
            return next(createHttpError(401, "User is not an admin."));
        }

        if (exp <= Date.now() / 1000) {
            return next(createHttpError(401, "Token has expired."));
        }

        request.userId = id;
        next();
    });
};