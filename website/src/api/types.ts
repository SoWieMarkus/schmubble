// Friendly names for the generated API schema. Run `make generate` after
// changing the Go handlers to refresh schema.gen.ts.
import type { components } from './schema.gen'

type Schemas = components['schemas']

export type Problem = Schemas['httpx.Problem']
export type Me = Schemas['auth.MeResponse']
export type AuthConfig = Schemas['auth.ConfigResponse']
export type Session = Schemas['auth.SessionResponse']
export type UserSummary = Schemas['user.SummaryResponse']
export type Profile = Schemas['user.ProfileResponse']
export type Relation = Profile['relation']
export type FriendOverview = Schemas['friend.OverviewResponse']
export type Friend = Schemas['friend.FriendResponse']
export type FriendRequest = Schemas['friend.RequestResponse']
export type Language = Schemas['meta.LanguageResponse']
export type Avatar = Schemas['meta.AvatarResponse']
export type BotPersona = Schemas['meta.BotResponse']
export type BoardPreset = Schemas['meta.BoardPresetResponse']
export type Skin = Schemas['skin.SkinResponse']
export type Shop = Schemas['shop.ShopResponse']
export type ShopItem = Schemas['shop.ItemResponse']
export type ShopKind = ShopItem['kind']
export type Game = Schemas['game.GameResponse']
export type GameSummary = Schemas['game.GameSummaryResponse']
export type Player = Schemas['game.PlayerResponse']
export type Move = Schemas['game.MoveResponse']
export type Tile = Schemas['game.TileResponse']
export type BoardTile = Schemas['game.BoardTileResponse']
export type Placement = Schemas['game.PlacementBody']
export type MoveBody = Schemas['game.MoveBody']
export type Preview = Schemas['game.PreviewResponse']
export type CreateGameBody = Schemas['game.CreateGameBody']
export type Assists = Schemas['game.AssistsBody']
export type Assist = Schemas['game.AssistResponse']
export type LevelSummary = Schemas['level.LevelSummaryResponse']
export type Level = Schemas['level.LevelResponse']
export type LevelAttempt = Schemas['level.AttemptResponse']
export type LevelRanking = Schemas['level.RankingResponse']
export type Medal = LevelSummary['medal']
export type BotLevel = NonNullable<Player['bot']>
export type GameState = Game['state']
export type Locale = Me['locale']

export interface List<T> {
  items: T[]
}
