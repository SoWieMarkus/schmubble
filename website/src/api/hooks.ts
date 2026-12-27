import {
  type QueryClient,
  skipToken,
  useMutation,
  useQueries,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query'

import { ApiError, api, query } from './client'
import type {
  Assist,
  Avatar,
  AuthConfig,
  BoardPreset,
  BotPersona,
  CreateGameBody,
  DailyAttempt,
  DailyCalendar,
  DailyChallenge,
  Emote,
  DailyOverview,
  DailyRanking,
  FriendOverview,
  Game,
  GameSummary,
  Language,
  Level,
  LevelAttempt,
  LevelRanking,
  LevelSummary,
  List,
  Locale,
  Me,
  Move,
  MoveAnalysis,
  MoveBody,
  Placement,
  Preview,
  Profile,
  Progress,
  Session,
  SignInMethods,
  Skin,
  SSOStart,
} from './types'

export const keys = {
  authConfig: ['auth-config'] as const,
  me: ['me'] as const,
  sessions: ['sessions'] as const,
  signInMethods: ['sign-in-methods'] as const,
  push: ['push'] as const,
  languages: ['languages'] as const,
  avatars: ['avatars'] as const,
  skins: ['skins'] as const,
  progress: ['progress'] as const,
  bots: ['bots'] as const,
  boards: ['boards'] as const,
  friends: ['friends'] as const,
  users: ['users'] as const,
  profile: (username: string) => ['users', 'profile', username.toLowerCase()] as const,
  search: (q: string) => ['users', 'search', q] as const,
  games: ['games'] as const,
  gameList: (filter: 'active' | 'finished') => ['games', 'list', filter] as const,
  gameDetails: ['games', 'detail'] as const,
  game: (id: number) => ['games', 'detail', id] as const,
  moves: (id: number) => ['games', 'moves', id] as const,
  /** Not below games: a move of a finished game never changes. */
  moveAnalysis: (id: number, turn: number) => ['analysis', id, turn] as const,
  assist: (id: number, version: number) => ['games', 'assist', id, version] as const,
  levels: ['levels'] as const,
  levelList: (language: string) => ['levels', 'list', language] as const,
  level: (language: string, number: number) => ['levels', 'detail', language, number] as const,
  levelFriends: (language: string, number: number) =>
    ['levels', 'friends', language, number] as const,
  daily: ['daily'] as const,
  dailyOverview: ['daily', 'overview'] as const,
  dailyCalendars: ['daily', 'calendar'] as const,
  dailyCalendar: (month: string) => ['daily', 'calendar', month] as const,
  dailyChallenge: (language: string, date: string) =>
    ['daily', 'challenge', language, date] as const,
  dailyFriends: (language: string, date: string) => ['daily', 'friends', language, date] as const,
}

// ------------------------------------------------------------------- auth --

export function useAuthConfig() {
  return useQuery({
    queryKey: keys.authConfig,
    queryFn: () => api<AuthConfig>('/auth/config'),
    staleTime: Infinity,
  })
}

/** The logged in user, or null when there is no session. */
export function useMe() {
  return useQuery({
    queryKey: keys.me,
    queryFn: async () => {
      try {
        return await api<Me>('/account', { allowUnauthorized: true })
      } catch (err) {
        if (err instanceof ApiError && err.status === 401) return null
        throw err
      }
    },
    staleTime: 5 * 60_000,
    retry: false,
  })
}

/** The logged in user inside pages behind the login gate. */
export function useCurrentUser(): Me {
  const { data } = useMe()
  if (!data) throw new Error('useCurrentUser outside of the login gate')
  return data
}

export function useLogin() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: { username: string; password: string }) =>
      api<Me>('/auth/login', { method: 'POST', body, allowUnauthorized: true }),
    onSuccess: (me) => {
      qc.clear()
      qc.setQueryData(keys.me, me)
    },
  })
}

export function useRegister() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: {
      username: string
      password: string
      displayName?: string
      locale?: Locale
    }) => api<Me>('/auth/register', { method: 'POST', body, allowUnauthorized: true }),
    onSuccess: (me) => {
      qc.clear()
      qc.setQueryData(keys.me, me)
    },
  })
}

