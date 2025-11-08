import { Injectable } from '@angular/core';
import { environment } from '../../environments/environment';

@Injectable({
    providedIn: 'root'
})
export class WebsocketService {

    private socket?: WebSocket;

    public connect(token: string): void {
        if (this.socket !== undefined) {
            this.disconnect();
        }
        this.socket = new WebSocket(`${environment.websocket}?token=${token}`);

        this.socket.onopen = () => {
            console.log('WebSocket connection established');
        };

        this.socket.onmessage = (event) => {
            console.log('Message received:', event.data);
        };

        this.socket.onclose = () => {
            console.log('WebSocket connection closed');
        };

        this.socket.onerror = (error) => {
            console.error('WebSocket error:', error);
        };
    }

    public disconnect(): void {
        if (this.socket === undefined) return;
        this.socket.close();
        this.socket = undefined;
    }

    public send(data: any): void {
        if (this.socket === undefined) return;
        this.socket.send(JSON.stringify(data));
    }
}