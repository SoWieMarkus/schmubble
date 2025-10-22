import { Component, inject } from "@angular/core";
import { RouterOutlet } from "@angular/router";
import { TranslateService } from "@ngx-translate/core";

@Component({
	selector: "app-root",
	imports: [RouterOutlet],
	templateUrl: "./app.component.html",
	styleUrl: "./app.component.scss",
})
export class AppComponent {

	private readonly translate = inject(TranslateService);

	constructor() {
		this.initializeLanguageService();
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
