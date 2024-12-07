import type { RequestHandler } from "express";
import { database } from "../database";
import { SaveUserQuery, Validation } from "../utils";

export const details: RequestHandler = async (request, response) => {
    const id = Validation.validateRequiresAuthentication(request);
    const user = await database.user.findUnique({
        where: { id },
        select: SaveUserQuery
    });
    response.status(200).json(user);
}

export const getDetailsById: RequestHandler = async (request, response) => {
    const id = Validation.validateUserId(request);
    const user = await database.user.findUnique({
        where: { id },
        select: SaveUserQuery
    });
    response.status(200).json(user);
}