import { env } from "../src/utils";
import { PrismaClient } from "@prisma/client";
import bcrypt from "bcryptjs";

const prisma = new PrismaClient();

const main = async () => {
    const user = await prisma.user.findUnique({
        where: {
            email: env.ADMIN_EMAIL
        }
    });
    if (user !== null) {
        return;
    }

    const hashedPassword = await bcrypt.hash(env.ADMIN_PASSWORD, 10);
    await prisma.user.create({
        data: {
            email: env.ADMIN_EMAIL,
            username: env.ADMIN_USERNAME,
            password: hashedPassword,
            player: {
                create: {
                    displayName: env.ADMIN_USERNAME,
                    statistics: {
                        create: {}
                    }
                }
            },
            verificationToken: "",
            verified: true,
            role: "ADMIN",
        }
    })
}

main()
    .then(async _ => await prisma.$disconnect())
    .catch(async error => {
        await prisma.$disconnect();
        process.exit();
    })