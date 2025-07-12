import { Schema } from "@schmubble/shared";
import type { RequestHandler } from "express";
import createHttpError from "http-errors";
import * as z from "zod";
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
		throw createHttpError(400, z.prettifyError(error));
	}

	const { userId: targetUserId } = data;

	if (targetUserId === userId) {
		throw createHttpError(400, "You cannot send a friend request to yourself");
	}

	const targetUser = await database.user.findUnique({
		where: { id: targetUserId },
		select: { id: true, username: true },
	});

	if (!targetUser) {
		throw createHttpError(404, "Target user not found");
	}

	response.status(200).json({
		message: `Friend request sent to ${targetUser.username}`,
		targetUserId: targetUser.id,
	});

	// Check if they are already friends

	// Check if a friend request is already sent
};

export const answerFriendRequest: RequestHandler = async (request, response) => {
	const { success, data, error } = Schema.friends.answerRequest.safeParse(request.body);
	if (!success) {
		throw createHttpError(400, z.prettifyError(error));
	}

	const userId = request.userId;
	if (!userId) {
		throw createHttpError(401, "User ID is required");
	}
	const { friendRequestId } = data;

	const friendRequest = await database.friendRequest.findUnique({
		where: { id: friendRequestId },
		select: { fromId: true, toId: true },
	});

	if (!friendRequest) {
		throw createHttpError(404, "Friend request not found");
	}

	if (friendRequest.toId !== userId) {
		throw createHttpError(403, "You can only answer friend requests sent to you");
	}

	response.status(200).send();
};
