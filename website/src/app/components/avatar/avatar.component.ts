import { NgClass } from '@angular/common';
import { Component, inject, input } from '@angular/core';
import { Router } from '@angular/router';
import { BackendService } from '../../services/backend.service';

@Component({
  selector: 'app-avatar',
  imports: [NgClass],
  templateUrl: './avatar.component.html',
  styleUrl: './avatar.component.scss',
})
export class AvatarComponent {

  private readonly backend = inject(BackendService);
  private readonly router = inject(Router);

  public readonly avatar = input<string>("default");
  public readonly showOnlineStatus = input<boolean>(false);
  public readonly isOnline = input<boolean>(false);
  public readonly redirectPath = input<string | null>(null);

  protected avatarUrl() {
    return this.backend.avatar.get(this.avatar())
  }

  protected redirect() {
    const path = this.redirectPath();
    if (path === null) {
      return
    }
    this.router.navigate([path]);
  }

}
