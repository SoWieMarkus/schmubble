/* eslint-disable */
/* tslint:disable */
// @ts-nocheck
/*
 * ---------------------------------------------------------------
 * ## THIS FILE WAS GENERATED VIA SWAGGER-TYPESCRIPT-API        ##
 * ##                                                           ##
 * ## AUTHOR: acacode                                           ##
 * ## SOURCE: https://github.com/acacode/swagger-typescript-api ##
 * ---------------------------------------------------------------
 */

export type UserRelation = 'self' | 'none' | 'friends' | 'incoming' | 'outgoing'

export type GameBotLevel = 'easy' | 'medium' | 'hard' | 'expert'

export interface AuthChangePasswordBody {
  /**
   * Empty when the account has no password yet.
   * @maxLength 128
   */
  currentPassword: string
  /**
   * @minLength 8
   * @maxLength 128
   */
  newPassword: string
}

export interface AuthConfigResponse {
  /** PasswordLoginEnabled is false when the login provider is the only way in. */
  passwordLoginEnabled: boolean
  /**
   * PasswordRegistrationEnabled is false when new accounts need the login
   * provider.
   */
  passwordRegistrationEnabled: boolean
  /** SSOName of the login provider for the button, empty without one. */
  ssoName: string
}

export interface AuthCredentialsBody {
  /**
   * @maxLength 128
   * @example "correct horse battery staple"
   */
  password: string
  /**
   * @maxLength 24
   * @example "markus"
   */
  username: string
}

export interface AuthMeResponse {
  /** @example "default" */
  avatar: string
  createdAt: string
  /** @example "Markus" */
  displayName: string
  /** @example 1 */
  id: number
  /**
   * Level computed from XP, see GET /progress.
   * @example 3
   */
  level: number
  /** @example "de" */
  locale: 'en' | 'de'
  /** @example "default" */
  skin: string
  /** @example "markus" */
  username: string
  /**
   * Total experience points, earned with medals in levels and games.
   * @example 340
   */
  xp: number
}

export interface AuthPasswordBody {
  /**
   * Empty when the account has no password.
   * @maxLength 128
   */
  password: string
}

export interface AuthRegisterBody {
  /**
   * Shown to other players. Defaults to the username.
   * @maxLength 32
   * @example "Markus"
   */
  displayName?: string
  /**
   * UI language. Defaults to en.
   * @example "de"
   */
  locale?: 'en' | 'de'
  /**
   * @minLength 8
   * @maxLength 128
   * @example "correct horse battery staple"
   */
  password: string
  /**
   * Letters, digits, dots, dashes and underscores.
   * @minLength 3
   * @maxLength 24
   * @example "markus"
   */
  username: string
}

export interface AuthSSOStartBody {
  /**
   * UI language of a new account. Defaults to en.
   * @example "de"
   */
  locale?: 'en' | 'de'
  /**
   * ReturnTo is the path on the website to continue on.
   * @maxLength 500
   * @example "/login"
   */
  returnTo: string
}

export interface AuthSSOStartResponse {
  /** URL at the login provider the browser has to open. */
  url: string
}

export interface AuthSSOTokenBody {
  /**
   * Code the app got from the browser.
   * @maxLength 128
   */
  code: string
  /**
   * Verifier whose challenge the app started the login with.
   * @minLength 43
   * @maxLength 128
   */
  verifier: string
}

export interface AuthSessionResponse {
  createdAt: string
  /** Current marks the session of this request. */
  current: boolean
  id: number
  ip: string
  lastSeenAt: string
  userAgent: string
}

export interface AuthSignInMethodsResponse {
  password: boolean
  sso: boolean
}

export interface AuthTokenResponse {
  /** When the session ends unless it is used. Every use moves it further. */
  expiresAt: string
  /** Session token, send it as "Authorization: Bearer <token>". */
  token: string
  user: AuthMeResponse
}

export interface ContentFileResponse {
  /**
   * Content id of the file.
   * @example "088a1b860e19eeb2"
   */
  id: string
  /** @example 1523409 */
  size: number
  /**
   * Path of the file below /api/v1.
   * @example "/content/dictionaries/de/088a1b860e19eeb2"
   */
  url: string
}

