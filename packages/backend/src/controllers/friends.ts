import { Schema } from "@schmubble/shared";
import type { RequestHandler } from "express";
import createHttpError from "http-errors";
import { database } from "../database";


export const getFriends: RequestHandler = async (request, response) => {
    const userId = request.query.userId ?? request.userId;
    if (!userId) {
        throw createHttpError(401, "User ID is required");
    }

    response.status(200).json([]);
};

export const sendFriendRequest: RequestHandler = async (request, response) => {
    const userId = request.userId;
    if (!userId) {
        throw createHttpError(401, "User ID is required");
    }

    const { success, data, error } = Schema.friends.sendRequest.safeParse(request.body);
    if (!success) {
        throw createHttpError(400, error.errors[0].message);
    }

    const { userId: targetUserId } = data;


    if (targetUserId === userId) {
        throw createHttpError(400, "You cannot send a friend request to yourself");
    }

    const targetUser = await database.user.findUnique({
        where: { id: targetUserId },
        select: { id: true, username: true }
    });

    if (!targetUser) {
        throw createHttpError(404, "Target user not found");
    }

    // Check if they are already friends

    // Check if a friend request is already sent


}

export const answerFriendRequest: RequestHandler = async (request, response) => {
    const { success, data, error } = Schema.friends.answerRequest.safeParse(request.body);
    if (!success) {
        throw createHttpError(400, error.errors[0].message);
    }

    const userId = request.userId;
    if (!userId) {
        throw createHttpError(401, "User ID is required");
    }
    const { friendRequestId, answer } = data;

    const friendRequest = await database.friendRequest.findUnique({
        where: { id: friendRequestId },
        select: { fromId: true, toId: true }
    });

    if (!friendRequest) {
        throw createHttpError(404, "Friend request not found");
    }

    if (friendRequest.toId !== userId) {
        throw createHttpError(403, "You can only answer friend requests sent to you");
    }

    // TODO 


    response.status(200).send();
}
