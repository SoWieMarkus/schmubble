import { Component, input } from '@angular/core';
import { Rack } from '../../../board/rack';
import { TileComponent } from '../tile/tile.component';
import { Board } from '../../../board/board';
import { Coordinate, CoordinateSchema } from '../../../board/coordinate';
import z from 'zod';

@Component({
  selector: 'app-rack',
  imports: [TileComponent],
  templateUrl: './rack.component.html',
  styleUrl: './rack.component.scss',
})
export class RackComponent {

  public readonly board = input.required<Board>();
  public readonly rack = input.required<Rack>();

  protected onDragStart(event: DragEvent, index: number) {
    console.log(this.rack());
    const tile = this.rack().getTileAtIndex(index);
    if (tile === null) {
      return;
    }
    event.dataTransfer?.setData("origin", "rack");
    event.dataTransfer?.setData("rack/index", index.toString());
  }

  protected onDragOver(event: DragEvent): void {
    event.preventDefault();
  }

  protected onDragEnter(event: DragEvent): void {
    event.preventDefault();
  }

  protected onDrop(event: DragEvent): void {
    event.preventDefault();

    // Check the origin of the tile.
    // Can be the board.
    const origin = event.dataTransfer?.getData("origin");
    switch (origin) {
      case "board": {
        const data = event.dataTransfer?.getData("board/coordinate");
        if (!data) {
          return;
        }
        const payload: Coordinate = JSON.parse(data);
        const { success, data: from, error } = CoordinateSchema.safeParse(payload);
        if (!success) {
          console.error(z.prettifyError(error));
          return;
        }

        const tile = this.board().get(from.row, from.column)?.tile;
        if (!tile) {
          return;
        }
        this.board().removeTile(from);
        this.rack().push(tile);
        return;
      }
    }
  }
}