/**
 * Leaves the site for the login provider, to log in or to link the account.
 * The server sends the user back to the current page, with `ssoError` in the
 * query when it did not work.
 */
export function useSSO(path: '/auth/sso' | '/account/sso') {
  return useMutation({
    mutationFn: (locale: Locale) => {
      const { pathname, search, hash } = window.location
      return api<SSOStart>(path, {
        method: 'POST',
        body: { returnTo: pathname + search + hash, locale },
      })
    },
    onSuccess: ({ url }) => window.location.assign(url),
  })
}

/** How the logged in user can log in. */
export function useSignInMethods() {
  return useQuery({
    queryKey: keys.signInMethods,
    queryFn: () => api<SignInMethods>('/account/sign-in-methods'),
    // Shown without a connection too, like the other settings.
    gcTime: Infinity,
  })
}

export function useUnlinkSSO() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: () => api<void>('/account/sso', { method: 'DELETE' }),
    onSuccess: () => qc.invalidateQueries({ queryKey: keys.signInMethods }),
  })
}

export function useLogout() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: () => api<void>('/auth/logout', { method: 'POST', allowUnauthorized: true }),
    onSettled: () => {
      qc.clear()
      qc.setQueryData(keys.me, null)
    },
  })
}

// ---------------------------------------------------------------- account --

export function useUpdateProfile() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: { displayName: string; avatar: string; locale: Locale }) =>
      api<Me>('/account/profile', { method: 'PUT', body }),
    onSuccess: (me) => {
      qc.setQueryData(keys.me, me)
      void qc.invalidateQueries({ queryKey: keys.users })
    },
  })
}

/** All tile skins and whether the logged in user has unlocked them. */
export function useSkins() {
  return useQuery({
    queryKey: keys.skins,
    queryFn: () => api<List<Skin>>('/account/skins'),
    select: (d) => d.items,
  })
}

export function useSelectSkin() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (skin: string) => api<Me>('/account/skin', { method: 'PUT', body: { skin } }),
    onSuccess: (me) => {
      qc.setQueryData(keys.me, me)
      void qc.invalidateQueries({ queryKey: keys.users })
      void qc.invalidateQueries({ queryKey: keys.games })
    },
  })
}

/** The XP and level of the logged in user and what each level unlocks. */
export function useProgress() {
  return useQuery({
    queryKey: keys.progress,
    queryFn: () => api<Progress>('/progress'),
  })
}

/** Reloads everything that depends on the XP of the logged in user. */
export function invalidateProgress(qc: ReturnType<typeof useQueryClient>) {
  void qc.invalidateQueries({ queryKey: keys.me })
  void qc.invalidateQueries({ queryKey: keys.progress })
  void qc.invalidateQueries({ queryKey: keys.skins })
}

export function useChangePassword() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: { currentPassword: string; newPassword: string }) =>
      api<void>('/account/password', { method: 'PUT', body }),
    onSuccess: () =>
      Promise.all([
        qc.invalidateQueries({ queryKey: keys.sessions }),
        qc.invalidateQueries({ queryKey: keys.signInMethods }),
      ]),
  })
}

export function useSessions() {
  return useQuery({
    queryKey: keys.sessions,
    queryFn: () => api<List<Session>>('/account/sessions'),
    select: (d) => d.items,
    gcTime: Infinity,
  })
}

export function useRevokeSession() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => api<void>(`/account/sessions/${id}`, { method: 'DELETE' }),
    onSuccess: () => void qc.invalidateQueries({ queryKey: keys.sessions }),
  })
}

export function useDeleteAccount() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (password: string) =>
      api<void>('/account/delete', { method: 'POST', body: { password } }),
    onSuccess: () => {
      qc.clear()
      qc.setQueryData(keys.me, null)
    },
  })
}

// ------------------------------------------------------------------- meta --

export function useLanguages() {
  return useQuery({
    queryKey: keys.languages,
    queryFn: () => api<List<Language>>('/languages'),
    select: (d) => d.items,
    staleTime: Infinity,
  })
}

