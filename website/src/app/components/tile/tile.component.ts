import { Component, computed, inject, input } from '@angular/core';
import { Tile } from '../../../board/tile';
import { NgClass } from '@angular/common';
import { BackendService } from '../../services/backend.service';

@Component({
  selector: 'app-tile',
  imports: [NgClass],
  templateUrl: './tile.component.html',
  styleUrl: './tile.component.scss',
})
export class TileComponent {

  public readonly tile = input.required<Tile>();
  public readonly hasCornerTopLeft = input<boolean>(false);
  public readonly hasCornerTopRight = input<boolean>(false);
  public readonly hasCornerBottomLeft = input<boolean>(false);
  public readonly hasCornerBottomRight = input<boolean>(false);
  public readonly showScore = input<boolean>(true);
  public readonly skin = input<string | undefined>(undefined);

  protected readonly backend = inject(BackendService);

}
