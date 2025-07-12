import type { RequestHandler } from "express";
import createHttpError from "http-errors";
import { database } from "../database";

export const me: RequestHandler = async (request, response) => {
	const userId = request.userId;
	if (!userId) {
		throw createHttpError(401, "User ID is required");
	}

	// Fetch user data from the database
	const user = await database.user.findUnique({
		where: { id: userId },
		select: { id: true, username: true, email: true },
	});

	if (!user) {
		throw createHttpError(404, "User not found");
	}

	response.status(200).json(user);
};
