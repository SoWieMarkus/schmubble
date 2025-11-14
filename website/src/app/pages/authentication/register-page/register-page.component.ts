import { Component, inject, model, signal } from "@angular/core";
import { TranslatePipe, TranslateService } from "@ngx-translate/core";
import { FormsModule } from "@angular/forms";
import { Router, RouterLink } from "@angular/router";
import { MatButtonModule } from "@angular/material/button";
import { MatFormFieldModule } from "@angular/material/form-field";
import { MatInputModule } from "@angular/material/input";
import { MatIconModule } from "@angular/material/icon"
import { BackendService } from "../../../services/backend.service";
import { MatSnackBar } from "@angular/material/snack-bar";
import { AuthenticationService } from "../../../services/authentication.service";

@Component({
	selector: "app-register-page",
	imports: [TranslatePipe, FormsModule, RouterLink, MatButtonModule, MatFormFieldModule, MatInputModule, MatIconModule],
	templateUrl: "./register-page.component.html",
	styleUrl: "./register-page.component.scss",
})
export class RegisterPage {

	private readonly router = inject(Router);
	private readonly backend = inject(BackendService);
	private readonly snackbar = inject(MatSnackBar);
	private readonly authenticationService = inject(AuthenticationService);

	protected readonly username = model("");
	protected readonly password = model("");
	protected readonly passwordConfirm = model("");

	protected readonly isLoggingIn = signal(false);
	protected readonly passwordVisible = signal(false);

	protected readonly translate = inject(TranslateService);

	protected register() {
		const username = this.username().trim();
		const password = this.password().trim();
		const passwordConfirm = this.passwordConfirm().trim();

		if (!username) {
			const message = this.translate.instant("pages.register.error.username_required");
			this.snackbar.open(message, undefined, {
				duration: 3000,
			});
			return;
		}

		if (!password) {
			const message = this.translate.instant("pages.register.error.password_required");
			this.snackbar.open(message, undefined, {
				duration: 3000,
			});
			return;
		}

		const passwordError = this.authenticationService.validatePassword(password);
		if (passwordError) {
			const message = this.translate.instant(passwordError);
			this.snackbar.open(message, undefined, { duration: 3000 });
			return;
		}

		if (passwordConfirm !== password) {
			const message = this.translate.instant("pages.register.error.password_mismatch");
			this.snackbar.open(message, undefined, { duration: 3000 });
			return;
		}

		this.isLoggingIn.set(true);
		this.backend.authentication
			.register(username, password)
			.then(({ token }) => {
				this.authenticationService.setToken(token);
				this.router.navigate(["/"]);
				this.isLoggingIn.set(false);
			})
			.catch((error) => {
				console.error("Register failed:", error);
				const message = this.translate.instant("server.error.placeholder");
				this.snackbar.open(message, undefined, {
					duration: 3000,
				});
				this.passwordConfirm.set("");
				this.isLoggingIn.set(false);
			});
	}

	protected togglePasswordVisibility() {
		this.passwordVisible.update((visible) => !visible);
	}

}
