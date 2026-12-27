package sowiemark.us.schmubble.ui.i18n

import androidx.compose.runtime.staticCompositionLocalOf
import sowiemark.us.schmubble.game.Medal

/**
 * The texts of the app in one language. The wording follows the website
 * (website/src/i18n); every language implements every text, the compiler
 * checks it.
 */
interface Texts {
    val code: String

    // Common.
    val cancel: String
    val save: String
    val saved: String
    val loading: String
    val network: String
    val generic: String
    val you: String
    val online: String
    /** Screen reader text of the badge that marks bots in a game. */
    val botBadge: String
    fun languageName(code: String): String
    fun points(count: Int): String
    fun ago(minutes: Long): String

    // Home.
    val tagline: String
    val playOnline: String
    val playOffline: String
    val campaign: String
    /** Orders of the level list: by number, best medals first, worst levels first. */
    val sortLabel: String
    val sortNumber: String
    val sortBest: String
    val sortWorst: String
    val friends: String
    val profile: String
    val settings: String
    val diagnostics: String

    // Account and sync.
    val loginPrompt: String
    val sessionEnded: String
    val sessionEndedLogin: String
    val syncing: String
    val offline: String
    val updateRequired: String
    val notSyncedSessionEnded: String
    fun syncFailed(message: String): String
    fun synced(ago: String): String
    val notSyncedYet: String
    fun waitingMoves(count: Long): String
    val account: String
    val login: String
    val register: String
    val username: String
    val usernameHint: String
    val displayName: String
    val displayNameOptional: String
    val password: String
    val passwordHint: String
    val server: String
    val createAccount: String
    /** The button of the login provider. */
    fun loginWith(provider: String): String
    /** In place of the form on servers without password login. */
    fun ssoOnly(provider: String): String
    val enterCredentials: String
    fun signedInAs(username: String, server: String): String
    fun rejected(count: Int, codes: String): String
    val syncNow: String
    val logout: String
    val logoutTitle: String
    fun logoutLoses(count: Long): String

    // Campaign.
    fun levelTitle(number: Int): String
    fun best(score: Int): String
    fun medal(medal: Medal): String
    /** The short toast after a played level, like "Silver · 42 points · New best". */
    fun levelPlayed(medal: Medal, score: Int, newBest: Boolean): String
    val levels: String
    fun continueLevel(number: Int): String
    val keepSearching: String
    val friendsRanking: String
    val friendsEmpty: String

    // Daily challenge.
    val dailyTitle: String
    val dailyInfoTitle: String
    val dailyInfoScore: String
    val dailyInfoFreeze: String
    val dayPlayed: String
    val dayFrozen: String
    val dayMissed: String
    val dayNone: String
    val dayOpen: String
    /** Two letters per weekday, Monday first. */
    val weekdaysShort: List<String>
    /** January first. */
    val months: List<String>

    /** "24 December", with a month of [months]. */
    fun dayMonth(day: Int, month: String): String
    val calendarTitle: String
    val calendarPrevious: String
    val calendarNext: String
    val calendarFound: String
    fun dailyEventTitle(name: String, day: Int): String
    val dailyToday: String
    val dailyYesterday: String
    val dailyPlay: String
    val dailyPlayAgain: String
    val dailyNotAvailable: String
    val dailyNotPlayed: String
    fun dailyYourScore(score: Int): String
    fun dailyBest(score: Int): String
    fun dailyYesterdayScore(mine: Int, best: Int): String
    val dailyHint: String
    /** The short toast after a move, like "42 points · New best today". */
    fun dailyPlayed(score: Int, newBest: Boolean, best: Int): String
    val dailyTomorrow: String
    fun streakDays(count: Int): String
    fun streakLongest(count: Int): String
    val streakPlayedToday: String
    val streakNotToday: String
    val statsStreak: String
    val dailySolution: String
    fun dailyRank(rank: Int, players: Int): String
    fun dailyBetterThan(percent: Int): String
    fun dailyPlayers(count: Int): String
    val dailyFound: String
    fun dailyFoundBy(percent: Int): String
    val dailyFriendsEmpty: String
    fun eventUpcoming(date: String): String
    fun eventProgress(played: Int, total: Int): String
    fun eventMissed(count: Int): String
    val eventCompleted: String
    val eventFailed: String
    val eventReward: String
    val eventRewardEarned: String
    fun eventAwarded(name: String): String

    // Building a move.
    val tapHint: String
    fun previewScore(score: Int, words: String): String
    val invalidMove: String
    val play: String
    val recall: String
    val shuffle: String
    val exchange: String
    val exchangeTitle: String
    fun exchangeConfirm(count: Int): String
    val pass: String
    val forfeit: String
    val jokerTitle: String
    fun bag(count: Int): String
    /** The button and the sheet to send an emote. */
    val emoteSend: String
    /** Screen reader name of an emote, by its key (see online.Emotes). */
    fun emoteName(key: String): String
    fun moveError(code: String, word: String?): String

