import type { RequestHandler } from "express";
import createHttpError from "http-errors";
import { database } from "../database";
import { Validation } from "../utils";
import { z } from "zod";
import { PlayerWithProfilePictureQuery } from "../utils/query";

export const getFriends: RequestHandler = async (request, response) => {
    const userId = Validation.validateRequiresAuthentication(request);
    const user = await database.user.findUnique({
        where: { id: userId },
        select: {
            friends: {
                select: {
                    player: PlayerWithProfilePictureQuery
                }
            }
        }
    });
    if (user === null) {
        throw createHttpError(404, "User not found.");
    }
    response.status(200).json(user.friends.map(friend => friend.player) ?? []);
};

export const sendFriendRequest: RequestHandler = async (request, response) => {
    const userId = Validation.validateRequiresAuthentication(request);
    const FriendRequestSchema = z.object({
        friendId: z.string()
    });
    const { friendId } = FriendRequestSchema.parse(request.body);
    if (friendId === userId) {
        throw createHttpError(400, "You cannot send a friend request to yourself.");
    }

    const friend = await database.user.findUnique({
        where: { id: friendId }
    });

    if (friend === null) {
        throw createHttpError(404, "Friend not found.");
    }

    const existingFriend = await database.user.findFirst({
        where: {
            id: userId,
            friends: {
                some: {
                    id: friendId
                }
            }
        }
    });
    if (existingFriend) {
        throw createHttpError(400, "You are already friends with this user.");
    }

    const existingRequest = await database.friendRequest.findFirst({
        where: {
            OR: [
                {
                    fromId: userId,
                    toId: friendId
                },
                {
                    fromId: friendId,
                    toId: userId
                }
            ]
        }
    });

    if (existingRequest) {
        throw createHttpError(400, "Friend request already exists.");
    }

    await database.friendRequest.create({
        data: {
            from: { connect: { id: userId } },
            to: { connect: { id: friendId } }
        }
    });
    response.status(200).json({ message: "Friend request sent." });
}

export const acceptFriendRequest: RequestHandler = async (request, response) => {
    const FriendRequestSchema = z.object({
        requestId: z.string()
    });
    const { requestId } = FriendRequestSchema.parse(request.body);
    const friendRequest = await database.friendRequest.findUnique({
        where: { id: requestId }
    });
    if (friendRequest === null) {
        throw createHttpError(404, "Friend request not found.");
    }

    await database.user.update({
        where: { id: friendRequest.toId },
        data: {
            friends: {
                connect: { id: friendRequest.fromId }
            },
            friendsOf: {
                connect: { id: friendRequest.fromId }
            }
        }
    });
    await database.user.update({
        where: { id: friendRequest.fromId },
        data: {
            friends: {
                connect: { id: friendRequest.toId }
            },
            friendsOf: {
                connect: { id: friendRequest.toId }
            }
        }
    });

    await database.friendRequest.delete({
        where: { id: requestId }
    });
    response.status(200).json({ message: "Friend request accepted." });
}

export const declineFriendRequest: RequestHandler = async (request, response) => {
    const FriendRequestSchema = z.object({
        requestId: z.string()
    });
    const { requestId } = FriendRequestSchema.parse(request.body);
    await database.friendRequest.delete({
        where: { id: requestId }
    });
    response.status(200).json({ message: "Friend request accepted." });
}

export const removeFriend: RequestHandler = async (request, response) => {
    const userId = Validation.validateRequiresAuthentication(request);
    const FriendSchema = z.object({
        friendId: z.string()
    });
    const { friendId } = FriendSchema.parse(request.body);
    const friend = await database.user.findUnique({
        where: { id: friendId }
    });
    if (friend === null) {
        throw createHttpError(404, "Friend not found.");
    }

    await database.user.update({
        where: { id: userId },
        data: {
            friends: {
                disconnect: { id: friendId }
            },
            friendsOf: {
                disconnect: { id: friendId }
            }
        }
    });
    await database.user.update({
        where: { id: friendId },
        data: {
            friends: {
                disconnect: { id: userId }
            },
            friendsOf: {
                disconnect: { id: userId }
            }
        }
    });
    response.status(200).json({ message: "Friend removed." });
}

export const getFriendRequests: RequestHandler = async (request, response) => {
    const userId = Validation.validateRequiresAuthentication(request);
    const incoming = await database.friendRequest.findMany({
        where: { toId: userId },
        include: {
            from: { select: { player: PlayerWithProfilePictureQuery } }
        }
    });
    const outgoing = await database.friendRequest.findMany({
        where: { fromId: userId },
        include: { to: { select: { player: PlayerWithProfilePictureQuery } } }
    });
    response.status(200).json({ incoming, outgoing });
}

const PLAYER_PAGE_SIZE = 25;

export const getValidPlayersToSendFriendRequest: RequestHandler = async (request, response) => {
    const userId = Validation.validateRequiresAuthentication(request);

    const PlayerQuerySchema = z.object({
        query: z.string().optional(),
        page: z.string().default("0")
    });
    const { query, page } = PlayerQuerySchema.parse(request.query);

    const pageInt = Validation.validatePage(page);

    const user = await database.user.findUnique({
        where: { id: userId },
        select: {
            friends: true,
            incomingFriendRequests: true,
            outgoingFriendRequests: true
        }
    });

    if (user === null) {
        throw createHttpError(404, "User not found.");
    }

    const excludedIds = [
        userId,
        ...user.friends.map(friend => friend.id),
        ...user.incomingFriendRequests.map(request => request.fromId),
        ...user.outgoingFriendRequests.map(request => request.toId)
    ];

    const validPlayers = await database.user.findMany({
        where: {
            AND: [
                {
                    OR: [
                        { username: { contains: query } },
                        { player: { displayName: { contains: query } } }
                    ]
                },
                {
                    id: {
                        notIn: excludedIds
                    }
                }
            ]

        },
        select: {
            player: PlayerWithProfilePictureQuery
        },
        take: PLAYER_PAGE_SIZE,
        skip: PLAYER_PAGE_SIZE * pageInt
    });

    response.status(200).json(validPlayers.map(player => player.player) ?? []);
};