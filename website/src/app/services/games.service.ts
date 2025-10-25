import { inject, Injectable, signal } from "@angular/core";
import { GameWithCreator } from "../models/schmubble";
import { BackendService } from "./backend.service";

@Injectable({
    providedIn: "root",
})
export class GamesService {

    private readonly backend = inject(BackendService);

    public readonly invitations = signal<GameWithCreator[]>([]);
    public readonly runningGames = signal<GameWithCreator[]>([]);

    protected readonly pending: Map<number, boolean> = new Map();

    public async answer(gameID: number, accept: boolean) {
        const isPending = this.pending.get(gameID);
        if (isPending) {
            return;
        }
        const cache = [...this.invitations()]
        this.invitations.update(current => current.filter(invite => invite.id !== gameID));

        try {
            await this.backend.game.answerInvitation(gameID, accept);
        } catch (error) {
            console.error(error);
            this.invitations.set(cache);
        } finally {
            this.pending.delete(gameID);
        }
    }

    public async initialize() {
        return Promise.all([
            this.updateInvitations(),
            this.updateActiveGames()
        ]);
    }

    public async updateInvitations() {
        const invitations = await this.backend.game.invitations();
        this.invitations.set(invitations);
    }

    public async updateActiveGames() {
        const activeGames = await this.backend.game.runningGamesOfUser();
        console.log(activeGames)
        // this.runningGames.set(activeGames);
    }

    public reset() {
        this.invitations.set([]);
        this.runningGames.set([]);
    }

}