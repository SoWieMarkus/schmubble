import { Component, computed, input } from '@angular/core';
import { Cell } from '../../../board/cell';
import { NgClass } from '@angular/common';
import { TranslatePipe } from '@ngx-translate/core';

@Component({
  selector: 'app-board-cell',
  imports: [NgClass, TranslatePipe],
  templateUrl: './board-cell.component.html',
  styleUrl: './board-cell.component.scss',
})
export class BoardCellComponent {

  public readonly cell = input<Cell | null>(null);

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
        return 'board.cell.effect.double_character';
      case "triple-character":
        return 'board.cell.effect.triple_character';
      case "double-word":
        return 'board.cell.effect.double_word';
      case "triple-word":
        return 'board.cell.effect.triple_word';
      default:
        return 'board.cell.effect.empty';
    }
  });
}