export interface ContentLanguageContentResponse {
  /** @example "de" */
  code: string
  /** The dictionary in the binary DAWG format of pkg/language. */
  dictionary: ContentFileResponse
  /** The single player levels as JSON. Missing for languages without levels. */
  levels?: ContentFileResponse
  /** Alphabet, letter scores, tile distribution and jokers as JSON. */
  meta: ContentFileResponse
}

export interface ContentManifestResponse {
  /** The roster of bots as JSON. */
  bots: ContentFileResponse
  languages: ContentLanguageContentResponse[]
  /**
   * Apps with an older core must not use these files.
   * @example 1
   */
  minCoreVersion: number
}

export interface DailyAttemptResponse {
  /** Skins awarded because the move completed an event. */
  awarded: string[]
  best: DailyBestResponse
  /** Whether the move beat the previous best. */
  newBest: boolean
  /** @example 27 */
  score: number
  words: GameWord[]
}

export interface DailyBestResponse {
  achievedAt: string
  /** @example 3 */
  attempts: number
  /** The move that reached the score. */
  placements: LevelLevelTileResponse[]
  /** @example 31 */
  score: number
}

export interface DailyCalendarResponse {
  /**
   * The challenges of the month up to today, by day and language. Days
   * without a challenge are missing.
   */
  days: DailyCardResponse[]
  /**
   * Day of the earliest challenge as YYYY-MM-DD, there is nothing before it.
   * @example "2026-12-01"
   */
  first: string
  /**
   * The month as YYYY-MM.
   * @example "2026-12"
   */
  month: string
}

export interface DailyCardResponse {
  /** Whether there is a challenge on this day. */
  available: boolean
  /** The player's best move. Missing when not played. */
  best?: DailyBestResponse
  /**
   * UTC day as YYYY-MM-DD.
   * @example "2026-12-01"
   */
  date: string
  event?: DailyEventDayResponse
  /** @example "de" */
  language: string
  /**
   * Score of the best possible move, only once the day is over.
   * @example 64
   */
  solutionScore?: number
  /**
   * XP the day paid with this challenge once it was over: up to 50 for the
   * best possible move, for the language with the best result only.
   * @example 38
   */
  xpEarned?: number
}

export interface DailyChallengeResponse {
  /** The player's best move. Missing when not played. */
  best?: DailyBestResponse
  /** Board preset the layout comes from. */
  board: LevelLevelBoardResponse
  /** @example "2026-12-01" */
  date: string
  event?: DailyEventDayResponse
  /** @example "de" */
  language: string
  /**
   * Players of the challenge, once revealed.
   * @example 120
   */
  players: number
  rack: GameTileResponse[]
  /** How the player did, once revealed and when played. */
  result?: DailyResultResponse
  /** Whether the day is over and the results are revealed. */
  revealed: boolean
  /** Best possible move, once revealed. */
  solution?: DailySolutionResponse
}

export interface DailyEventDayResponse {
  /**
   * 1 for the first day of the event.
   * @example 1
   */
  day: number
  /**
   * Number of days of the event.
   * @example 24
   */
  days: number
  /** @example "advent-2026" */
  id: string
  /** The name by language, the challenge is titled "<name> #<day>". */
  name: DailyEventNameResponse
}

export interface DailyEventNameResponse {
  /** @example "Advent" */
  de: string
  /** @example "Advent" */
  en: string
}

export interface DailyEventResponse {
  /** Whether the player owns the skin. */
  awarded: boolean
  /** @example "2026-12-01" */
  from: string
  /**
   * Name of the icon of the event, missing for the default one. Kept for
   * older apps, draw iconPaths instead.
   * @example "santa-hat"
   */
  icon?: string
  /**
   * SVG paths of the icon on a 24 px grid, stroked 2 px wide with round
   * ends like the lucide icons. Missing for the default one.
   */
  iconPaths?: string[]
  /** @example "advent-2026" */
  id: string
  /** Whether the skin was awarded just now. */
  justAwarded: boolean
  /**
   * Forgiven missed days so far.
   * @example 1
   */
  missed: number
  name: DailyEventNameResponse
  /**
   * Days played so far.
   * @example 5
   */
  played: number
  /**
   * Skin earned by completing the event, empty when there is none.
   * @example "advent"
   */
  skin: string
  status: 'upcoming' | 'active' | 'completed' | 'failed'
  /** @example "2026-12-24" */
  to: string
  /** @example 24 */
  total: number
}

