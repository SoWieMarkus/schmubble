import { Component, inject, signal } from '@angular/core';
import { BackendService } from '../../../services/backend.service';
import { Bot } from '../../../models/bot';
import { TranslatePipe, TranslateService } from '@ngx-translate/core';
import { AvatarComponent } from "../../../components/avatar/avatar.component";
import { MatSnackBar } from '@angular/material/snack-bar';
import { Profile } from '../../../models/profile';
import { AuthenticationService } from '../../../services/authentication.service';
import { MatButtonModule } from '@angular/material/button';

interface SelectedPlayer {
  id: number;
  isBot: boolean;
  name: string;
  avatar: string;
  online?: boolean;
}

interface PlayerInvite {
  id: number;
  isBot: boolean;
}

const MIN_REQUIRED_PLAYERS = 1;
const MAX_ALLOWED_PLAYERS = 3;

@Component({
  selector: 'app-create-game-page',
  imports: [TranslatePipe, AvatarComponent, MatButtonModule],
  templateUrl: './create-game-page.component.html',
  styleUrl: './create-game-page.component.scss',
})
export class CreateGamePage {

  private readonly authentication = inject(AuthenticationService);
  private readonly backend = inject(BackendService);
  private readonly translate = inject(TranslateService);
  private readonly snackbar = inject(MatSnackBar);

  protected readonly bots = signal<Bot[]>([]);
  protected readonly players = signal<Profile[]>([]);

  protected readonly invitees = signal<SelectedPlayer[]>([]);

  public ngOnInit(): void {
    this.backend.bot.list()
      .then((data) => {
        this.bots.set(data);
      })
      .catch((error) => {
        console.error("Error fetching bots:", error);
      });
  }

  protected deselectInvitee(player: SelectedPlayer): void {
    const invitees = this.invitees();
    const index = invitees.findIndex(p => p.id === player.id && p.isBot === player.isBot);
    if (index !== -1) {
      invitees.splice(index, 1);
      this.invitees.set([...invitees]);
    }
  }

  protected selectBot(bot: Bot): void {
    const invitees = this.invitees();

    // Delect bot if already selected
    const index = invitees.findIndex(player => player.id === bot.id && player.isBot);
    if (index !== -1) {
      invitees.splice(index, 1);
      this.invitees.set([...invitees]);
      return;
    }

    // Add bot to selected players
    this.invitees.update(players => [...players, {
      id: bot.id,
      isBot: true,
      name: bot.name,
      avatar: bot.avatar,
    }]);
  }

  protected create(): void {
    const invitees = this.invitees();
    if (invitees.length < MIN_REQUIRED_PLAYERS) {
      const message = this.translate.instant("pages.create-game.sections.invitees.none");
      this.snackbar.open(message, undefined, { duration: 3000 });
      return;
    }

    if (invitees.length > MAX_ALLOWED_PLAYERS) {
      const message = this.translate.instant("pages.create-game.sections.invitees.too_many", { max: MAX_ALLOWED_PLAYERS });
      this.snackbar.open(message, undefined, { duration: 3000 });
      return;
    }

    // Players to invite
    const invites: PlayerInvite[] = invitees.map(player => ({
      id: player.id,
      isBot: player.isBot,
    }));

    // TODO: Set loading
  }

  protected filterPlayers(event: Event): void {
    const input = event.target as HTMLInputElement;
    const filter = input.value.toLowerCase();
    if (filter.length < 3) {
      this.players.set([]);
      return;
    }

    this.backend.profile.list(filter).then((data) => {
      const userID = this.authentication.userID();
      if (userID) {
        // Exclude yourself from the list
        data = data.filter(profile => profile.userID !== userID);
      }
      this.players.set(data);
    }).catch((error) => {
      console.error("Error fetching players:", error);
    });
  }

  protected selectPlayer(player: Profile): void {
    const invitees = this.invitees();

    // Delect player if already selected
    const index = invitees.findIndex(p => p.id === player.userID && !p.isBot);
    if (index !== -1) {
      invitees.splice(index, 1);
      this.invitees.set([...invitees]);
      return;
    }

    // Add player to selected players
    this.invitees.update(players => [...players, {
      id: player.userID,
      isBot: false,
      name: player.displayName,
      avatar: player.avatar,
      online: player.online,
    }]);
  }
}
