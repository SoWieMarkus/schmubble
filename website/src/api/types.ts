// Friendly names for the generated API schema. Run `make generate` after
// changing the Go handlers to refresh schema.gen.ts.
import type * as Schemas from './schema.gen'

export type Problem = Schemas.HttpxProblem
export type Me = Schemas.AuthMeResponse
export type AuthConfig = Schemas.AuthConfigResponse
export type SSOStart = Schemas.AuthSSOStartResponse
export type SignInMethods = Schemas.AuthSignInMethodsResponse
export type Session = Schemas.AuthSessionResponse
export type PushStatus = Schemas.PushStatusResponse
export type PushSettings = PushStatus['settings']
export type PushSubscriptionBody = Schemas.PushSubscriptionBody
export type UserSummary = Schemas.UserSummaryResponse
export type Profile = Schemas.UserProfileResponse
export type Relation = Profile['relation']
export type FriendOverview = Schemas.FriendOverviewResponse
export type Friend = Schemas.FriendFriendResponse
export type FriendRequest = Schemas.FriendRequestResponse
export type Language = Schemas.MetaLanguageResponse
export type Avatar = Schemas.MetaAvatarResponse
export type BotPersona = Schemas.MetaBotResponse
export type BoardPreset = Schemas.MetaBoardPresetResponse
export type GameMode = BoardPreset['mode']
export type Skin = Schemas.SkinSkinResponse
export type Progress = Schemas.ProgressProgressResponse
export type UnlockItem = Schemas.ProgressItemResponse
export type Game = Schemas.GameGameResponse
export type GameSummary = Schemas.GameGameSummaryResponse
export type Player = Schemas.GamePlayerResponse
export type Move = Schemas.GameMoveResponse
export type MoveAnalysis = Schemas.GameMoveAnalysisResponse
export type Tile = Schemas.GameTileResponse
export type BoardTile = Schemas.GameBoardTileResponse
export type Placement = Schemas.GamePlacementBody
export type Emote = Schemas.GameEmoteBody['emote']
export type MoveBody = Schemas.GameMoveBody
export type Preview = Schemas.GamePreviewResponse
export type CreateGameBody = Schemas.GameCreateGameBody
export type Assists = Schemas.GameAssistsBody
export type Assist = Schemas.GameAssistResponse
export type LevelSummary = Schemas.LevelLevelSummaryResponse
export type Level = Schemas.LevelLevelResponse
export type LevelAttempt = Schemas.LevelAttemptResponse
export type LevelRanking = Schemas.LevelRankingResponse
export type Medal = LevelSummary['medal']
export type DailyOverview = Schemas.DailyOverviewResponse
export type DailyCalendar = Schemas.DailyCalendarResponse
export type DailyCard = Schemas.DailyCardResponse
export type DailyEvent = Schemas.DailyEventResponse
export type DailyEventDay = Schemas.DailyEventDayResponse
export type DailyStreak = Schemas.DailyStreakResponse
export type DailyStreakDay = Schemas.DailyStreakDayResponse
export type DailyChallenge = Schemas.DailyChallengeResponse
export type DailyAttempt = Schemas.DailyAttemptResponse
export type DailyRanking = Schemas.DailyRankingResponse
export type BotLevel = NonNullable<Player['bot']>
export type GameState = Game['state']
export type Locale = Me['locale']

export interface List<T> {
  items: T[]
}