export interface DailyOverviewResponse {
  challenges: DailyCardResponse[]
  events: DailyEventResponse[]
  /** When the next challenges start. */
  nextAt: string
  streak: DailyStreakResponse
  /**
   * Today as YYYY-MM-DD, UTC.
   * @example "2026-12-01"
   */
  today: string
  yesterday: DailyCardResponse[]
}

export interface DailyRankingResponse {
  achievedAt: string
  me: boolean
  /** The move that reached the score. */
  placements: LevelLevelTileResponse[]
  /** @example 1 */
  rank: number
  /** @example 31 */
  score: number
  user: UserSummaryResponse
  /**
   * The words of the move, main word first.
   * @example ["REGIEN"]
   */
  words: string[]
}

export interface DailyResultResponse {
  /**
   * Percent of the other players with a lower best score.
   * @example 87
   */
  betterThan: number
  /**
   * Percent of all players who found the best possible move, 1 to 100.
   * Missing unless the player found it and is not the only player.
   * @example 12
   */
  foundBest?: number
  /**
   * 1 for the best score, equal scores share a rank.
   * @example 3
   */
  rank: number
}

export interface DailySolutionResponse {
  placements: LevelLevelTileResponse[]
  /** @example 64 */
  score: number
  words: string[]
}

export interface DailyStreakDayResponse {
  /**
   * UTC day as YYYY-MM-DD.
   * @example "2026-12-02"
   */
  date: string
  /**
   * Name of the icon of the event of the day, shown instead of the flame
   * when played. Missing outside events. Kept for older apps, draw
   * iconPaths instead.
   * @example "santa-hat"
   */
  icon?: string
  /**
   * SVG paths of the icon on a 24 px grid, stroked 2 px wide with round
   * ends like the lucide icons. Missing outside events.
   */
  iconPaths?: string[]
  /**
   * played; frozen: missed but forgiven; missed: the streak broke; none:
   * no challenge or before the first played day; open: today, not played yet.
   */
  state: 'played' | 'frozen' | 'missed' | 'none' | 'open'
}

export interface DailyStreakResponse {
  /**
   * Days played in a row. A missed day is forgiven when no other missed
   * day was forgiven in the 6 days before it.
   * @example 12
   */
  current: number
  /** The last 7 days, oldest first, ending today. */
  days: DailyStreakDayResponse[]
  /** Whether a day missed now would be forgiven. */
  freezeAvailable: boolean
  /** @example 30 */
  longest: number
  /** Whether a challenge was played today. */
  playedToday: boolean
}

export interface FriendFriendResponse {
  online: boolean
  /** When the request was accepted. */
  since: string
  user: UserSummaryResponse
}

export interface FriendOverviewResponse {
  friends: FriendFriendResponse[]
  /** Requests other users sent to me. */
  incoming: FriendRequestResponse[]
  /** Requests I sent that are not answered yet. */
  outgoing: FriendRequestResponse[]
}

export interface FriendRequestResponse {
  createdAt: string
  user: UserSummaryResponse
}

export interface FriendSendRequestBody {
  /**
   * @maxLength 24
   * @example "anna"
   */
  username: string
}

export interface FriendSendRequestResponse {
  /**
   * "outgoing" for a new request, "friends" when it accepted a request
   * of the other user.
   */
  relation: 'outgoing' | 'friends'
}

export interface GameAssistResponse {
  /**
   * Score of the best possible move, for the moveRating assist.
   * @example 42
   */
  bestScore?: number
  /**
   * Whether any word can be placed, for the noMove assist. Exchanging or
   * passing is possible either way.
   * @example true
   */
  hasMove?: boolean
}

export interface GameAssistsBody {
  /**
   * Rate the move being built against the best possible move.
   * @example true
   */
  moveRating: boolean
  /**
   * Tell a player when no word can be placed.
   * @example false
   */
  noMove: boolean
}

