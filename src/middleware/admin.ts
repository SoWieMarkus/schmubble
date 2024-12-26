import type { RequestHandler } from "express";
import createHttpError from "http-errors";
import { env } from "../utils";
import jwt from "jsonwebtoken";
import { database } from "../database";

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
        if (
            error !== null ||
            decoded === undefined ||
            typeof decoded === "string" ||
            decoded.userId === undefined ||
            decoded.exp === undefined
        ) {
            return next(createHttpError(401, "Please provide a valid token."));
        }

        const id = decoded.userId;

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

        if (decoded.exp <= Date.now() / 1000) {
            return next(createHttpError(401, "Token has expired."));
        }

        request.userId = id;
        next();
    });
};