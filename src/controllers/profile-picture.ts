import { RequestHandler } from "express";
import createHttpError from "http-errors";
import path from "path";
import { z } from "zod";
import { database } from "../database";

export const createProfilePicture: RequestHandler = async (request, response) => {
}

export const updateProfilePicture: RequestHandler = async (request, response) => {
}

export const removeProfilePicture: RequestHandler = async (request, response) => {
}

export const getProfilePictures: RequestHandler = async (request, response) => {
    const pictures = await database.profilePicture.findMany({
        where: { isPublic: true },
        select: { name: true }
    });
    response.status(200).json(pictures);
}

export const getProfilePicture: RequestHandler = async (request, response) => {
    const ProfilePictureNameSchema = z.object({
        name: z.string()
    })
    const { name } = ProfilePictureNameSchema.parse(request.params)
    const profilePicture = await database.profilePicture.findUnique({
        where: { name }
    });
    if (profilePicture === null) throw createHttpError(404, "Profile picture not found.");

    const filePath = path.resolve(`assets/profile-pictures/${profilePicture.fileName}`);
    response.sendFile(filePath);
}

export const getDefaultPicture: RequestHandler = async (request, response) => {
    const filePath = path.resolve("assets/profile-pictures/default.jpg");
    response.sendFile(filePath);
}