export interface GameBestMoveResponse {
  /** Tiles to place, with the turn of the analyzed move. */
  placements: GameBoardTileResponse[]
  /** @example 42 */
  score: number
  words: GameWord[]
}

export interface GameBoardResponse {
  /** @example 15 */
  height: number
  /**
   * One string per row, one character per cell: '#' no cell, '.' plain,
   * 'S' start, '1' double letter, '2' triple letter, '3' double word,
   * '4' triple word.
   */
  layout: string[]
  tiles: GameBoardTileResponse[]
  /** @example 15 */
  width: number
}

export interface GameBoardTileResponse {
  /** @example 7 */
  column: number
  /** @example false */
  isJoker: boolean
  /** @example "A" */
  letter: string
  /** @example 7 */
  row: number
  /** @example 1 */
  score: number
  /**
   * Move that placed the tile.
   * @example 0
   */
  turnNumber: number
}

export interface GameCreateGameBody {
  /** Help for every player, all off when missing. */
  assists?: GameAssistsBody
  /**
   * Board preset from GET /boards, the default board when empty. It decides
   * the mode of the game.
   * @maxLength 32
   * @example "diamond"
   */
  board?: string
  /**
   * @maxLength 8
   * @example "de"
   */
  language: string
  /**
   * @maxItems 3
   * @minItems 1
   */
  opponents: GameOpponentBody[]
}

export interface GameCreateGameResponse {
  /** @example 1 */
  id: number
}

export interface GameEmoteBody {
  /**
   * One of clown, skull, party, smirk, fire, hourglass, mindblown, muscle, hearteyes.
   * @maxLength 32
   * @example "fire"
   */
  emote:
    | 'clown'
    | 'skull'
    | 'party'
    | 'smirk'
    | 'fire'
    | 'hourglass'
    | 'mindblown'
    | 'muscle'
    | 'hearteyes'
}

export interface GameGameResponse {
  assists: GameAssistsBody
  /** @example 64 */
  bagCount: number
  board: GameBoardResponse
  createdAt: string
  /** Player id of the creator. */
  creatorPlayerId?: number
  /** Player on turn while the game is in progress. */
  currentPlayerId?: number
  /**
   * Content id of the dictionary the game is played with, see
   * GET /content/manifest. Apps check moves locally with it.
   * @example "088a1b860e19eeb2"
   */
  dictionaryId: string
  finishedAt?: string
  /**
   * When the game is forfeited for the human on turn unless they move.
   * Missing when a bot or nobody is on turn.
   */
  forfeitAt?: string
  /** @example 1 */
  id: number
  /** @example "de" */
  language: string
  lastMove?: GameMoveResponse
  /** How long the game takes: size of the board and the bag, and XP. */
  mode: 'classic' | 'blitz' | 'marathon'
  /** @example 11 */
  myPlayerId: number
  players: GamePlayerResponse[]
  rack: GameTileResponse[]
  startedAt?: string
  state: 'waiting_for_players' | 'in_progress' | 'abandoned' | 'completed'
  turnStartedAt?: string
  updatedAt: string
  /**
   * Changes with every update. Compare it with websocket events.
   * @example 4
   */
  version: number
}

export interface GameGameSummaryResponse {
  assists: GameAssistsBody
  createdAt: string
  creatorPlayerId?: number
  currentPlayerId?: number
  /**
   * When the game is forfeited for the human on turn unless they move.
   * Missing when a bot or nobody is on turn.
   */
  forfeitAt?: string
  /** @example 1 */
  id: number
  /** @example "de" */
  language: string
  /** How long the game takes: size of the board and the bag, and XP. */
  mode: 'classic' | 'blitz' | 'marathon'
  /** @example 11 */
  myPlayerId: number
  players: GamePlayerResponse[]
  state: 'waiting_for_players' | 'in_progress' | 'abandoned' | 'completed'
  turnStartedAt?: string
  updatedAt: string
  /** @example 4 */
  version: number
}

export interface GameMoveAnalysisResponse {
  /** The placement with the most points. Missing when no word could be placed. */
  best?: GameBestMoveResponse
  /** The rack of the player before the move. */
  rack: GameTileResponse[]
}

