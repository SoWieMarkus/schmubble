import { HttpClient } from "@angular/common/http";
import { Injectable, inject } from "@angular/core";
import type { Observable } from "rxjs";
import z from "zod";
import { environment } from "../../environments/environment";
import { TokenSchema } from "../models/authentication";
import { BotSchema } from "../models/bot";
import { ProfileSchema, ProfileWithStatisticsSchema } from "../models/profile";
import { LevelOverviewSchema, LevelSchema } from "../models/level";

const BACKEND_URL = environment.backend;

const BackendErrorSchema = z.object({
	error: z.string(),
	code: z.string(),
	status: z.number().int(),
});

@Injectable({
	providedIn: "root",
})
export class BackendService {
	private readonly http = inject(HttpClient);

	private handleResponse<T>(observable: Observable<T>, responseModel?: z.Schema<T>): Promise<T> {
		return new Promise((resolve, reject) => {
			observable.subscribe({
				next: (response) => {
					if (!responseModel) {
						resolve(response);
						return;
					}
					const { success, data, error } = responseModel.safeParse(response);
					if (!success) {
						console.error(z.prettifyError(error));
						reject(new Error("server.error.unexpected"));
						return;
					}
					resolve(data);
				},
				error: (error) => {
					console.error(error.error)
					const { success, data } = BackendErrorSchema.safeParse(error.error);
					if (success) {
						reject(new Error(data.code));
						return;
					}
					reject(new Error("server.error.unexpected"));
				},
			});
		});
	}

	private get<T>(url: string, responseModel?: z.Schema<T>): Promise<T> {
		return this.handleResponse(this.http.get<T>(`${BACKEND_URL}/${url}`), responseModel);
	}

	private post<T>(url: string, body: unknown, responseModel?: z.Schema<T>): Promise<T> {
		return this.handleResponse(this.http.post<T>(`${BACKEND_URL}/${url}`, body), responseModel);
	}

	private delete<T>(url: string, responseModel?: z.Schema<T>): Promise<T> {
		return this.handleResponse(this.http.delete<T>(`${BACKEND_URL}/${url}`), responseModel);
	}

	public get authentication() {
		return {
			register: (username: string, password: string) => this.post("authentication/register", { username, password }, TokenSchema),
			login: (username: string, password: string) => this.post("authentication/login", { username, password }, TokenSchema),
		};
	}

	public get avatar() {
		return {
			get: (avatar: string) => `${BACKEND_URL}/avatar/${avatar}`,
		};
	}

	public get bot() {
		return {
			get: (botID: number) => this.get(`bot/${botID}`, BotSchema),
			list: () => this.get("bot", BotSchema.array()),
		}
	}

	public get profile() {
		return {
			get: (userID: number) => this.get(`profile/${userID}`, ProfileWithStatisticsSchema),
			list: (displayName: string) => this.get(`profile?name=${encodeURIComponent(displayName)}`, ProfileSchema.array()),
		}
	}

	public get level() {
		return {
			list: (language: string) => this.get(`level/${language}`, LevelOverviewSchema.array()),
			get: (language: string, levelNumber: number) => this.get(`level/${language}/${levelNumber}`, LevelSchema),
		}
	}

	public get language() {
		return {
			getFlag: (languageCode: string) => `${BACKEND_URL}/language/flag/${languageCode}`,
		}
	}
}
