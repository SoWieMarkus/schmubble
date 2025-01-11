import type { RequestHandler } from "express";
import createHttpError from "http-errors";
import { z } from "zod";
import { database } from "../database";
import { Config, LocaleSchema, Scrabble } from "../engine";
import { GameWithPlayersQuery, makeUnique, MAX_AMOUNT_PLAYERS, MIN_AMOUNT_PLAYERS, Validation } from "../utils";

export const checkStartGame = async (gameId: string) => {
    const game = await database.game.findFirst({
        where: {
            id: gameId,
            running: false,
            canceled: false
        },
        include: GameWithPlayersQuery
    });
    if (game === null) return;

    const scrabble = Scrabble.load(game);
    if (!scrabble.allPlayersAnsweredRequest()) return;

    const amountOfActivePlayers = scrabble.amountOfActivePlayers();


    const running = amountOfActivePlayers >= MIN_AMOUNT_PLAYERS;

    await database.game.update({
        where: { id: gameId },
        data: { running, canceled: !running }
    });
    // TODO notify all players

}

export const requestGame: RequestHandler = async (request, response) => {
    const GameRequestSchema = z.object({
        userId: z.string(),
        players: z.array(z.string()).max(3),
        bots: z.array(z.number()).max(3),
        locale: LocaleSchema,
        board: z.number()
    });

    const { userId, players, bots, locale, board } = GameRequestSchema.parse(request.body);

    const playerIds = makeUnique([userId, ...players]);
    const botIds = makeUnique(bots);

    const amountOfPlayers = playerIds.length + botIds.length + 1;
    if (players.length + bots.length > MAX_AMOUNT_PLAYERS || amountOfPlayers < MIN_AMOUNT_PLAYERS) {
        throw createHttpError(400, "Invalid amount of players.");
    }

    const boardExists = await database.board.findUnique({
        where: { id: board }
    });

    if (boardExists === null) {
        throw createHttpError(404, "Board not found.");
    }

    const playerData = [];
    for (const playerId of playerIds) {
        const player = await database.user.findUnique({
            where: { id: playerId },
            include: {
                gamePlayer: {
                    where: {
                        Game: {
                            running: true
                        }
                    }
                }
            }
        });
        if (player === null) {
            throw createHttpError(404, `Player ${playerId} not found.`);
        }

        let accepted = null;
        if (player.gamePlayer.length > 10) {
            accepted = false;
        } else if (player.id === userId) {
            accepted = true;
        }


        playerData.push({
            user: {
                connect: { id: player }
            },
            isBot: false,
            accepted
        });
    }

    const botData = [];
    for (const botId of bots) {
        const bot = await database.bot.findUnique({
            where: { id: botId }
        });
        if (bot === null) {
            throw createHttpError(404, `Bot ${botId} not found.`);
        }
        botData.push({
            bot: {
                connect: { id: bot }
            },
            accepted: true,
            isBot: true,
        });
    }

    const game = await database.game.create({
        data: {
            players: {
                create: [...playerData, ...botData].map((player, index) => ({ ...player, index }))
            },
            locale: locale,
            board: {
                connect: { id: board }
            },
        },
        include: GameWithPlayersQuery
    });

    const config = Config[locale];
    const gameState = Scrabble.calculateInitialState(config);
    await database.game.update({
        where: { id: game.id },
        data: { gameState }
    });
    checkStartGame(game.id);
    response.status(200).json({ id: game.id });
}

export const acceptGame: RequestHandler = async (request, response) => {
    const GameIdSchema = z.object({ gameId: z.string() });
    const { gameId } = GameIdSchema.parse(request.body);
    const userId = Validation.validateRequiresAuthentication(request);
    const gamePlayer = await database.gamePlayer.findFirst({
        where: {
            gameId,
            userId,
        }
    });

    if (gamePlayer === null) {
        throw createHttpError(404, "Game not found.");
    }

    if (gamePlayer.accepted !== null) {
        throw createHttpError(400, "Game Request was already answered.");
    }

    await database.gamePlayer.update({
        where: {
            id: gamePlayer.id
        },
        data: {
            accepted: true
        }
    });
    checkStartGame(gameId);
    response.status(200).json({ success: true });
}

export const declineGame: RequestHandler = async (request, response) => {
    const GameIdSchema = z.object({ gameId: z.string() });
    const { gameId } = GameIdSchema.parse(request.body);
    const userId = Validation.validateRequiresAuthentication(request);
    const gamePlayer = await database.gamePlayer.findFirst({
        where: {
            gameId,
            userId,
        }
    });

    if (gamePlayer === null) {
        throw createHttpError(404, "Game not found.");
    }

    if (gamePlayer.accepted !== null) {
        throw createHttpError(400, "Game Request was already answered.");
    }

    await database.gamePlayer.update({
        where: {
            id: gamePlayer.id
        },
        data: {
            accepted: false
        }
    });
    checkStartGame(gameId);
    response.status(200).json({ success: true });

}

