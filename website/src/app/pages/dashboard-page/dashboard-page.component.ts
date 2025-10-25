import { Component, inject } from '@angular/core';
import { GamesService } from '../../services/games.service';
import { TranslatePipe } from '@ngx-translate/core';
import { BackendService } from '../../services/backend.service';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

@Component({
  selector: 'app-dashboard-page',
  imports: [TranslatePipe, MatButtonModule, MatIconModule],
  templateUrl: './dashboard-page.component.html',
  styleUrl: './dashboard-page.component.scss'
})
export class DashboardPage {

  protected readonly backend = inject(BackendService);
  protected readonly games = inject(GamesService);

}
