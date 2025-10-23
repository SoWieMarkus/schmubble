import { inject, Injectable, signal } from "@angular/core";
import { GameWithCreator } from "../models/game";
import { BackendService } from "./backend.service";

@Injectable({
    providedIn: "root",
})
export class GamesService {

    private readonly backend = inject(BackendService);

    public readonly invitations = signal<GameWithCreator[]>([]);

    public async initialize() {
        return Promise.all([
            this.updateInvitations()
        ]);
    }

    public async updateInvitations() {
        const invitations = await this.backend.game.invitations();
        this.invitations.set(invitations);
    }

    public reset() {
        this.invitations.set([])
    }

}