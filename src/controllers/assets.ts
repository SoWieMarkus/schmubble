import { RequestHandler } from "express";

export const getDictionary: RequestHandler = async (request, response) => {
    // TODO
    response.status(200).json({ dictionary: [] });
}