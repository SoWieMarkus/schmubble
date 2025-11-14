import { Component, inject, model, signal } from "@angular/core";
import { Router, RouterLink } from "@angular/router";
import { TranslatePipe, TranslateService } from "@ngx-translate/core";
import { BackendService } from "../../../services/backend.service";
import { MatSnackBar } from "@angular/material/snack-bar";
import { AuthenticationService } from "../../../services/authentication.service";
import { FormsModule } from "@angular/forms";
import { MatButtonModule } from "@angular/material/button";
import { MatFormFieldModule } from "@angular/material/form-field";
import { MatInputModule } from "@angular/material/input";
import { MatIconModule } from "@angular/material/icon";

@Component({
	selector: "app-login-page",
	imports: [TranslatePipe, FormsModule, RouterLink, MatButtonModule, MatFormFieldModule, MatInputModule, MatIconModule],
	templateUrl: "./login-page.component.html",
	styleUrl: "./login-page.component.scss",
})
export class LoginPage {

	private readonly router = inject(Router);
	private readonly backend = inject(BackendService);
	private readonly snackbar = inject(MatSnackBar);
	private readonly authentication = inject(AuthenticationService);
	private readonly translate = inject(TranslateService);

	protected readonly username = model("");
	protected readonly password = model("");

	protected readonly passwordVisible = signal(false);
	protected readonly isLoggingIn = signal(false);

	protected login() {
		this.authentication.removeToken();
		const username = this.username().trim();
		const password = this.password().trim();

		if (!username) {
			const message = this.translate.instant("pages.login.error.username_required")
			this.snackbar.open(message, undefined, {
				duration: 3000,
			});
			return;
		}

		if (!password) {
			const message = this.translate.instant("pages.login.error.password_required")
			this.snackbar.open(message, undefined, {
				duration: 3000,
			});
			return;
		}

		this.isLoggingIn.set(true);
		this.backend.authentication
			.login(username, password)
			.then(({ token }) => {
				this.authentication.setToken(token);
				this.router.navigate(["/"]);
				this.isLoggingIn.set(false);
			})
			.catch((error) => {
				console.error("Login failed:", error);
				const message = this.translate.instant("server.error.placeholder")
				this.snackbar.open(message, undefined, {
					duration: 3000,
				});
				this.password.set("");
				this.isLoggingIn.set(false);
			});
	}

	protected togglePasswordVisibility() {
		this.passwordVisible.update((visible) => !visible);
	}
}
