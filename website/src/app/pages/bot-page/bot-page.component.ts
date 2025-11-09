import { Component, computed, inject, signal } from '@angular/core';
import { BackendService } from '../../services/backend.service';
import { ActivatedRoute, Router } from '@angular/router';
import { Title } from '@angular/platform-browser';
import { MatSnackBar } from '@angular/material/snack-bar';
import { TranslateService } from '@ngx-translate/core';
import { AuthenticationService } from '../../services/authentication.service';
import { Bot } from '../../models/bot';

@Component({
  selector: 'app-bot-page',
  imports: [],
  templateUrl: './bot-page.component.html',
  styleUrl: './bot-page.component.scss',
})
export class BotPage {

  private readonly backend = inject(BackendService);
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  private readonly title = inject(Title);
  private readonly snackbar = inject(MatSnackBar);
  private readonly translate = inject(TranslateService);
  private readonly botID = signal<number | null>(null);

  protected readonly authentication = inject(AuthenticationService);

  protected readonly bot = signal<Bot | null>(null);
  protected readonly botAvatar = computed(() => {
    const bot = this.bot();
    const avatar = bot ? bot.avatar : "default";
    return this.backend.avatar.get(avatar);
  });

  public ngOnInit(): void {
    this.route.params.subscribe({
      next: (params) => {
        window.scrollTo(0, 0);
        // biome-ignore lint/complexity/useLiteralKeys: Doesn't work here
        const botID = params["botID"];
        if (!botID) {
          this.router.navigate(["/"]);
          return;
        }
        this.botID.set(botID);
        this.backend.bot.get(botID)
          .then((data) => {
            this.title.setTitle(`Schmubble: ${data.name}`);
            this.bot.set(data);
            console.log(data);
          })
          .catch((error) => {
            this.bot.set(null);
            this.translate.get(error.message).subscribe((message) => {
              this.snackbar.open(message, "", { duration: 3000 });
              this.router.navigate(["/"]);
            });
          });
      },
      error: (error) => {
        console.error("Error fetching route parameters:", error);
        this.router.navigate(["/"]);
      },
    });
  }

}
