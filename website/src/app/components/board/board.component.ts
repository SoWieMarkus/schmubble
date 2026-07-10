import { Component, computed, ElementRef, input, output, signal, viewChild } from '@angular/core';
import { Board } from '../../../board/board';
import { BoardCellComponent } from "../board-cell/board-cell.component";
import { Cell } from '../../../board/cell';
import { Coordinate, CoordinateSchema } from '../../../board/coordinate';
import z from 'zod';
import { Rack } from '../../../board/rack';

const LEFT_MOUSE_BUTTON_INDEX = 0;
const ZOOMED_IN = 1.5;
const NORMAL_ZOOM = 1;

const TOUCH_SINGLE_FINGER = 1;
const TOUCH_DOUBLE_FINGER = 2;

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

  private readonly container = viewChild<ElementRef<HTMLDivElement>>('container');
  private readonly zoom = signal(NORMAL_ZOOM);
  private readonly translateX = signal(0);
  private readonly translateY = signal(0);

  private readonly isMousePanning = signal(false);
  private mouseStartX = 0;
  private mouseStartY = 0;
  private mouseInitialTranslateX = 0;
  private mouseInitialTranslateY = 0;

  public readonly transform = computed(() => {
    const z = this.zoom();
    const x = this.translateX();
    const y = this.translateY();
    return `translate(${x}px, ${y}px) scale(${z})`;
  });

  public readonly cursor = computed(() => {
    return this.isMousePanning() ? 'grabbing' : 'default';
  })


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
        // If the tile comes from the rack remove it from the rack and place it on the board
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
        // If the tiles comes from another cell on the board
        // remove it from the original cell and place it in the new one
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

  protected onWheel(event: WheelEvent): void {
    event.preventDefault();

    // Get mouse position relative to the board container
    const container = this.container();
    if (container === undefined) {
      console.warn("Container element is not initialized");
      return;
    }

    const rect = container.nativeElement.getBoundingClientRect();

    const mouseX = event.clientX - rect.left;
    const mouseY = event.clientY - rect.top;

    const currentZoom = this.zoom();
    const newZoom = event.deltaY < 0 ? ZOOMED_IN : NORMAL_ZOOM;

    if (newZoom === currentZoom) return;

    if (newZoom === NORMAL_ZOOM) {
      this.resetZoom();
      return;
    }

    const delta = ZOOMED_IN - NORMAL_ZOOM;
    const dx = (mouseX - rect.width / 2) * delta;
    const dy = (mouseY - rect.height / 2) * delta;

    this.translateX.update(x => x - dx);
    this.translateY.update(y => y - dy);
    this.zoom.set(ZOOMED_IN);
  }

  protected resetZoom(): void {
    this.translateX.set(0);
    this.translateY.set(0);
    this.zoom.set(NORMAL_ZOOM);
  }

  protected onMouseDown(event: MouseEvent): void {
    if (event.button !== LEFT_MOUSE_BUTTON_INDEX) return;
    this.initializePan(event.clientX, event.clientY, event.target);
  }

  protected onTouchStart(event: TouchEvent): void {
    // TODO: Add multi-touch support for pinch to zoom
    switch (event.touches.length) {
      case TOUCH_SINGLE_FINGER:
        const touch = event.touches[0];
        this.initializePan(touch.clientX, touch.clientY, touch.target);
        break;
      default:
        return;
    }
  }

  protected initializePan(clientX: number, clientY: number, target: EventTarget | null): void {
    const isDraggable = this.isDraggableTile(target);
    // Check if we are touching a draggable tile. If not we can pan the board, but only if we are in zoom state.
    if (isDraggable || this.zoom() === NORMAL_ZOOM) return;

    this.isMousePanning.set(true);
    this.mouseStartX = clientX;
    this.mouseStartY = clientY;
    this.mouseInitialTranslateX = this.translateX();
    this.mouseInitialTranslateY = this.translateY();
  }

  protected onMouseMove(event: MouseEvent): void {
    this.pan(event.clientX, event.clientY);
  }

  protected onTouchMove(event: TouchEvent): void {
    // TODO: Add multi-touch support for pinch to zoom
    switch (event.touches.length) {
      case TOUCH_SINGLE_FINGER:
        const touch = event.touches[0];
        this.pan(touch.clientX, touch.clientY);
        break;
      default:
        return;
    }
  }

  protected pan(clientX: number, clientY: number): void {
    if (!this.isMousePanning()) return;

    const deltaX = clientX - this.mouseStartX;
    const deltaY = clientY - this.mouseStartY;

    this.translateX.set(this.mouseInitialTranslateX + deltaX);
    this.translateY.set(this.mouseInitialTranslateY + deltaY);
  }

  protected onTouchEnd(): void {
    if (!this.isMousePanning()) return;
    this.isMousePanning.set(false);
  }

  protected onMouseUp(): void {
    if (!this.isMousePanning()) return;
    this.isMousePanning.set(false);
  }

  protected onMouseLeave(): void {
    if (!this.isMousePanning()) return;
    this.isMousePanning.set(false);
  }

  private isDraggableTile(target: EventTarget | null): boolean {
    if (!target) return false;

    let element = target as HTMLElement;

    while (element && element !== this.container()?.nativeElement) {
      if (element.hasAttribute('draggable') && element.getAttribute('draggable') === 'true') {
        return true;
      }
      element = element.parentElement as HTMLElement;
    }

    return false;
  }
}
