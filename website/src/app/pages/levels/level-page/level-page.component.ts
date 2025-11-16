import { Component, inject, signal } from '@angular/core';
import { BackendService } from '../../../services/backend.service';
import { ActivatedRoute, Router } from '@angular/router';
import { MatSnackBar } from '@angular/material/snack-bar';
import { TranslateService } from '@ngx-translate/core';
import { Level, LevelOverview } from '../../../models/level';
import { Board } from '../../../../board/board';
import { BoardComponent } from '../../../components/board/board.component';
import { Rack } from '../../../../board/rack';
import { RackComponent } from '../../../components/rack/rack.component';
import { MatButtonModule } from "@angular/material/button";
import { MatIcon } from "@angular/material/icon";

@Component({
  selector: 'app-level-page',
  imports: [BoardComponent, RackComponent, MatButtonModule, MatIcon],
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
  protected readonly rack = signal<Rack | null>(null);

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
        if (isNaN(levelNumber)) {
          this.router.navigate(["/"]);
          return;
        }
        this.levelNumber.set(levelNumber);
        this.backend.level.get(language, levelNumber)
          .then(level => this.load(level))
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

  protected load(level: Level): void {
    const board = Board.fromString(level.board);
    board.setTile(true, ...level.state);
    this.board.set(board);

    const rack = new Rack(level.rack);
    this.rack.set(rack);

    this.level.set(level);
  }

  protected returnTiles(): void {
    const board = this.board();
    const rack = this.rack();
    if (board === null || rack === null) {
      return;
    }
    const tiles = board.returnTiles();
    console.log(tiles);
    for (const tile of tiles) {
      rack.push(tile);
    }
  }
}
