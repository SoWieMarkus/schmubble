import { Component, inject, signal } from '@angular/core';
import { BackendService } from '../../../services/backend.service';
import { ActivatedRoute, Router } from '@angular/router';
import { MatSnackBar } from '@angular/material/snack-bar';
import { TranslateService } from '@ngx-translate/core';
import { Level, LevelOverview } from '../../../models/level';
import { Board } from '../../../../board/board';
import { BoardCellComponent } from '../../../components/board-cell/board-cell.component';
import { BoardComponent } from '../../../components/board/board.component';

@Component({
  selector: 'app-level-page',
  imports: [BoardComponent],
  templateUrl: './level-page.component.html',
  styleUrl: './level-page.component.scss',
})
export class LevelPage {

  private readonly backend = inject(BackendService);
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  private readonly snackbar = inject(MatSnackBar);
  private readonly translate = inject(TranslateService);

  protected readonly language = signal<string | null>(null);
  protected readonly levelNumber = signal<number | null>(null);

  protected readonly level = signal<Level | null>(null);
  protected readonly loading = signal<boolean>(true);

  protected readonly board = signal<Board | null>(null);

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
        const levelNumber = Number(params["levelID"]);
        console.log(levelNumber);
        if (isNaN(levelNumber)) {
          this.router.navigate(["/"]);
          return;
        }
        this.levelNumber.set(levelNumber);
        console.log(levelNumber);
        this.backend.level.get(language, levelNumber)
          .then((data) => {
            this.level.set(data);
            this.board.set(Board.fromString(data.board));
          })
          .catch((error) => {
            this.level.set(null);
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

}
