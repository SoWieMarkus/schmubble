import { Log, env } from "./utils";
import createHttpError from "http-errors";
import app from "./app";
import jwt from "jsonwebtoken";
import { Server } from "socket.io";
import { database } from "./database";
import { z } from "zod";

const websocket = new Server(app, {
    cors: {
        origin: ["http://localhost:4200", "http://scrabble.sowiemark.us"],
    },
});

websocket.use((socket, next) => {
    const token = socket.handshake.auth.token;
    if (token) {
        return next(createHttpError(401, "Authentication failed."));
    }

    jwt.verify(token, env.JWT_SECRET, async (error: jwt.VerifyErrors | null, decoded: unknown) => {
        const DecodedSchema = z.object({
            userId: z.string(),
            exp: z.number(),
        });

        if (error !== null) {
            return next(createHttpError(401, "Please provide a valid token."));
        }

        const { success, data } = DecodedSchema.safeParse(decoded);
        if (!success) {
            return next(createHttpError(401, "Please provide a valid token."));
        }

        const { exp, userId: id } = data;

        const user = await database.user.findUnique({
            where: { id }
        });

        if (user === null) {
            return next(
                createHttpError(401, "User with the provided token doesn't exist."),
            );
        }

        if (exp <= Date.now() / 1000) {
            return next(createHttpError(401, "Token has expired."));
        }

        socket.data.userId = id;
        next();
    });
});

websocket.on("connection", (socket) => {
    console.log(`${socket.data.userId} connected`);

    socket.on("message", (message) => {
        console.log(`Received message: ${message}`);
        // Handle messages
    });

    socket.on("disconnect", () => {
        console.log("Client disconnected");
        // Handle client disconnect
    });

    socket.emit("welcome", "Welcome to the WebSocket server!");
});


Log.info("Booting...");
app.listen(env.PORT, () => Log.complete(`Running on port "${env.PORT}"`));
