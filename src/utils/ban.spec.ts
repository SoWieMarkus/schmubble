import { User } from "@prisma/client";
import { canBeBanned } from "./ban";
import { Roles } from "./role";


describe('canBeBanned', () => {
    const admin: User = { id: '1', role: Roles.ADMIN } as User;
    const moderator: User = { id: '2', role: Roles.MODERATOR } as User;
    const user: User = { id: '3', role: Roles.USER } as User;
    const anotherAdmin: User = { id: '4', role: Roles.ADMIN } as User;
    const anotherModerator: User = { id: '5', role: Roles.MODERATOR } as User;


    it('should return false if a staff member tries to ban themselves', async () => {
        expect(canBeBanned(admin, admin)).toBe(false);
    });

    it('should return false if an ADMIN tries to ban another ADMIN', async () => {

        expect(canBeBanned(admin, anotherAdmin)).toBe(false);
    });

    it('should return false if a MODERATOR tries to ban an ADMIN', async () => {
        expect(canBeBanned(moderator, admin)).toBe(false);
    });

    it('should return false if a MODERATOR tries to ban another MODERATOR', async () => {
        expect(canBeBanned(moderator, anotherModerator)).toBe(false);
    });

    it('should return false if a USER tries to ban anyone', async () => {
        expect(canBeBanned(user, admin)).toBe(false);
        expect(canBeBanned(user, moderator)).toBe(false);
        expect(canBeBanned(user, user)).toBe(false);
    });

    it('should return true if an ADMIN tries to ban a MODERATOR', async () => {
        expect(canBeBanned(admin, moderator)).toBe(true);
    });

    it('should return true if an ADMIN tries to ban a USER', async () => {
        expect(canBeBanned(admin, user)).toBe(true);
    });

    it('should return true if a MODERATOR tries to ban a USER', async () => {
        expect(canBeBanned(moderator, user)).toBe(true);
    });
});