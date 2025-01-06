import { User } from "@prisma/client";
import { hasUserAllowedRole, Roles } from "./role";

describe("isAllowed", () => {
    const user: User = { role: Roles.USER } as User;
    const moderator: User = { role: Roles.MODERATOR } as User;
    const admin: User = { role: Roles.ADMIN } as User;

    it("should allow USER role for any user", () => {
        expect(hasUserAllowedRole(user, Roles.USER)).toBe(true);
        expect(hasUserAllowedRole(moderator, Roles.USER)).toBe(true);
        expect(hasUserAllowedRole(admin, Roles.USER)).toBe(true);
    });

    it("should allow MODERATOR role for MODERATOR and ADMIN users", () => {
        expect(hasUserAllowedRole(user, Roles.MODERATOR)).toBe(false);
        expect(hasUserAllowedRole(moderator, Roles.MODERATOR)).toBe(true);
        expect(hasUserAllowedRole(admin, Roles.MODERATOR)).toBe(true);
    });

    it("should allow ADMIN role for ADMIN users only", () => {
        expect(hasUserAllowedRole(user, Roles.ADMIN)).toBe(false);
        expect(hasUserAllowedRole(moderator, Roles.ADMIN)).toBe(false);
        expect(hasUserAllowedRole(admin, Roles.ADMIN)).toBe(true);
    });
});