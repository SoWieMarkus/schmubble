import { Injectable } from '@angular/core';

@Injectable({
    providedIn: 'root'
})
export class EventsService {

    public on(event: string, listener: (data: any) => void): void {
        // Implementation for adding event listeners
    }

}