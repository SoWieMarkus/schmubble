package sowiemark.us.schmubble.api

import io.ktor.client.request.parameter
import io.ktor.http.HttpMethod
import io.ktor.http.encodeURLParameter
import io.ktor.http.encodeURLPathPart
import kotlinx.serialization.Serializable

// Friends, profiles, skins and the account settings, see the swagger docs of
// internal/friend, internal/user, internal/skin and internal/auth.

@Serializable
data class FriendRequestDto(val user: UserSummary, val createdAt: String = "")

@Serializable
data class FriendsOverviewDto(
    val friends: List<FriendDto> = emptyList(),
    /** Requests other players sent to me. */
    val incoming: List<FriendRequestDto> = emptyList(),
    /** My requests nobody answered yet. */
    val outgoing: List<FriendRequestDto> = emptyList(),
)

@Serializable
data class SendRequestBody(val username: String)

/** How the logged in player relates to another one. */
object Relations {
    const val SELF = "self"
    const val NONE = "none"
    const val FRIENDS = "friends"
    const val INCOMING = "incoming"
    const val OUTGOING = "outgoing"
}

@Serializable
data class SendRequestResponse(val relation: String)

@Serializable
data class StatsDto(
    val gamesFinished: Int = 0,
    val gamesWon: Int = 0,
    val bestGameScore: Int = 0,
    val bestMoveScore: Int = 0,
    val bestMoveWord: String = "",
    /** Daily challenge streak. */
    val streak: StreakStatsDto = StreakStatsDto(),
)

@Serializable
data class StreakStatsDto(val current: Int = 0, val longest: Int = 0)

@Serializable
data class ProfileDto(
    val id: Long,
    val username: String,
    val displayName: String,
    val avatar: String = "default",
    val skin: String = "default",
    val createdAt: String = "",
    val relation: String = Relations.NONE,
    /** Level of the user; 0 from a server that does not send it yet. */
    val level: Int = 0,
    val stats: StatsDto = StatsDto(),
) {
    val summary: UserSummary get() = UserSummary(id, username, displayName, avatar, skin)
}

@Serializable
data class UpdateProfileBody(val displayName: String, val avatar: String, val locale: String)

@Serializable
data class AvatarDto(val name: String)

@Serializable
data class SkinDto(val name: String, val unlocked: Boolean)

@Serializable
data class SelectSkinBody(val skin: String)

/** What an unlockable item changes. */
object UnlockKinds {
    const val SKIN = "skin"
    const val AVATAR = "avatar"
}

/** A skin or avatar that unlocks at [level]. */
@Serializable
data class UnlockItemDto(val kind: String, val name: String, val level: Int, val unlocked: Boolean = false)

/**
 * The XP and level of the logged in player and what each level unlocks. The default skin and avatar are available
 * from the start and not listed. [nextLevelXp] is 0 at the highest level.
 */
@Serializable
data class ProgressDto(
    val xp: Int = 0,
    val level: Int = 1,
    val levelStartXp: Int = 0,
    val nextLevelXp: Int = 0,
    val maxLevel: Int = 50,
    val items: List<UnlockItemDto> = emptyList(),
) {
    fun item(kind: String, name: String): UnlockItemDto? = items.firstOrNull { it.kind == kind && it.name == name }

    /** Share of the current level done, 0 to 1. */
    val share: Float
        get() = if (nextLevelXp <= levelStartXp) 1f else ((xp - levelStartXp).toFloat() / (nextLevelXp - levelStartXp)).coerceIn(0f, 1f)
}

@Serializable
data class ChangePasswordBody(val currentPassword: String, val newPassword: String)

@Serializable
data class PasswordBody(val password: String)

/** How the player can log in. */
@Serializable
data class SignInMethodsDto(val password: Boolean = true, val sso: Boolean = false)

@Serializable
data class SessionDto(
    val id: Long,
    val userAgent: String = "",
    val ip: String = "",
    val createdAt: String = "",
    val lastSeenAt: String = "",
    /** The session of this device. */
    val current: Boolean = false,
)

@Serializable
data class RankingDto(
    val rank: Int,
    val user: UserSummary,
    val score: Int,
    val medal: String,
    val achievedAt: String = "",
    val me: Boolean = false,
)