export interface GameMoveBody {
  /**
   * Tiles to place, for type place.
   * @maxItems 7
   */
  placements?: GamePlacementBody[]
  /**
   * Tiles to swap, for type exchange.
   * @maxItems 7
   */
  tiles?: GameTileBody[]
  type: 'place' | 'exchange' | 'pass' | 'forfeit'
}

export interface GameMoveErrorResponse {
  /** @example "invalid_word" */
  code: string
  /**
   * The word that does not exist, for code invalid_word.
   * @example "XYZ"
   */
  word?: string
}

export interface GameMoveResponse {
  /**
   * Whether GET /games/{gameID}/moves/{turn}/analysis works for the move:
   * the game is over and the rack of the move was recorded.
   */
  analyzable: boolean
  createdAt: string
  /**
   * Number of tiles swapped, for type exchange. Which tiles stays secret.
   * @example 0
   */
  exchangedCount: number
  /** Tiles placed, for type place. */
  placements: GameBoardTileResponse[]
  /** @example 11 */
  playerId: number
  /** @example 18 */
  score: number
  /**
   * The server forfeited the turn because the player did not move for
   * too long, for type forfeit.
   */
  timedOut: boolean
  /** @example 3 */
  turnNumber: number
  type: 'place' | 'exchange' | 'pass' | 'forfeit'
  words: GameWord[]
}

export interface GameOpponentBody {
  /**
   * Id of a bot from GET /bots. Leave empty for a friend.
   * @maxLength 64
   * @example "pip"
   */
  bot?: string
  /**
   * A friend to invite. Leave empty for a bot.
   * @example 2
   */
  userId?: number
}

export interface GamePlacementBody {
  /**
   * @min 0
   * @max 29
   * @example 7
   */
  column: number
  /** @example false */
  isJoker: boolean
  /**
   * For a joker the letter it stands for.
   * @maxLength 4
   * @example "A"
   */
  letter: string
  /**
   * @min 0
   * @max 29
   * @example 7
   */
  row: number
}

export interface GamePlayerResponse {
  active: boolean
  /** The level of a bot. Missing for humans. */
  bot?: 'easy' | 'medium' | 'hard' | 'expert'
  /**
   * The persona of a bot, see GET /bots. Missing for humans and for bots
   * of older games.
   * @example "pip"
   */
  botId?: string
  /**
   * Display name of the bot persona in the language of the game.
   * @example "Pip"
   */
  botName?: string
  /** @example -3 */
  finalAdjustment: number
  /** @example 11 */
  id: number
  inviteStatus: 'pending' | 'accepted' | 'declined'
  /**
   * Whether the human player is connected right now. Missing for bots and
   * deleted accounts.
   * @example true
   */
  online?: boolean
  /** @example 7 */
  rackCount: number
  /** @example 42 */
  score: number
  /** @example 0 */
  seat: number
  /**
   * Skin on the back of the player's tiles: the user's choice or the skin
   * of the bot persona. "default" for older bots and deleted accounts.
   * @example "default"
   */
  skin: string
  /** The account of a human player. Missing for bots and deleted accounts. */
  user?: UserSummaryResponse
  won: boolean
  /**
   * XP the player earned with the completed game. Missing for bots and
   * before the game is completed.
   * @example 30
   */
  xpEarned?: number
}

export interface GamePreviewBody {
  /** @maxItems 7 */
  placements: GamePlacementBody[]
}

export interface GamePreviewResponse {
  /** Why the placement is not allowed, when valid is false. */
  error?: GameMoveErrorResponse
  /** @example 23 */
  score: number
  valid: boolean
  words: GameWord[]
}

export interface GameTileBody {
  /** @example false */
  isJoker: boolean
  /**
   * Ignored for jokers.
   * @maxLength 4
   * @example "Q"
   */
  letter: string
}

export interface GameTileResponse {
  /** @example false */
  isJoker: boolean
  /** @example "A" */
  letter: string
  /** @example 1 */
  score: number
}

export interface GameWord {
  score: number
  word: string
}

export interface HttpxFieldError {
  /** @example "title" */
  field: string
  /** @example "is required" */
  message: string
}

export interface HttpxListDoc {
  items: any[]
}

