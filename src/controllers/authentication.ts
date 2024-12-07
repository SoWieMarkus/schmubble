import bcrypt from "bcryptjs";
import type { RequestHandler } from "express";
import createHttpError from "http-errors";
import { z } from "zod";
import { database } from "../database";
import { createToken } from "../utils";


export const register: RequestHandler = async (request, response) => {
    const RegisterSchema = z.object({
        username: z.string(),
        password: z.string(),
    });
    const { username, password } = RegisterSchema.parse(request.body);
    const isAvailable = await database.user.findUnique({
        where: { username }
    });

    if (isAvailable !== null) {
        throw createHttpError(400, "User with this name already exists.");
    }

    const hashedPassword = await bcrypt.hash(password, 10);
    const user = await database.user.create({
        data: {
            password: hashedPassword,
            username
        },
    });
    const token = createToken(user.id);
    response.status(200).json({ token });
}

export const login: RequestHandler = async (request, response) => {
    const LoginSchema = z.object({
        username: z.string(),
        password: z.string(),
    });
    const { username, password } = LoginSchema.parse(request.body);

    const user = await database.user.findUnique({
        where: { username }
    });

    if (user === null) {
        throw createHttpError(401, "Authentication failed.");
    }

    const passwordMatch = await bcrypt.compare(password, user.password);
    if (!passwordMatch) {
        throw createHttpError(401, "Authentication failed.");
    }
    const token = createToken(user.id);
    response.status(200).json({ token });
}

export const deleteAccount: RequestHandler = async (request, response) => {

}