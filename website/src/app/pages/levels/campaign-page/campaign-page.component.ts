import { Component, inject, signal } from '@angular/core';
import { BackendService } from '../../../services/backend.service';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { MatSnackBar } from '@angular/material/snack-bar';
import { TranslatePipe, TranslateService } from '@ngx-translate/core';
import { AuthenticationService } from '../../../services/authentication.service';
import { LevelOverview } from '../../../models/level';
import { MatIcon } from "@angular/material/icon";
import { MatCard, MatCardHeader, MatCardContent } from "@angular/material/card";

@Component({
  selector: 'app-campaign-page',
  imports: [TranslatePipe, MatIcon, RouterLink, MatCard, MatCardHeader, MatCardContent],
  templateUrl: './campaign-page.component.html',
  styleUrl: './campaign-page.component.scss',
})
export class CampaignPage {

  protected readonly backend = inject(BackendService);
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  private readonly snackbar = inject(MatSnackBar);
  private readonly translate = inject(TranslateService);
  protected readonly language = signal<string | null>(null);

  protected readonly authentication = inject(AuthenticationService);
  protected readonly levels = signal<LevelOverview[]>([]);
  protected readonly loading = signal<boolean>(true);

  public ngOnInit(): void {
    this.route.params.subscribe({
      next: (params) => {
        this.loading.set(true);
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
          })
          .catch((error) => {
            this.levels.set([]);
            this.translate.get(error.message).subscribe((message) => {
              this.snackbar.open(message, "", { duration: 3000 });
            });
            this.router.navigate(["/"]);
          }).finally(() => {
            this.loading.set(false);
          });
      },
      error: (error) => {
        console.error("Error fetching route parameters:", error);
        this.router.navigate(["/"]);
        this.loading.set(false);
      },
    });
  }

  protected reachedBronze(level: LevelOverview): boolean {
    return level.bestScore !== null && level.bestScore >= level.bronzeScore;
  }

  protected reachedSilver(level: LevelOverview): boolean {
    return level.bestScore !== null && level.bestScore >= level.silverScore;
  }

  protected reachedGold(level: LevelOverview): boolean {
    return level.bestScore !== null && level.bestScore >= level.goldScore;
  }

  protected reachedChampion(level: LevelOverview): boolean {
    return level.bestScore !== null && level.bestScore >= level.championScore;
  }

}