export interface HttpxProblem {
  /** @example "name_taken" */
  code: string
  /** @example "this name is already taken" */
  detail: string
  errors?: HttpxFieldError[]
  /** @example "/api/v1/items" */
  instance: string
  /** RequestID correlates the response with server logs. */
  requestId?: string
  /** @example 409 */
  status: number
  /** @example "Conflict" */
  title: string
  /** @example "about:blank" */
  type: string
}

export interface LevelAttemptResponse {
  best: LevelBestResponse
  medal: 'none' | 'bronze' | 'silver' | 'gold' | 'champion'
  /** Whether the move beat the previous best. */
  newBest: boolean
  /** @example 27 */
  score: number
  words: GameWord[]
  /**
   * XP paid out because the best move reached a better medal than ever
   * before in this level: the XP of the new medal minus the XP paid before.
   * @example 40
   */
  xpEarned: number
}

export interface LevelBestResponse {
  achievedAt: string
  /** @example 3 */
  attempts: number
  medal: 'none' | 'bronze' | 'silver' | 'gold' | 'champion'
  /** The move that reached the score. */
  placements: LevelLevelTileResponse[]
  /**
   * Content id of the position the move was played on (positionId of the
   * level). A best of another position than the level's current one
   * belongs to a replaced position and is not valid anymore.
   * @example "801785a48b15fb97"
   */
  positionId: string
  /** @example 31 */
  score: number
}

export interface LevelLevelBoardResponse {
  /** @example 15 */
  height: number
  /** One string per row, one character per cell, as in BoardResponse. */
  layout: string[]
  tiles: LevelLevelTileResponse[]
  /** @example 15 */
  width: number
}

export interface LevelLevelResponse {
  /** The player's best move. Missing when the level was not played yet. */
  best?: LevelBestResponse
  board: LevelLevelBoardResponse
  /** @example "de" */
  language: string
  /** Medal of the best move, "none" when not played or below bronze. */
  medal: 'none' | 'bronze' | 'silver' | 'gold' | 'champion'
  /**
   * Number of different legal moves.
   * @example 203
   */
  moves: number
  /** @example 1 */
  number: number
  /**
   * Board preset the layout comes from.
   * @example "default"
   */
  preset: string
  rack: GameTileResponse[]
  thresholds: LevelThresholdsResponse
}

export interface LevelLevelSummaryResponse {
  /** The player's best move. Missing when the level was not played yet. */
  best?: LevelBestResponse
  /** @example "de" */
  language: string
  /** Medal of the best move, "none" when not played or below bronze. */
  medal: 'none' | 'bronze' | 'silver' | 'gold' | 'champion'
  /**
   * Number of different legal moves.
   * @example 203
   */
  moves: number
  /** @example 1 */
  number: number
  /**
   * Board preset the layout comes from.
   * @example "default"
   */
  preset: string
  thresholds: LevelThresholdsResponse
}

export interface LevelLevelTileResponse {
  /** @example 7 */
  column: number
  /** @example false */
  isJoker: boolean
  /** @example "A" */
  letter: string
  /** @example 7 */
  row: number
  /** @example 1 */
  score: number
}

export interface LevelRankingResponse {
  achievedAt: string
  /** Whether this row is the logged in user. */
  me: boolean
  medal: 'none' | 'bronze' | 'silver' | 'gold' | 'champion'
  /**
   * 1 for the best score. Equal scores share a rank.
   * @example 1
   */
  rank: number
  /** @example 31 */
  score: number
  user: UserSummaryResponse
}

export interface LevelScoreChangeResponse {
  best: LevelBestResponse
  changedAt: string
  /** @example "de" */
  language: string
  /** @example 1 */
  level: number
}

export interface LevelScoreChangesResponse {
  /** Pass as since of the next request. Equals since when nothing changed. */
  cursor: string
  items: LevelScoreChangeResponse[]
  /** Whether more changes are waiting, request again with cursor. */
  more: boolean
}