/** Board presets a new game can be played on, the default first. */
export function useBoards() {
  return useQuery({
    queryKey: keys.boards,
    queryFn: () => api<List<BoardPreset>>('/boards'),
    select: (d) => d.items,
    staleTime: Infinity,
  })
}

/** Bots that can be invited right now, named as their personas for the
 * game language; seasonal ones come and go. */
export function useBots(language: string) {
  return useQuery({
    queryKey: [...keys.bots, language],
    queryFn: () => api<List<BotPersona>>(`/bots?language=${encodeURIComponent(language)}`),
    select: (d) => d.items,
    staleTime: 60 * 60 * 1000,
  })
}

export function useAvatars() {
  return useQuery({
    queryKey: keys.avatars,
    queryFn: () => api<List<Avatar>>('/avatars'),
    select: (d) => d.items.map((a) => a.name),
    staleTime: Infinity,
  })
}

// ------------------------------------------------------- users & friends --

export function useProfile(username: string) {
  return useQuery({
    queryKey: keys.profile(username),
    queryFn: () => api<Profile>(`/users/${encodeURIComponent(username)}`),
  })
}

export function useUserSearch(q: string) {
  const trimmed = q.trim()
  return useQuery({
    queryKey: keys.search(trimmed),
    queryFn: ({ signal }) => api<List<Profile>>(`/users${query({ q: trimmed })}`, { signal }),
    select: (d) => d.items,
    enabled: trimmed.length >= 2,
    placeholderData: (prev) => prev,
  })
}

export function useFriends() {
  return useQuery({
    queryKey: keys.friends,
    queryFn: () => api<FriendOverview>('/friends'),
  })
}

function useInvalidateFriends() {
  const qc = useQueryClient()
  return () => {
    void qc.invalidateQueries({ queryKey: keys.friends })
    void qc.invalidateQueries({ queryKey: keys.users })
  }
}

export function useSendFriendRequest() {
  const invalidate = useInvalidateFriends()
  return useMutation({
    mutationFn: (username: string) =>
      api<{ relation: 'outgoing' | 'friends' }>('/friends/requests', {
        method: 'POST',
        body: { username },
      }),
    onSuccess: invalidate,
  })
}

export function useAcceptFriend() {
  const invalidate = useInvalidateFriends()
  return useMutation({
    mutationFn: (userId: number) =>
      api<void>(`/friends/requests/${userId}/accept`, { method: 'POST' }),
    onSuccess: invalidate,
  })
}

/** Declines a request, cancels my own or ends a friendship. */
export function useRemoveFriend() {
  const invalidate = useInvalidateFriends()
  return useMutation({
    mutationFn: (userId: number) => api<void>(`/friends/${userId}`, { method: 'DELETE' }),
    onSuccess: invalidate,
  })
}

// ------------------------------------------------------------------ games --

export function useGames(filter: 'active' | 'finished') {
  return useQuery({
    queryKey: keys.gameList(filter),
    queryFn: () => api<List<GameSummary>>(`/games${query({ filter })}`),
    select: (d) => d.items,
  })
}

export function useGame(id: number) {
  return useQuery({
    queryKey: keys.game(id),
    queryFn: () => api<Game>(`/games/${id}`),
  })
}

export function useMoves(id: number, enabled = true) {
  return useQuery({
    queryKey: keys.moves(id),
    queryFn: () => api<List<Move>>(`/games/${id}/moves`),
    select: (d) => d.items,
    enabled,
  })
}

/**
 * The analyses of the moves at [turns] of a finished game, by turn. The one at
 * [current] loads first, the others one after another: the server solves a
 * position for each, so they must not all be asked for at once.
 */
export function useMoveAnalyses(id: number, turns: number[], current: number) {
  const qc = useQueryClient()
  const next = turns.find((turn) => {
    const status = qc.getQueryState(keys.moveAnalysis(id, turn))?.status
    return status === undefined || status === 'pending'
  })
  const results = useQueries({
    queries: turns.map((turn) => ({
      queryKey: keys.moveAnalysis(id, turn),
      queryFn: () => api<MoveAnalysis>(`/games/${id}/moves/${turn}/analysis`),
      enabled: turn === current || turn === next,
      staleTime: Infinity,
    })),
  })
  return new Map(turns.map((turn, i) => [turn, results[i]]))
}

