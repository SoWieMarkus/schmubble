import createHttpError from "http-errors";
import jwt from "jsonwebtoken";
import { ExtendedError, Socket } from "socket.io";
import { z } from "zod";
import { database } from "../database";
import { env } from "../utils";
import { isUserBanned } from "../utils/ban";

export const websocketAuthentication = async (socket: Socket, next: (err?: ExtendedError) => void) => {

    const token = socket.handshake.auth.token;
    if (!token) {
        return next(createHttpError(401, "Authentication failed."));
    }

    jwt.verify(token, env.JWT_SECRET, async (error: jwt.VerifyErrors | null, decoded: unknown) => {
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

        const ban = await isUserBanned(id);
        if (ban !== null) {
            return next(createHttpError(403, `You are banned until ${ban.expires}.`));
        }

        socket.data.userId = id;
        next();
    });
};