export interface LevelSyncAttemptBody {
  /**
   * Content id of the dictionary the client checked the move with.
   * @maxLength 64
   * @example "088a1b860e19eeb2"
   */
  dictionaryId: string
  /**
   * Chosen by the client, unique per attempt. An attempt sent twice is
   * counted once.
   * @maxLength 64
   * @example "0193a1f0-7c4e-7d2a-9f3b-1c2d3e4f5a6b"
   */
  id: string
  /**
   * @maxLength 8
   * @example "de"
   */
  language: string
  /**
   * @min 1
   * @example 1
   */
  level: number
  /** @maxItems 7 */
  placements: GamePlacementBody[]
  /** When the move was made, by the clock of the device. */
  playedAt: string
  /**
   * Content id of the position the client played (positionId of the level).
   * @maxLength 64
   * @example "801785a48b15fb97"
   */
  positionId: string
}

export interface LevelSyncBody {
  /** @maxItems 100 */
  attempts: LevelSyncAttemptBody[]
}

export interface LevelSyncResultResponse {
  /** The best move of the player in the level after the attempt. */
  best?: LevelBestResponse
  /**
   * Why the attempt was rejected: a placement code or one of
   * language_not_found, level_not_found, position_changed,
   * dictionary_unknown, dictionary_expired, invalid_played_at.
   * @example "dictionary_expired"
   */
  code?: string
  /** The id the client gave the attempt. */
  id: string
  medal: 'none' | 'bronze' | 'silver' | 'gold' | 'champion'
  /**
   * Score and medal of the move as computed by the server.
   * @example 27
   */
  score: number
  status: 'accepted' | 'duplicate' | 'rejected'
  /** The word that made the move invalid, for invalid_word. */
  word?: string
  /**
   * XP paid out because the best move reached a better medal.
   * @example 20
   */
  xpEarned: number
}

export interface LevelThresholdsResponse {
  /** @example 8 */
  bronze: number
  /**
   * Score of the best possible move.
   * @example 44
   */
  champion: number
  /** @example 22 */
  gold: number
  /** @example 14 */
  silver: number
}

export interface MetaAvatarResponse {
  /** @example "chester" */
  name: string
}

export interface MetaBoardPresetResponse {
  /** @example 15 */
  height: number
  /**
   * Name to pass as board when creating a game.
   * @example "diamond"
   */
  id: string
  /**
   * One string per row, one character per cell: '#' no cell, '.' plain,
   * 'S' start, '1' double letter, '2' triple letter, '3' double word,
   * '4' triple word.
   */
  layout: string[]
  /** Mode of games on this board. */
  mode: 'classic' | 'blitz' | 'marathon'
  /** @example 15 */
  width: number
}

export interface MetaBotResponse {
  /** @example "pip" */
  id: string
  /** Strength the bot plays at. */
  level: 'easy' | 'medium' | 'hard' | 'expert'
  /** @example "Pip" */
  name: string
  /** True for bots that can only be invited part of the year. */
  seasonal: boolean
  /**
   * Skin on the back of the bot's tiles, see GET /skins/{name}.
   * @example "bluebubbles"
   */
  skin: string
}

export interface MetaLanguageResponse {
  /**
   * Letters a joker can stand for, in display order.
   * @example ["A","B","C"]
   */
  alphabet: string[]
  /** @example "de" */
  code: string
  /** @example 2 */
  jokers: number
  /** How many tiles of each letter are in a fresh bag. */
  letterDistribution: Record<string, number>
  /** Points per letter. */
  letterScores: Record<string, number>
}

export interface ProgressItemResponse {
  /** @example "skin" */
  kind: 'skin' | 'avatar'
  /**
   * Level that unlocks the item.
   * @example 12
   */
  level: number
  /**
   * Name of the skin (GET /skins/{name}) or avatar (GET /avatars/{name}).
   * @example "wood"
   */
  name: string
  /** Whether the logged in user reached that level. */
  unlocked: boolean
}

export interface ProgressProgressResponse {
  /**
   * Every unlockable skin and avatar by level. The default skin and avatar
   * are available from the start and not listed.
   */
  items: ProgressItemResponse[]
  /**
   * Level computed from XP.
   * @example 3
   */
  level: number
  /**
   * Total XP at which the current level started.
   * @example 220
   */
  levelStartXp: number
  /**
   * Highest level there is.
   * @example 50
   */
  maxLevel: number
  /**
   * Total XP needed for the next level, 0 at the highest level.
   * @example 360
   */
  nextLevelXp: number
  /**
   * Total XP of the logged in user.
   * @example 340
   */
  xp: number
}