/**
 * The help for my turn in a game with assists. A position is a game version,
 * so the answer never goes stale.
 */
export function useAssist(id: number, version: number, enabled: boolean) {
  return useQuery({
    queryKey: keys.assist(id, version),
    queryFn: () => api<Assist>(`/games/${id}/assist`),
    enabled,
    staleTime: Infinity,
    retry: false,
  })
}

export function useCreateGame() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: CreateGameBody) => api<{ id: number }>('/games', { method: 'POST', body }),
    onSuccess: () => void qc.invalidateQueries({ queryKey: keys.games }),
  })
}

/** Accept, decline or cancel: all answer with the new game state. */
export function useGameAction(action: 'accept' | 'decline' | 'cancel') {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => api<Game>(`/games/${id}/${action}`, { method: 'POST' }),
    onSuccess: (game) => {
      qc.setQueryData(keys.game(game.id), game)
      void qc.invalidateQueries({ queryKey: keys.games })
    },
  })
}

export function usePlay(id: number) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: MoveBody) => api<Game>(`/games/${id}/moves`, { method: 'POST', body }),
    onSuccess: (game) => {
      qc.setQueryData(keys.game(id), game)
      void qc.invalidateQueries({ queryKey: keys.games })
    },
  })
}

/** Sends an emote to the other players. It is not stored, so nothing to refetch. */
export function useSendEmote(id: number) {
  return useMutation({
    mutationFn: (emote: Emote) =>
      api<void>(`/games/${id}/emote`, { method: 'POST', body: { emote } }),
  })
}

export function previewMove(id: number, placements: Placement[], signal?: AbortSignal) {
  return api<Preview>(`/games/${id}/preview`, { method: 'POST', body: { placements }, signal })
}

// ----------------------------------------------------------------- levels --

/** Single player levels of a language with my best move in each. */
export function useLevels(language: string) {
  return useQuery({
    queryKey: keys.levelList(language),
    queryFn: () => api<List<LevelSummary>>(`/levels/${encodeURIComponent(language)}`),
    select: (d) => d.items,
    enabled: language !== '',
  })
}

export function useLevel(language: string, number: number) {
  return useQuery({
    queryKey: keys.level(language, number),
    queryFn: () => api<Level>(`/levels/${encodeURIComponent(language)}/${number}`),
  })
}

/** Plays a move in a level. The response carries the medal and my new best. */
export function useLevelAttempt(language: string, number: number) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (placements: Placement[]) =>
      api<LevelAttempt>(`/levels/${encodeURIComponent(language)}/${number}/attempts`, {
        method: 'POST',
        body: { placements },
      }),
    onSuccess: (attempt) => {
      qc.setQueryData<Level>(keys.level(language, number), (old) =>
        old ? { ...old, best: attempt.best, medal: attempt.best.medal } : old,
      )
      void qc.invalidateQueries({ queryKey: keys.levelList(language) })
      void qc.invalidateQueries({ queryKey: keys.levelFriends(language, number) })
      if (attempt.xpEarned > 0) invalidateProgress(qc)
    },
  })
}

/** My best score and those of my friends in a level, best first. */
export function useLevelFriends(language: string, number: number) {
  return useQuery({
    queryKey: keys.levelFriends(language, number),
    queryFn: () =>
      api<List<LevelRanking>>(`/levels/${encodeURIComponent(language)}/${number}/friends`),
    select: (d) => d.items,
  })
}

export function previewLevelMove(
  language: string,
  number: number,
  placements: Placement[],
  signal?: AbortSignal,
) {
  return api<Preview>(`/levels/${encodeURIComponent(language)}/${number}/preview`, {
    method: 'POST',
    body: { placements },
    signal,
  })
}

// ------------------------------------------------------------------ daily --

const dailyPath = (language: string, date: string) =>
  `/daily/${encodeURIComponent(language)}/${encodeURIComponent(date)}`

