export const ProfilePictureQuery = {
    select: {
        name: true,
    }
}


export const PlayerWithProfilePictureQuery = {
    include: {
        profilePicture: ProfilePictureQuery
    }
}

export const GameWithPlayersQuery = {
    players: {
        include: {
            user: true,
            bot: true
        }
    },
    board: true
}

