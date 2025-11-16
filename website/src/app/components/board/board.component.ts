import { Component, computed, input, output, signal } from '@angular/core';
import { Board } from '../../../board/board';
import { BoardCellComponent } from "../board-cell/board-cell.component";
import { Cell } from '../../../board/cell';
import { Coordinate, CoordinateSchema } from '../../../board/coordinate';
import z from 'zod';
import { Rack } from '../../../board/rack';

@Component({
  selector: 'app-board',
  imports: [BoardCellComponent],
  templateUrl: './board.component.html',
  styleUrl: './board.component.scss',
})
export class BoardComponent {

  public readonly board = input.required<Board>();
  public readonly rack = input.required<Rack>();
  public readonly amountRows = computed(() => `repeat(${this.board().amountRows}, 1fr)`);
  public readonly amountColumns = computed(() => `repeat(${this.board().amountColumns},1fr)`);

  protected onDrop(event: DragEvent, cell: Cell | null): void {
    event.preventDefault();

    if (cell === null || cell.tile !== null || cell.locked) {
      return;
    }

    // Check the origin of the tile.
    // Can be the rack or another cell of the board.
    const origin = event.dataTransfer?.getData("origin");

    switch (origin) {
      case "rack": {
        const data = event.dataTransfer?.getData("rack/index");
        if (!data) {
          return;
        }
        const { success, data: index, error } = z.coerce.number().min(0).int().safeParse(data);
        if (!success) {
          console.error(z.prettifyError(error));
          return;
        }

        const tile = this.rack().pop(index);
        if (!tile) {
          return;
        }
        this.board().setTile(false, { coordinate: cell.coordinate, tile: tile });
        return;

      }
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

        const to: Coordinate = cell.coordinate;

        if (from.row === to.row && from.column === to.column) {
          return;
        }

        const fromTile = this.board().getTile(from);
        if (!fromTile) {
          return;
        }
        const targetTile = this.board().getTile(to);
        if (targetTile) {
          return;
        }

        // Move the tile
        this.board().removeTile(from);
        this.board().setTile(false, { coordinate: to, tile: fromTile });
        return;
      }
      default:
        console.log("Unknown drag origin");
        return;
    }
  }

  protected onDragOver(event: DragEvent): void {
    event.preventDefault();
  }

  protected onDragEnter(event: DragEvent): void {
    event.preventDefault();
  }
}