/** XP the days that are over paid, as shown in an overview. */
function paidXP(o?: DailyOverview): number | undefined {
  return o?.yesterday.reduce((n, c) => n + (c.xpEarned ?? 0), 0)
}

async function loadDaily(qc: QueryClient): Promise<DailyOverview> {
  const before = qc.getQueryData<DailyOverview>(keys.dailyOverview)
  const overview = await api<DailyOverview>('/daily')
  // Loading the overview pays the XP of the days that are over.
  if ((paidXP(overview) ?? 0) > 0 && paidXP(overview) !== paidXP(before)) invalidateProgress(qc)
  return overview
}

/** Today's and yesterday's daily challenges, my streak and the events around today. */
export function useDaily() {
  const qc = useQueryClient()
  return useQuery({
    queryKey: keys.dailyOverview,
    queryFn: () => loadDaily(qc),
    // A new day starts at midnight UTC.
    refetchInterval: 5 * 60_000,
  })
}

/** The daily overview as other places loaded it, never loads it itself. */
export function useCachedDaily() {
  return useQuery<DailyOverview>({ queryKey: keys.dailyOverview, queryFn: skipToken })
}

/**
 * A move completed events: loads them and marks them as just awarded, like an
 * overview that awards a skin itself, so EventCelebration notices them.
 */
async function noticeAwards(qc: QueryClient, skins: string[]) {
  const overview = await qc.fetchQuery({
    queryKey: keys.dailyOverview,
    queryFn: () => loadDaily(qc),
    staleTime: 0,
  })
  qc.setQueryData<DailyOverview>(keys.dailyOverview, {
    ...overview,
    events: overview.events.map((e) =>
      e.skin && skins.includes(e.skin) ? Object.assign({}, e, { justAwarded: true }) : e,
    ),
  })
}

/** The challenges of a month (YYYY-MM) up to today in every language, with my scores. */
export function useDailyCalendar(month: string) {
  return useQuery({
    queryKey: keys.dailyCalendar(month),
    queryFn: () => api<DailyCalendar>(`/daily/calendar?month=${encodeURIComponent(month)}`),
    // Keeps the day of the first challenge while another month loads.
    placeholderData: (prev) => prev,
  })
}

/** A daily challenge. Days that are over come with the solution and my standing. */
export function useDailyChallenge(language: string, date: string) {
  return useQuery({
    queryKey: keys.dailyChallenge(language, date),
    queryFn: () => api<DailyChallenge>(dailyPath(language, date)),
  })
}

/** Plays a move in today's challenge. The response has my score and best, no rating. */
export function useDailyAttempt(language: string, date: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (placements: Placement[]) =>
      api<DailyAttempt>(`${dailyPath(language, date)}/attempts`, {
        method: 'POST',
        body: { placements },
      }),
    onSuccess: (attempt) => {
      qc.setQueryData<DailyChallenge>(keys.dailyChallenge(language, date), (old) =>
        old ? { ...old, best: attempt.best } : old,
      )
      void qc.invalidateQueries({ queryKey: keys.dailyOverview })
      void qc.invalidateQueries({ queryKey: keys.dailyCalendars })
      void qc.invalidateQueries({ queryKey: keys.users })
      if (attempt.awarded.length > 0) {
        void qc.invalidateQueries({ queryKey: keys.skins })
        // Offline right after the move: the skin is there, only the animation is missed.
        noticeAwards(qc, attempt.awarded).catch(() => undefined)
      }
    },
  })
}

/** Ranking among friends in a challenge whose day is over. */
export function useDailyFriends(language: string, date: string, enabled: boolean) {
  return useQuery({
    queryKey: keys.dailyFriends(language, date),
    queryFn: () => api<List<DailyRanking>>(`${dailyPath(language, date)}/friends`),
    select: (d) => d.items,
    enabled,
  })
}

export function previewDailyMove(
  language: string,
  date: string,
  placements: Placement[],
  signal?: AbortSignal,
) {
  return api<Preview>(`${dailyPath(language, date)}/preview`, {
    method: 'POST',
    body: { placements },
    signal,
  })
}