suspend fun SchmubbleApi.friendsOverview(): FriendsOverviewDto = get("/friends", FriendsOverviewDto.serializer())

/** Sends a friend request, or accepts the one of [username] if there is one. Returns the new relation. */
suspend fun SchmubbleApi.sendFriendRequest(username: String): String =
    post("/friends/requests", SendRequestBody(username), SendRequestBody.serializer(), SendRequestResponse.serializer()).relation

suspend fun SchmubbleApi.acceptFriendRequest(userId: Long) = send<Unit>(HttpMethod.Post, "/friends/requests/$userId/accept")

/** Ends a friendship, declines a request or withdraws one. */
suspend fun SchmubbleApi.removeFriend(userId: Long) = send<Unit>(HttpMethod.Delete, "/friends/$userId")

suspend fun SchmubbleApi.searchUsers(query: String): List<ProfileDto> =
    get("/users", ItemList.serializer(ProfileDto.serializer())) { parameter("q", query) }.items

suspend fun SchmubbleApi.profile(username: String): ProfileDto =
    get("/users/${username.encodeURLPathPart()}", ProfileDto.serializer())

suspend fun SchmubbleApi.updateProfile(body: UpdateProfileBody): User =
    put("/account/profile", body, UpdateProfileBody.serializer(), User.serializer())

suspend fun SchmubbleApi.avatars(): List<String> = get("/avatars", ItemList.serializer(AvatarDto.serializer())).items.map { it.name }

suspend fun SchmubbleApi.skins(): List<SkinDto> = get("/account/skins", ItemList.serializer(SkinDto.serializer())).items

suspend fun SchmubbleApi.selectSkin(skin: String): User =
    put("/account/skin", SelectSkinBody(skin), SelectSkinBody.serializer(), User.serializer())

/** The XP and level of the player and what each level unlocks, see internal/progress. */
suspend fun SchmubbleApi.progress(): ProgressDto = get("/progress", ProgressDto.serializer())

/** Changes the password; the server logs out all other devices. */
suspend fun SchmubbleApi.changePassword(current: String, new: String) =
    send(HttpMethod.Put, "/account/password", ChangePasswordBody(current, new), ChangePasswordBody.serializer())

suspend fun SchmubbleApi.signInMethods(): SignInMethodsDto = get("/account/sign-in-methods", SignInMethodsDto.serializer())

/** Links the account with the login of [token], see [sowiemark.us.schmubble.account.Account.startSSO]. */
suspend fun SchmubbleApi.linkSSO(token: SSOToken) = send(HttpMethod.Post, "/account/sso/app", token, SSOToken.serializer())

suspend fun SchmubbleApi.unlinkSSO() = send<Unit>(HttpMethod.Delete, "/account/sso")

suspend fun SchmubbleApi.sessions(): List<SessionDto> = get("/account/sessions", ItemList.serializer(SessionDto.serializer())).items

suspend fun SchmubbleApi.revokeSession(id: Long) = send<Unit>(HttpMethod.Delete, "/account/sessions/$id")

suspend fun SchmubbleApi.deleteAccount(password: String) =
    send(HttpMethod.Post, "/account/delete", PasswordBody(password), PasswordBody.serializer())

suspend fun SchmubbleApi.levelFriends(language: String, number: Int): List<RankingDto> =
    get("/levels/$language/$number/friends", ItemList.serializer(RankingDto.serializer())).items

/** URLs of the images the server serves. */
fun SchmubbleApi.avatarUrl(name: String) = "$api/avatars/${name.encodeURLPathPart()}"

fun SchmubbleApi.skinUrl(name: String) = "$api/skins/${name.encodeURLPathPart()}"

/** The avatar of a bot; with a game [language], that of its persona for it. */
fun SchmubbleApi.botAvatarUrl(id: String, language: String? = null): String {
    val query = language?.takeIf { it.isNotEmpty() }?.let { "?language=${it.encodeURLParameter()}" }.orEmpty()
    return "$api/bots/${id.encodeURLPathPart()}/avatar$query"
}

fun SchmubbleApi.flagUrl(language: String) = "$api/languages/${language.encodeURLPathPart()}/flag"
