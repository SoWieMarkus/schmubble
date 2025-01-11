import { PrismaClient } from "@prisma/client";
import { DEFAULT_SCRABBLE_BOARD } from "@sowiemarkus/scrabble-solver";
import bcrypt from "bcryptjs";
import { env, Roles } from "../src/utils";

const prisma = new PrismaClient();

const initAdmin = async () => {
    const user = await prisma.user.findUnique({
        where: {
            email: env.ADMIN_EMAIL
        }
    });

    if (user !== null) return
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
            role: Roles.ADMIN,
        }
    })
}

const initProfilePictures = async () => {
    const profilePictures = [{
        name: "chester",
        isPublic: true,
        fileName: "chester.jpg"
    }];

    for (const { name, isPublic, fileName } of profilePictures) {
        await prisma.profilePicture.upsert({
            where: { name },
            update: { isPublic, fileName },
            create: { name, isPublic, fileName }
        })
    }
}


const initBoards = async () => {
    const boards = await prisma.board.findMany();
    if (boards.length !== 0) return;

    await prisma.board.createMany({
        data: [
            {
                name: "Standard",
                board: DEFAULT_SCRABBLE_BOARD
            }
        ]
    })
}

const initBots = async () => {
    const bots = [
        {
            displayName: "Chester",
            averageScore: 15,
            profilePicture: {
                connect: {
                    name: "chester"
                }
            }
        }
    ];

    for (const { displayName, averageScore, profilePicture } of bots) {
        await prisma.bot.upsert({
            where: { displayName },
            update: { averageScore, profilePicture },
            create: {
                displayName,
                averageScore,
                profilePicture,
            }
        })
    }
}

const main = async () => {
    await initAdmin();
    await initBoards();
    await initProfilePictures();
    await initBots();
}

main()
    .then(async _ => await prisma.$disconnect())
    .catch(async error => {
        await prisma.$disconnect();
        process.exit();
    })