import { User } from "@prisma/client";
import { database } from "../database";
import { Roles } from "./role";

export const isUserBanned = async (userId: string) => {
    const bans = await database.ban.findMany({
        where: {
            userId,
            expires: {
                gt: new Date(),
            },
        },
        orderBy: {
            expires: 'desc',
        },
    });
    if (bans.length === 0) return null;
    return bans[0];
}

export const canBeBanned = (staff: User, userToBan: User) => {
    if (staff.id === userToBan.id) return false;
    if (staff.role === Roles.ADMIN && userToBan.role === Roles.ADMIN) return false;
    if (staff.role === Roles.MODERATOR && userToBan.role === Roles.ADMIN) return false;
    if (staff.role === Roles.MODERATOR && userToBan.role === Roles.MODERATOR) return false;
    if (staff.role === Roles.USER) return false;
    return true;
}