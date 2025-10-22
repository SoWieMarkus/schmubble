import { Component, inject, signal } from "@angular/core";
import { BackendService } from "../../services/backend.service";
import { ActivatedRoute, Router } from "@angular/router";
import { Profile } from "../../models/profile";
import { Title } from "@angular/platform-browser";
import { MatSnackBar } from "@angular/material/snack-bar";
import { TranslateService } from "@ngx-translate/core";

@Component({
	selector: "app-profile-page",
	imports: [],
	templateUrl: "./profile-page.component.html",
	styleUrl: "./profile-page.component.scss",
})
export class ProfilePageComponent {

	private readonly backend = inject(BackendService);
	private readonly route = inject(ActivatedRoute);
	private readonly router = inject(Router);
	private readonly title = inject(Title);
	private readonly snackbar = inject(MatSnackBar);
	private readonly translate = inject(TranslateService);

	private readonly profile = signal<Profile | null>(null);
	private readonly userID = signal<number | null>(null);

	public ngOnInit(): void {
		this.route.params.subscribe({
			next: (params) => {
				window.scrollTo(0, 0);
				// biome-ignore lint/complexity/useLiteralKeys: Doesn't work here
				const userID = params["userID"];
				if (!userID) {
					this.router.navigate(["/"]);
					return;
				}
				this.userID.set(userID);
				this.backend.user.profile(userID)
					.then((data) => {
						this.title.setTitle(`Schmubble: ${data.displayName}`);
						this.profile.set(data);
					})
					.catch((error) => {
						console.error("Failed to load profile details:", error);
						this.profile.set(null);
						const message = this.translate.instant("pages.profile.error.not_found");
						this.snackbar.open(message, "", { duration: 3000 });
						this.router.navigate(["/"]);
					});
			},
			error: (error) => {
				console.error("Error fetching route parameters:", error);
				this.router.navigate(["/"]);
			},
		});
	}
}