    // Games.
    val newGame: String
    val language: String
    val opponents: String
    val bots: String
    val board: String
    fun boardName(preset: String): String
    val gameMode: String
    /** Name of a game mode, see core.GameModes. */
    fun modeName(mode: String): String
    val assists: String
    val assistMoveRating: String
    val assistNoMove: String
    val noWordFits: String
    val moveRating: String
    val bestMove: String
    /** Name of a bot level: easy, medium, hard or expert. */
    fun botLevel(level: String): String
    val start: String
    val delete: String
    val won: String
    val finished: String
    val yourTurn: String
    val botsThinking: String
    val waitingBots: String
    val resultWon: String
    val gameOver: String
    val onlineGames: String
    val noOnlineGames: String
    val newOnlineGame: String
    val newGameOnline: String
    val newGameOffline: String
    val accept: String
    val decline: String
    fun invitedBy(name: String): String
    val waitingPlayers: String
    val waitingPlayersHint: String
    fun onTurn(name: String): String
    val cancelled: String
    fun inviteStatus(status: String): String
    val cancelGame: String
    fun waitingFor(name: String): String
    fun resultLost(names: String): String
    val history: String
    fun movePlace(words: String, score: Int): String
    fun moveExchange(count: Int): String
    val movePass: String
    val moveForfeit: String

    // Turns time out after a few days without a move, see GameDto.forfeitAt.
    /** Compact time left, like "5 h" or "40 min". */
    fun timeLeft(hours: Long, minutes: Long): String
    fun forfeitSoonYou(left: String): String
    fun forfeitSoon(name: String, left: String): String
    val forfeitWarningHint: String
    val moveTimedOut: String
    val resultTimedOutYou: String
    fun resultTimedOutOther(name: String): String
    val youGaveUp: String

    // Analysis of a finished game.
    val analysis: String
    fun analysisPosition(number: Int, total: Int): String
    val analysisPlayed: String
    fun analysisScore(score: Int, best: Int): String
    fun analysisBest(words: String, score: Int): String
    val analysisNoWord: String
    val analysisNotRecorded: String
    val analysisLoading: String
    fun analysisProgress(done: Int, total: Int): String
    fun analysisPoints(played: Int, possible: Int): String
    fun analysisMissed(points: Int, number: Int): String
    val analysisHint: String
    val analysisOtherDictionary: String

    // Archive of ended games.
    val archive: String
    val archiveHint: String
    val archiveEmpty: String
    val somebody: String

    // Friends.
    val search: String
    val searchHint: String
    val noResults: String
    val add: String
    val requested: String
    val acceptRequest: String
    val withdraw: String
    val removeFriend: String
    fun removeConfirm(name: String): String
    val incoming: String
    val outgoing: String
    val friendList: String
    val noFriends: String
    val noFriendsHint: String
    fun requestSent(name: String): String
    fun nowFriends(name: String): String

    // Profile.
    fun member(date: String): String
    val statsFinished: String
    val statsWon: String
    val statsBestGame: String
    val statsBestMove: String
    val noBestMove: String
    val skins: String
    val skinLocked: String
    val skinDefault: String
    /** Heading over the skin another player plays with. */
    fun tilesOf(name: String): String
    val relationFriends: String
    val relationIncoming: String
    val relationOutgoing: String

    // Levels and XP.
    fun xp(count: Int): String
    fun xpEarned(count: Int): String
    /** The XP of a medal as a chip on the level toast, like "+20 XP". */
    fun xpGained(count: Int): String
    fun levelOf(level: Int): String
    fun unlocksAt(level: Int): String
    val levelUpTitle: String
    val levelUpUnlocked: String
    val levelUpContinue: String

    // Settings.
    val avatar: String
    val uiLanguage: String
    val systemLanguage: String
    val currentPassword: String
    val newPassword: String
    val changePassword: String
    val setPassword: String

    /** The section of the login provider in the settings. */
    val ssoLinked: String
    val ssoNotLinked: String
    val ssoUnlinked: String
    val linkSso: String
    val unlinkSso: String
    val passwordChanged: String
    val sessions: String
    val thisDevice: String
    fun lastSeen(time: String): String
    val revoke: String
    val deleteConfirm: String
    val deleteAccount: String

    // Shell and design.
    val tabPlay: String
    val appearance: String
    val theme: String
    fun themeName(theme: String?): String
    // Notifications while the app is closed.
    val notifications: String

    /** Why the settings of the account are locked. */
    val settingsOffline: String
    val settingsNotLoaded: String
    val retry: String
    val appAndSync: String
    val pushDevice: String
    val pushOn: String
    val pushOff: String
    fun pushOnWithReminder(time: String): String
    val pushUnsupported: String
    val pushTurns: String
    val pushInvites: String
    val pushDaily: String
    val pushDailyTime: String
    val pushBlocked: String

    val invitations: String
    val theirTurn: String
    val waitingAnswers: String
    val newOfflineGame: String
    val loginToPlayOnline: String
    val loginForFriends: String
    val loginForProfile: String
    val more: String
    val back: String
    val close: String
    val about: String
    fun playScore(score: Int): String
    val bingo: String
    /** The 67 celebration, when a move scores 67 or reaches a total of 67. */
    val sixSeven: String

    /** Text for an error code of the server, [fallback] (its own text) for unknown codes. */
    fun error(code: String, fallback: String?): String
}

val LocalTexts = staticCompositionLocalOf<Texts> { EnglishTexts }

/** The texts for a language code, English for unknown ones. */
fun textsFor(code: String): Texts = if (code == "de") GermanTexts else EnglishTexts

/** A message of a view model, put into words when it is shown in the current language. */
typealias Message = Texts.() -> String
