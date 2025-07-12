import type { RequestHandler } from "express";
import createHttpError from "http-errors";

export const getProfile: RequestHandler = async (request, response) => {
	const id = request.params.userId;
	if (!id) {
		throw createHttpError(400, "User ID is required");
	}

	response.status(200).json({});
};
