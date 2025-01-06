import { database } from "../database";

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