export interface PushSettingsBody {
  daily: boolean
  /**
   * @maxLength 5
   * @example "19:00"
   */
  dailyTime: string
  /** Unchanged when missing, apps from before invitations do not send it. */
  invites?: boolean
  /**
   * @maxLength 64
   * @example "Europe/Berlin"
   */
  timeZone: string
  turns: boolean
}

export interface PushSettingsResponse {
  /** Remind of the daily challenge when it was not played yet. */
  daily: boolean
  /**
   * Local time of the daily reminder, HH:MM.
   * @example "19:00"
   */
  dailyTime: string
  /** Notify when a friend invites the user to a game. */
  invites: boolean
  /**
   * IANA time zone of dailyTime.
   * @example "Europe/Berlin"
   */
  timeZone: string
  /** Notify when it is the user's turn in a game with other people. */
  turns: boolean
}

export interface PushStatusResponse {
  /** Whether the server can reach the Android app (fcm). */
  fcm: boolean
  settings: PushSettingsResponse
  /** Whether this device (the session) gets notifications. */
  subscribed: boolean
  /**
   * Key browsers subscribe with (applicationServerKey).
   * @example "BNc..."
   */
  webPublicKey: string
}

export interface PushSubscriptionBody {
  /** @maxLength 64 */
  auth?: string
  /**
   * The Firebase installation id of the app or the push URL of the browser.
   * @maxLength 2048
   */
  endpoint: string
  /** @example "web" */
  kind: 'fcm' | 'web'
  /**
   * Keys of the browser, base64url. Only for kind web.
   * @maxLength 128
   */
  p256dh?: string
  /**
   * @maxLength 64
   * @example "Europe/Berlin"
   */
  timeZone: string
}

export interface SkinSelectSkinBody {
  /**
   * @maxLength 64
   * @example "wood"
   */
  skin: string
}

export interface SkinSkinResponse {
  /**
   * "default" or the name of a skin image, see GET /skins/{name}.
   * @example "wood"
   */
  name: string
  /** Whether the logged in user may select the skin. */
  unlocked: boolean
}

export interface UserProfileResponse {
  /** @example "chester" */
  avatar: string
  createdAt: string
  /** @example "Anna" */
  displayName: string
  /** @example 2 */
  id: number
  /**
   * Level of the user, computed from the XP, see GET /progress.
   * @example 7
   */
  level: number
  /** How the logged in user relates to this user. */
  relation: 'self' | 'none' | 'friends' | 'incoming' | 'outgoing'
  /**
   * Design on the back of the user's tiles, see GET /account/skins.
   * @example "default"
   */
  skin: string
  stats: UserStatsResponse
  /** @example "anna" */
  username: string
}

export interface UserStatsResponse {
  /** @example 412 */
  bestGameScore: number
  /** @example 86 */
  bestMoveScore: number
  /**
   * Main word of the best move, empty before the first move.
   * @example "QUIZ"
   */
  bestMoveWord: string
  /** @example 12 */
  gamesFinished: number
  /** @example 7 */
  gamesWon: number
  /** Daily challenge streak, see GET /daily. */
  streak: UserStreakStatsResponse
}

export interface UserStreakStatsResponse {
  /**
   * Days in a row with a daily challenge played, one missed day per week
   * is forgiven.
   * @example 12
   */
  current: number
  /** @example 30 */
  longest: number
}

export interface UserSummaryResponse {
  /** @example "chester" */
  avatar: string
  /** @example "Anna" */
  displayName: string
  /** @example 2 */
  id: number
  /**
   * Design on the back of the user's tiles, see GET /account/skins.
   * @example "default"
   */
  skin: string
  /** @example "anna" */
  username: string
}

export interface UserUpdateProfileBody {
  /**
   * @maxLength 64
   * @example "chester"
   */
  avatar: string
  /**
   * @maxLength 32
   * @example "Markus"
   */
  displayName: string
  /** @example "de" */
  locale: 'en' | 'de'
}
