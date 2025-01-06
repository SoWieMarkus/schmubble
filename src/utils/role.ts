import { User } from "@prisma/client";
import { z } from "zod";

export const Roles = {
    USER: "USER",
    MODERATOR: "MODERATOR",
    ADMIN: "ADMIN",
}


export const RoleSchema = z.union([z.literal(Roles.USER), z.literal(Roles.MODERATOR), z.literal(Roles.ADMIN)]);

export type Role = z.infer<typeof RoleSchema>;

export const hasUserAllowedRole = (user: User, requiredRole: Role): boolean => {
    if (requiredRole === Roles.USER) {
        return true;
    }
    if (requiredRole === Roles.MODERATOR) {
        return user.role === Roles.MODERATOR || user.role === Roles.ADMIN;
    }
    if (requiredRole === Roles.ADMIN) {
        return user.role === Roles.ADMIN;
    }
    return false;
}