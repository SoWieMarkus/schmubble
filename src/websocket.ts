import { Socket } from "socket.io";
import { database } from "./database";

class WebSocketService {

    private readonly users: Map<string, Socket[]> = new Map();

    public async addClient(userId: string, socket: Socket) {
        await database.player.update({
            where: { id: userId },
            data: {
                online: true
            }
        });


        socket.on("message", (message) => {
            console.log(`Received message: ${message}`);
            // Handle messages
        });

        socket.on("disconnect", async () => {
            console.log("Client disconnected");
            const sockets = this.users.get(userId)?.filter((s) => s !== socket) ?? [];
            this.users.set(userId, sockets);
            if (sockets.length > 0) return;
            await database.player.update({
                where: { id: userId },
                data: {
                    online: false
                }
            });
        });

        socket.emit("welcome", "Welcome to the WebSocket server!");
        this.users.set(userId, [...(this.users.get(userId) ?? []), socket]);
    }

    public send(userId: string) {
        const sockets = this.users.get(userId);
        if (sockets === undefined) return;
        sockets.forEach((socket) => {
            socket.emit("message", "Hello from the server!");
        });
    }


}

export default new WebSocketService();