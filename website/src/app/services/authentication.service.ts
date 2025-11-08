import { Injectable, inject, signal } from "@angular/core";
import { Router } from "@angular/router";
import { GamesService } from "./games.service";
import { z } from "zod";
import { WebsocketService } from "./websocket.service";

@Injectable({
	providedIn: "root",
})
export class AuthenticationService {
	private readonly gamesService = inject(GamesService);
	private readonly websocketService = inject(WebsocketService);

	private readonly passwordSchema = z
		.string()
		.min(8, "authentication.error.password_weak_length")
		.regex(/[A-Z]/, "authentication.error.password_weak_upper")
		.regex(/[a-z]/, "authentication.error.password_weak_lower")
		.regex(/[0-9]/, "authentication.error.password_weak_number")
		.regex(/[\W_]/, "authentication.error.password_weak_special");

	public validatePassword(password: string): string | null {
		const result = this.passwordSchema.safeParse(password);
		if (!result.success) {
			return result.error.issues[0].message;
		}
		return null;
	}

	public readonly isFetchingData = signal(false);
	public readonly userID = signal<number | null>(null);

	public getToken(): string | null {
		return localStorage.getItem("token");
	}

	public async setToken(token: string) {
		localStorage.setItem("token", token);
		await this.initialize();
	}

	public getUserIDFromToken() {
		const token = this.getToken();
		if (token === null) {
			return null;
		}
		const payload = JSON.parse(atob(token.split(".")[1]));
		return payload.sub ? parseInt(payload.sub) : null;
	}

	public async initialize() {
		const token = this.getToken()
		if (token === null) {
			return
		}

		const userID = this.getUserIDFromToken();
		this.userID.set(userID);

		this.websocketService.connect(token);

		this.isFetchingData.set(true);
		await Promise.all([
			this.gamesService.initialize()
		]);
		this.isFetchingData.set(false);
	}

	public removeToken(): void {
		localStorage.removeItem("token");
		this.userID.set(null);
		this.gamesService.reset();
		this.websocketService.disconnect();
	}

	public isTokenExpired(): boolean {
		const token = this.getToken();
		if (!token) {
			return true;
		}

		const expiry = this.getTokenExpiry(token);
		return expiry ? expiry < Date.now() / 1000 : false;
	}

	private getTokenExpiry(token: string): number | null {
		try {
			const decodedToken = JSON.parse(atob(token.split(".")[1]));
			return decodedToken.exp ?? null;
		} catch (e) {
			console.error(e);
			return null;
		}
	}

	public isLoggedIn(): boolean {
		const token = this.getToken();
		return token !== null && !this.isTokenExpired();
	}
}
