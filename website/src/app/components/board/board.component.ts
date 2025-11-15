import { Component, computed, input } from '@angular/core';
import { Board } from '../../../board/board';
import { BoardCellComponent } from "../board-cell/board-cell.component";

@Component({
  selector: 'app-board',
  imports: [BoardCellComponent],
  templateUrl: './board.component.html',
  styleUrl: './board.component.scss',
})
export class BoardComponent {

  public readonly board = input.required<Board>();
  public readonly amountRows = computed(() => `repeat(${this.board().amountRows}, 1fr)`);
  public readonly amountColumns = computed(() => `repeat(${this.board().amountColumns},1fr)`);

  public ngOnInit(): void {
    const size = this.board().amountColumns;
    console.log(size);
  }
}
