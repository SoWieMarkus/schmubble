import bcrypt from "bcryptjs";
import type { RequestHandler } from "express";
import createHttpError from "http-errors";
import { z } from "zod";
import { database } from "../database";
import { createToken } from "../utils";
import { createEmailVerificationToken } from "../utils/token";

const UsernameSchema = z.string().min(3).max(30);
const PasswordSchema = z.string().min(8).max(256);
const EmailSchema = z.string().email();

export const register: RequestHandler = async (request, response) => {
    const RegisterSchema = z.object({
        username: UsernameSchema,
        email: EmailSchema,
        password: PasswordSchema,
    });
    const { username, email, password } = RegisterSchema.parse(request.body);
    const isAvailable = await database.user.findFirst({
        where: {
            OR: [
                { username },
                { email }
            ]
        }
    });

    if (isAvailable !== null && isAvailable.email === email) {
        throw createHttpError(400, "User with this email already exists.");
    }

    if (isAvailable !== null && isAvailable.username === username) {
        throw createHttpError(400, "User with this username already exists.");
    }

    const hashedPassword = await bcrypt.hash(password, 10);
    const user = await database.user.create({
        data: {
            password: hashedPassword,
            email,
            username,
            player: {
                create: {
                    displayName: username,
                    statistics: {
                        create: {}
                    }
                }
            },
            verificationToken: createEmailVerificationToken()
        },
    });

    const token = createToken(user.id);
    response.status(200).json({ token });
}

export const login: RequestHandler = async (request, response) => {
    const LoginSchema = z.object({
        user: z.union([UsernameSchema, EmailSchema]),
        password: PasswordSchema,
    });
    const result = LoginSchema.parse(request.body);
    const user = await database.user.findFirst({
        where: {
            OR: [
                { username: result.user },
                { email: result.user }
            ]
        }
    });

    if (user === null) {
        throw createHttpError(401, "Authentication failed.");
    }

    const passwordMatch = await bcrypt.compare(result.password, user.password);
    if (!passwordMatch) {
        throw createHttpError(401, "Authentication failed.");
    }
    const token = createToken(user.id);
    response.status(200).json({ token });
}