import type { RequestHandler } from "express";
import createHttpError from "http-errors";
import { database } from "../database";
import { SaveUserQuery, Validation } from "../utils";

export const requestFriend: RequestHandler = async (request, response) => { };

export const acceptFriend: RequestHandler = async (request, response) => {
};


export const declineFriend: RequestHandler = async (request, response) => {

};

export const removeFriend: RequestHandler = async (request, response) => {
}

export const getFriends: RequestHandler = async (request, response) => {
    const id = Validation.validateRequiresAuthentication(request);
    const user = await database.user.findUnique({
        where: { id },
        select: {
            friends: {
                select: {
                    user: {
                        select: SaveUserQuery
                    }
                }
            }
        }
    });
    if (user === null) {
        throw createHttpError(400, "User doesnt exist.");
    }
    response.status(200).json(user.friends)
}