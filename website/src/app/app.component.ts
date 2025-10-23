import { Component, inject } from "@angular/core";
import { RouterOutlet } from "@angular/router";
import { TranslateService } from "@ngx-translate/core";
import { AuthenticationService } from "./services/authentication.service";

@Component({
	selector: "app-root",
	imports: [RouterOutlet],
	templateUrl: "./app.component.html",
	styleUrl: "./app.component.scss",
})
export class AppComponent {

	private readonly translate = inject(TranslateService);
	private readonly authentication = inject(AuthenticationService);

	constructor() {
		this.initializeLanguageService();
	}

	public ngOnInit(): void {
		if (this.authentication.isTokenExpired()) {
			this.authentication.removeToken();
			return;
		}
		this.authentication.initialize();
	}

	private initializeLanguageService() {
		this.translate.setFallbackLang("en");
		const cachedLanguage = localStorage.getItem("language");
		if (cachedLanguage) {
			this.translate.use(cachedLanguage);
			return;
		}
		const browserLanguage = this.translate.getBrowserLang();

		// Use browser language if available, otherwise default to English
		this.translate.use(browserLanguage?.match(/de|en|fr/) ? browserLanguage : "en");
	}
}
