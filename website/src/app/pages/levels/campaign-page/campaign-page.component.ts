import { Component, inject, signal } from '@angular/core';
import { BackendService } from '../../../services/backend.service';
import { ActivatedRoute, Router } from '@angular/router';
import { MatSnackBar } from '@angular/material/snack-bar';
import { TranslateService } from '@ngx-translate/core';
import { AuthenticationService } from '../../../services/authentication.service';
import { LevelOverview } from '../../../models/level';

@Component({
  selector: 'app-campaign-page',
  imports: [],
  templateUrl: './campaign-page.component.html',
  styleUrl: './campaign-page.component.scss',
})
export class CampaignPage {

  private readonly backend = inject(BackendService);
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  private readonly snackbar = inject(MatSnackBar);
  private readonly translate = inject(TranslateService);
  private readonly language = signal<string | null>(null);

  protected readonly authentication = inject(AuthenticationService);
  protected readonly levels = signal<LevelOverview[]>([]);

  public ngOnInit(): void {
    this.route.params.subscribe({
      next: (params) => {
        window.scrollTo(0, 0);
        // biome-ignore lint/complexity/useLiteralKeys: Doesn't work here
        const language = params["language"];
        if (!language) {
          this.router.navigate(["/"]);
          return;
        }
        this.language.set(language);
        console.log(language);
        this.backend.level.list(language)
          .then((data) => {
            this.levels.set(data);
            console.log(data);
          })
          .catch((error) => {
            this.levels.set([]);
            this.translate.get(error.message).subscribe((message) => {
              this.snackbar.open(message, "", { duration: 3000 });
            });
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
