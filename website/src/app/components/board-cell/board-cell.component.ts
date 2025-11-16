import { Component, computed, input, output } from '@angular/core';
import { Cell } from '../../../board/cell';
import { NgClass } from '@angular/common';
import { TranslatePipe } from '@ngx-translate/core';
import { TileComponent } from '../tile/tile.component';
import { Coordinate } from '../../../board/coordinate';

@Component({
  selector: 'app-board-cell',
  imports: [NgClass, TranslatePipe, TileComponent],
  templateUrl: './board-cell.component.html',
  styleUrl: './board-cell.component.scss',
})
export class BoardCellComponent {

  public readonly cell = input<Cell | null>(null);
  public readonly tileDragged = output<Coordinate>();

  public readonly effect = computed(() => {
    const cell = this.cell();
    if (cell === null) {
      return null;
    }
    return cell.effect;
  });

  public readonly tile = computed(() => {
    const cell = this.cell();
    if (cell === null) {
      return null;
    }
    return cell.tile;
  });


  public readonly cellClass = computed(() => {
    const cell = this.cell();
    if (cell === null) {
      return "border";
    }

    const effect = this.effect();
    if (effect === null) {
      return "empty";
    }

    return effect.type;
  });

  public readonly effectText = computed(() => {
    const cell = this.cell();
    if (cell === null) {
      return "";
    }

    const effect = this.effect();
    if (effect === null) {
      return "";
    }

    switch (effect.type) {
      case "start":
        return "board.cell.effect.start";
      case "double-character":
        return "board.cell.effect.double_character";
      case "triple-character":
        return "board.cell.effect.triple_character";
      case "double-word":
        return "board.cell.effect.double_word";
      case "triple-word":
        return "board.cell.effect.triple_word";
      default:
        return "board.cell.effect.empty";
    }
  });

  protected onDragStart(event: DragEvent) {
    const cell = this.cell();
    if (cell === null || cell.tile === null || cell.locked) {
      event.preventDefault();
      return;
    }
    event.dataTransfer?.setData("origin", "board");
    event.dataTransfer?.setData("board/coordinate", JSON.stringify(cell.coordinate));
    this.tileDragged.emit(cell.coordinate);
  }
}
