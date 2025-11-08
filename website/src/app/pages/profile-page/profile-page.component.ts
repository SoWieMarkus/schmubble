import { Component, computed, inject, OnInit, signal } from "@angular/core";
import { BackendService } from "../../services/backend.service";
import { ActivatedRoute, Router } from "@angular/router";
import { Profile } from "../../models/profile";
import { Title } from "@angular/platform-browser";
import { MatSnackBar } from "@angular/material/snack-bar";
import { TranslateService } from "@ngx-translate/core";
import { MatProgressSpinner } from "@angular/material/progress-spinner";
import { DatePipe } from "@angular/common";
import { AuthenticationService } from "../../services/authentication.service";

@Component({
	selector: "app-profile-page",
	imports: [MatProgressSpinner, DatePipe],
	templateUrl: "./profile-page.component.html",
	styleUrl: "./profile-page.component.scss",
})
export class ProfilePage implements OnInit {

	private readonly backend = inject(BackendService);
	private readonly route = inject(ActivatedRoute);
	private readonly router = inject(Router);
	private readonly title = inject(Title);
	private readonly snackbar = inject(MatSnackBar);
	private readonly translate = inject(TranslateService);
	private readonly userID = signal<number | null>(null);

	protected readonly authentication = inject(AuthenticationService);

	protected readonly profile = signal<Profile | null>(null);
	protected readonly profileAvatar = computed(() => {
		const profile = this.profile();
		const avatar = profile ? profile.avatar : "default";
		return this.backend.avatar.get(avatar);
	});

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
				/*this.backend.user.profile(userID)
					.then((data) => {
						this.title.setTitle(`Schmubble: ${data.displayName}`);
						this.profile.set(data);
						console.log(data);
					})
					.catch((error) => {
						console.error("Failed to load profile details:", error);
						this.profile.set(null);
						const message = this.translate.instant("pages.profile.error.not_found");
						this.snackbar.open(message, "", { duration: 3000 });
						this.router.navigate(["/"]);
					});*/
			},
			error: (error) => {
				console.error("Error fetching route parameters:", error);
				this.router.navigate(["/"]);
			},
		});
	}
}
