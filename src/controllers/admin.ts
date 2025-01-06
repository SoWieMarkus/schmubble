import { RequestHandler } from "express";
import { Validation } from "../utils";
import { z } from "zod";
import { database } from "../database";
import createHttpError from "http-errors";
import bcrypt from "bcryptjs";
import { Roles, RoleSchema } from "../utils/role";

export const changeUserRole: RequestHandler = async (request, response) => {

    const ChangeUserRoleSchema = z.object({
        password: z.string(),
        role: RoleSchema,
        userId: z.string()
    });

    const id = Validation.validateRequiresAuthentication(request);
    const adminUser = await database.user.findFirst({
        where: {
            id,
            role: Roles.ADMIN
        }
    });
    if (adminUser === null) {
        throw createHttpError(400, "You do not have permission to change admin status.");
    }

    if (adminUser.id === id) {
        throw createHttpError(400, "You cannot change your own admin status.");
    }

    const { password, role, userId } = ChangeUserRoleSchema.parse(request.body);
    const passwordCorrect = await bcrypt.compare(password, adminUser.password);
    if (!passwordCorrect) {
        throw createHttpError(400, "Password is incorrect.");
    }

    const user = await database.user.update({
        where: { id: userId },
        data: {
            role
        }
    });
    response.status(200).json({ role: user.role });
}

