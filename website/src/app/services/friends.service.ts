import { Injectable, signal } from "@angular/core";
import { Profile } from "../models/profile";

@Injectable({
    providedIn: "root",
})
export class FriendsService {

    public readonly friends = signal<Profile[]>([]);

    public hasFriend(userID: number): boolean {
        return this.friends().some(friend => friend.userID === userID);
    }

}