import cors from "cors";
import express, {
    json,
    type NextFunction,
    type Request,
    type Response,
} from "express";
import createHttpError, { isHttpError } from "http-errors";
import http from "node:http";
import { Server } from "socket.io";
import { websocketAuthentication } from "./middleware/websocket-authentication";
import { AdminRouter, AuthenticationRouter, BanRouter, BotRouter, FriendRouter, GameRouter, PlayerRouter, ProfilePictureRouter, SkinRouter } from "./routes";
import { Log } from "./utils";
import websocket from "./websocket";

const app = express();
const server = http.createServer(app);
const io = new Server(server, {
    cors: {
        origin: ["http://localhost:4200", "https://scrabble.sowiemark.us"],
    },
});

io.use(websocketAuthentication)

io.on("connection", (socket) => {
    const id = socket.data.userId;
    websocket.addClient(id, socket);
});

app.use(cors());
app.use(json());

app.use("/admin", AdminRouter);
app.use("/bans", BanRouter);
app.use("/bots", BotRouter);
app.use("/authentication", AuthenticationRouter);
app.use("/profilePictures", ProfilePictureRouter);
app.use("/games", GameRouter);
app.use("/player", PlayerRouter);
app.use("/friends", FriendRouter);
app.use("/skins", SkinRouter);

// Handling of unknown endpoints
app.use((request, response, next) => {
    next(createHttpError(404, "Endpoint not found."));
});

// Error handling
app.use(
    (
        error: unknown,
        request: Request,
        response: Response,
        next: NextFunction,
    ) => {
        console.log(error);
        const errorMessage = isHttpError(error)
            ? error.message
            : "An unknown error occured.";
        const errorStatus = isHttpError(error) ? error.status : 500;
        Log.error(`Status ${errorStatus}: ${errorMessage}`);
        response.status(errorStatus).json({ error: errorMessage });
    },
);


export default server;
