import jwt from "jsonwebtoken";
import crypto from "node:crypto";
import { env } from ".";

export const createEmailVerificationToken = (): string => crypto.randomBytes(32).toString("hex");
export const createToken = (userId: string) => jwt.sign({ userId, dashboardAccess: false }, env.JWT_SECRET, { expiresIn: "30d" });
export const createAdminToken = (userId: string) => jwt.sign({ userId, dashboardAccess: true }, env.JWT_SECRET, { expiresIn: "30d" });

export const validateTokenPayload = (token: string) => jwt.verify(token, env.JWT_SECRET);