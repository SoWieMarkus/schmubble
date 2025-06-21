import http from "node:http";
import path from "node:path";
import cors from "cors";
import express, { json, type NextFunction, type Request, type Response } from "express";
import createHttpError, { isHttpError } from "http-errors";
import { Server } from "socket.io";
import { websocketAuthentication } from "./middlewares/websocket-authentication";
import { logger } from "./utils";
import websocket from "./websocket";

const app = express();
const server = http.createServer(app);
const io = new Server(server, {
	cors: {
		origin: ["http://localhost:4200", "https://schmubble.sowiemark.us"],
	},
});

io.use(websocketAuthentication);

io.on("connection", (socket) => {
	const id = socket.data.userId;
	websocket.addClient(id, socket);
});

app.use(express.static(path.join(__dirname, "../../frontend/dist/frontend/browser")));
app.use(cors());
app.use(json({ limit: "7mb" }));

const apiRouter = express.Router();

app.use("/api", apiRouter);
app.get("*name", (_, response) => {
	response.sendFile(path.join(__dirname, "../../frontend/dist/frontend/browser/index.html"));
});

// Handling of unknown endpoints
app.use((_, __, next) => {
	next(createHttpError(404, "Endpoint not found."));
});

// Error handling
app.use((error: unknown, _: Request, response: Response, __: NextFunction) => {
	const errorMessage = isHttpError(error) ? error.message : "An unknown error occured.";
	const errorStatus = isHttpError(error) ? error.status : 500;

	if (errorStatus >= 500) {
		logger.error(`Status ${errorStatus}: ${errorMessage}`);
		console.error(error);
	}
	response.status(errorStatus).json({ error: errorMessage });
});

export default app;
