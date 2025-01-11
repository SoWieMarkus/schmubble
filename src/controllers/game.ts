import { RequestHandler } from "express";
import { z } from "zod";
import { GameWithPlayersQuery, Validation } from "../utils";
import { database } from "../database";
import { Scrabble } from "../engine";
import createHttpError from "http-errors";


const GameIdSchema = z.object({ gameId: z.string() });


export const state: RequestHandler = async (request, response) => {
    const gameId = Validation.validateGameId(request);
    const userId = Validation.validateRequiresAuthentication(request);

    // get best possible score
    // get amount tiles in bag

    const state = await database.game.findFirst({
        where: {
            AND: {
                id: gameId,
                players: {
                    some: {
                        id: userId
                    }
                }
            }
        },
        include: {
            board: true,
            players: {
                include: {
                    bot: true,
                    user: true
                }
            }
        }
    });
    if (state === null) {
        throw createHttpError(404, "Game not found.");
    }

    const game = Scrabble.load(state);




    response.status(200).json({});

}


export const move: RequestHandler = async (request, response) => {
    const TileSchema = z.object({ row: z.number(), column: z.number(), id: z.number() });
    const MoveSchema = GameIdSchema.extend({ tiles: z.array(TileSchema) });
    const { gameId, tiles } = MoveSchema.parse(request.body);
    const userId = Validation.validateRequiresAuthentication(request);

    const game = await database.game.findUnique({
        where: { id: gameId },
        include: GameWithPlayersQuery
    });

    if (game === null) {
        throw createHttpError(404, "Game not found.");
    }

    try {
        const scrabble = Scrabble.load(game);
        scrabble.move();

        await database.game.update({
            where: { id: gameId },
            data: scrabble.save()
        });
    } catch (error) {
        throw createHttpError(400, "Failed to perform the move.");
    }

    // TODO check if game is over
    // TODO calculate the statistics
    // TODO notify the other player
    response.status(200).json({ success: true });

}

export const exchange: RequestHandler = async (request, response) => {
    const ExchangeSchema = GameIdSchema.extend({ tiles: z.array(z.number()) });
    const { gameId, tiles } = ExchangeSchema.parse(request.body);
    const userId = Validation.validateRequiresAuthentication(request);

    const game = await database.game.findUnique({
        where: { id: gameId },
        include: GameWithPlayersQuery
    });

    if (game === null) {
        throw createHttpError(404, "Game not found.");
    }

    try {
        const scrabble = Scrabble.load(game);
        scrabble.exchange();
        await database.game.update({
            where: { id: gameId },
            data: scrabble.save()
        });
    } catch (error) {
        throw createHttpError(400, "Failed to perform the move.");
    }
    // TODO check if game is over

    // TODO calculate the statistics
    // TODO notify the other player
    response.status(200).json({ success: true });


}

export const pass: RequestHandler = async (request, response) => {
    const { gameId } = GameIdSchema.parse(request.body);
    const userId = Validation.validateRequiresAuthentication(request);

    const game = await database.game.findUnique({
        where: { id: gameId },
        include: GameWithPlayersQuery
    });

    if (game === null) {
        throw createHttpError(404, "Game not found.");
    }

    try {
        const scrabble = Scrabble.load(game);
        scrabble.pass();

        await database.game.update({
            where: { id: gameId },
            data: scrabble.save()
        });
    } catch (error) {
        throw createHttpError(400, "Failed to perform the move.");
    }
    // TODO check if game is over

    // TODO calculate the statistics
    // TODO notify the other player
    response.status(200).json({ success: true });

}

export const surrender: RequestHandler = async (request, response) => {
    const { gameId } = GameIdSchema.parse(request.body);
    const userId = Validation.validateRequiresAuthentication(request);

    // TODO
    // TODO check if game is over

    // surrender the game for the player
    // apply the surrender
    // notify the other player
    response.status(200).json({ success: true });


}
