import { RequestHandler } from "express";
import { Validation } from "../utils";
import { database } from "../database";
import createHttpError from "http-errors";
import path from "node:path";

export const getSkinFront: RequestHandler = async (request, response) => {
    const filePath = path.resolve("assets/skins/teddy-thile.png");
    response.sendFile(filePath);
}

export const getSkinBack: RequestHandler = async (request, response) => {
    const skinId = Validation.validateSkinId(request);
    const skin = await database.skin.findUnique({
        where: {
            id: skinId
        }
    });
    if (skin === null) {
        throw createHttpError(404, "Skin not found.");
    }
    const filePath = path.resolve("assets/skins/teddy-thile.png");
    response.sendFile("skins/" + skin.back);

}

export const getSkin: RequestHandler = async (request, response) => {
    const skinId = Validation.validateSkinId(request);
    const skin = await database.skin.findUnique({
        where: {
            id: skinId
        }
    });
    if (skin === null) {
        throw createHttpError(404, "Skin not found.");
    }
    response.json(skin);

}

export const addSkin: RequestHandler = async (request, response) => {

}

export const deleteSkin: RequestHandler = async (request, response) => {

}