package sowiemark.us.schmubble.ui

import androidx.compose.animation.EnterTransition
import androidx.compose.animation.ExitTransition
import androidx.compose.animation.AnimatedContentTransitionScope
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.dp
import androidx.lifecycle.Lifecycle
import androidx.navigation.NavBackStackEntry
import kotlinx.coroutines.flow.first
import androidx.navigation.NavGraphBuilder
import sowiemark.us.schmubble.ui.kit.Schmubble
import androidx.compose.animation.slideInHorizontally
import androidx.compose.animation.slideOutHorizontally
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.intl.Locale
import androidx.lifecycle.compose.LifecycleStartEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.navigation.NavDestination
import androidx.navigation.NavDestination.Companion.hasRoute
import androidx.navigation.NavGraph.Companion.findStartDestination
import androidx.navigation.NavHostController
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.currentBackStackEntryAsState
import androidx.navigation.compose.rememberNavController
import androidx.navigation.toRoute
import coil3.ImageLoader
import coil3.compose.setSingletonImageLoaderFactory
import coil3.network.ktor3.KtorNetworkFetcherFactory
import coil3.svg.SvgDecoder
import kotlinx.serialization.Serializable
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.account.AccountState
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.i18n.textsFor
import sowiemark.us.schmubble.ui.kit.Icons
import sowiemark.us.schmubble.ui.kit.LevelRing
import sowiemark.us.schmubble.online.PushNotifications
import sowiemark.us.schmubble.online.RealtimeEvent
import sowiemark.us.schmubble.ui.kit.LocalToaster
import sowiemark.us.schmubble.ui.kit.Toaster
import sowiemark.us.schmubble.ui.kit.Tone
import sowiemark.us.schmubble.ui.kit.Motion
import sowiemark.us.schmubble.ui.kit.OverlayRoot
import sowiemark.us.schmubble.ui.kit.SchmubbleTheme
import sowiemark.us.schmubble.ui.screens.AccountScreen
import sowiemark.us.schmubble.ui.screens.AccountSettingsScreen
import sowiemark.us.schmubble.ui.screens.AppAndSyncScreen
import sowiemark.us.schmubble.ui.screens.AppearanceScreen
import sowiemark.us.schmubble.ui.screens.ArchiveScreen
import sowiemark.us.schmubble.ui.screens.CampaignScreen
import sowiemark.us.schmubble.ui.screens.DailyChallengeScreen
import sowiemark.us.schmubble.ui.screens.DailyScreen
import sowiemark.us.schmubble.ui.screens.DiagnosticsScreen
import sowiemark.us.schmubble.ui.screens.FriendsScreen
import sowiemark.us.schmubble.ui.screens.GameScreen
import sowiemark.us.schmubble.ui.screens.LevelScreen
import sowiemark.us.schmubble.ui.screens.AnalysisScreen
import sowiemark.us.schmubble.ui.screens.OnlineGameScreen
import sowiemark.us.schmubble.ui.screens.LoginPrompt
import sowiemark.us.schmubble.ui.screens.NewGameScreen
import sowiemark.us.schmubble.ui.screens.NewOnlineGameScreen
import sowiemark.us.schmubble.ui.screens.PlayScreen
import sowiemark.us.schmubble.ui.screens.ProfileScreen
import sowiemark.us.schmubble.ui.screens.NotificationsScreen
import sowiemark.us.schmubble.ui.screens.SettingsScreen
import sowiemark.us.schmubble.ui.shell.TabBar
import sowiemark.us.schmubble.ui.shell.TabItem

// The tabs.
@Serializable private data object PlayTab

@Serializable private data object LevelsTab

@Serializable private data object FriendsTab

@Serializable private data object ProfileTab

@Serializable private data object SettingsTab

// Pages opened from a tab.
@Serializable private data class LevelRoute(val language: String, val number: Int)

@Serializable private data object NewGameRoute

@Serializable private data class GameRoute(val id: Long)

@Serializable private data object NewOnlineGameRoute

@Serializable private data class OnlineGameRoute(val id: Long)

@Serializable private data class AnalysisRoute(val id: Long, val online: Boolean)

@Serializable private data object ArchiveRoute

@Serializable private data object AccountRoute

/** The profile of another player. */
@Serializable private data class ProfileRoute(val username: String)

@Serializable private data object AccountSettingsRoute

@Serializable private data object AppearanceRoute

@Serializable private data object NotificationsRoute

@Serializable private data object AppAndSyncRoute

@Serializable private data object DiagnosticsRoute

@Serializable private data object DailyRoute

@Serializable private data class DailyChallengeRoute(val language: String, val date: String)

/** The page of a notification, see Path in internal/push. Null for pages this version does not know. */
private fun routeOf(path: String): Any? = when {
    path == "/daily" -> DailyRoute
    path.startsWith("/games/") -> path.removePrefix("/games/").toLongOrNull()?.let(::OnlineGameRoute)
    else -> null
}

/**
 * Gives a page an opaque background, so pages sliding over each other do not
 * show through. Tabs bring their [bottomBar] along: a page opened from a tab
 * slides over it, and on the way back the bar is already there.
 */
private inline fun <reified T : Any> NavGraphBuilder.screen(
    noinline bottomBar: (@Composable () -> Unit)? = null,
    noinline content: @Composable (NavBackStackEntry) -> Unit,
) {
    composable<T> { entry ->
        Box(Modifier.fillMaxSize().background(Schmubble.colors.bg)) {
            content(entry)
            if (bottomBar != null) Box(Modifier.align(Alignment.BottomCenter)) { bottomBar() }
        }
    }
}

/**
 * Runs [block] once the page has settled: navigation resumes an entry only
 * after its transition, so reloading does not make the transition stutter.
 */
@Composable
private fun WhenSettled(entry: NavBackStackEntry, vararg keys: Any?, block: suspend () -> Unit) {
    LaunchedEffect(entry, *keys) {
        entry.lifecycle.currentStateFlow.first { it.isAtLeast(Lifecycle.State.RESUMED) }
        block()
    }
}

/** Tabs switch at once, like the tabs of the platform; pages opened from a tab slide over it. */
private fun AnimatedContentTransitionScope<NavBackStackEntry>.betweenTabs(): Boolean =
    initialState.destination.tabIndex() >= 0 && targetState.destination.tabIndex() >= 0

private val pageSlide = tween<IntOffset>(Motion.Page, easing = Motion.PageEase)

private val tabs = listOf(PlayTab, LevelsTab, FriendsTab, ProfileTab, SettingsTab)

/** The tabs, by their index in [tabs], that need an account. */
private val accountTabs = setOf(2, 3)

private fun NavDestination.tabIndex(): Int = when {
    hasRoute(PlayTab::class) -> 0
    hasRoute(LevelsTab::class) -> 1
    hasRoute(FriendsTab::class) -> 2
    hasRoute(ProfileTab::class) -> 3
    hasRoute(SettingsTab::class) -> 4
    else -> -1
}

/**
 * Entry point of the shared UI. [onDarkTheme] tells the platform the theme,
 * so it can color the system bars.
 */
@Composable
fun App(graph: AppGraph, onDarkTheme: (Boolean) -> Unit = {}) {
    // Avatars and skins come from the server through the HTTP client of the app.
    setSingletonImageLoaderFactory { context ->
        ImageLoader.Builder(context).components {
            add(KtorNetworkFetcherFactory(graph.httpClient))
            add(SvgDecoder.Factory())
        }.build()
    }
    val chosen by graph.account.language.collectAsStateWithLifecycle()
    val theme by graph.account.theme.collectAsStateWithLifecycle()
    val dark = when (theme) {
        "dark" -> true
        "light" -> false
        else -> isSystemInDarkTheme()
    }
    LaunchedEffect(dark) { onDarkTheme(dark) }
    LifecycleStartEffect(Unit) {
        graph.realtime.foreground.value = true
        onStopOrDispose { graph.realtime.foreground.value = false }
    }
    CompositionLocalProvider(LocalTexts provides textsFor(chosen ?: Locale.current.language)) {
        SchmubbleTheme(dark) {
            OverlayRoot { AppContent(graph) }
        }
    }
}

private fun NavHostController.openTab(tab: Any) = navigate(tab) {
    popUpTo(graph.findStartDestination().id) { saveState = true }
    launchSingleTop = true
    restoreState = true
}

/** The view models of the settings. They live with the tab, so its pages and the start page show the same. */
private class SettingsModels(val settings: SettingsViewModel, val push: PushViewModel, val account: AccountViewModel)

@Composable
private fun settingsModels(graph: AppGraph, nav: NavHostController, entry: NavBackStackEntry): SettingsModels {
    val tab = remember(entry) { nav.getBackStackEntry<SettingsTab>() }
    // Not the state of the last login: that can be another account or server.
    val state by graph.account.state.collectAsStateWithLifecycle()
    val owner = "${graph.account.serverUrl}-${(state as? AccountState.LoggedIn)?.user?.id}"
    return SettingsModels(
        viewModel(tab, key = "settings-$owner") { SettingsViewModel(graph) },
        viewModel(tab, key = "push-$owner") { PushViewModel(graph) },
        viewModel(tab) { AccountViewModel(graph) },
    )
}

@Composable
private fun AppContent(graph: AppGraph) {
    val t = LocalTexts.current
    val nav = rememberNavController()
    val entry by nav.currentBackStackEntryAsState()
    val tab = entry?.destination?.tabIndex() ?: 0
    val badges by viewModel { BadgesViewModel(graph) }.badges.collectAsStateWithLifecycle()
    val loggedIn = graph.account.state.collectAsStateWithLifecycle().value is AccountState.LoggedIn

    // Friends and profile need an account, so their tabs only show once logged in.
    val shown = if (loggedIn) tabs.indices.toList() else tabs.indices.filter { it !in accountTabs }
    LaunchedEffect(loggedIn, tab) { if (!loggedIn && tab in accountTabs) nav.openTab(PlayTab) }

    // Levels played offline pay their XP once they reached the server.
    val synced by graph.sync.status.collectAsStateWithLifecycle()
    val toaster = LocalToaster.current
    // The browser came back without a login. Any screen can be open by then.
    val linkProblem by graph.linkProblem.collectAsStateWithLifecycle()
    LaunchedEffect(linkProblem) {
        linkProblem?.let {
            toaster.error(problemMessage(it)(t))
            graph.linkProblem.value = null
        }
    }
    val linked by graph.linked.collectAsStateWithLifecycle()
    LaunchedEffect(linked) {
        if (linked) {
            toaster.show(t.ssoLinked, Tone.Primary)
            graph.linked.value = false
        }
    }
    // A tapped notification opens its page above the first tab.
    val openedPath by graph.openedPath.collectAsStateWithLifecycle()
    LaunchedEffect(openedPath) {
        val route = openedPath?.let(::routeOf)
        if (route != null && loggedIn) nav.navigate(route) {
            popUpTo<PlayTab>()
            launchSingleTop = true
        }
        graph.openedPath.value = null
    }
    // Its notification is done once the player sees the page, however they got there.
    LifecycleStartEffect(entry) {
        val route = entry?.destination
        if (route?.hasRoute(OnlineGameRoute::class) == true) graph.push.cancel(PushNotifications.gameTag(entry!!.toRoute<OnlineGameRoute>().id))
        if (route?.hasRoute(DailyRoute::class) == true || route?.hasRoute(DailyChallengeRoute::class) == true) graph.push.cancel(PushNotifications.DAILY_TAG)
        onStopOrDispose { }
    }
    // Right after a level, the XP joins the toast of its result.
    LaunchedEffect(synced.lastSynced) {
        val xp = synced.xpEarned
        if (xp > 0 && !toaster.attach(Toaster.LevelResult, t.xpGained(xp))) toaster.show(t.xpEarned(xp), Tone.Primary)
        if (xp > 0) graph.progress.refresh()
    }

    // XP also comes with finished online games, and from other devices
    // while the connection was closed.
    if (loggedIn) LaunchedEffect(Unit) {
        graph.realtime.events.collect { event ->
            if (event.type == RealtimeEvent.CONNECTED) graph.sendLanguage()
            if (event.type == "game.finished" || event.type == RealtimeEvent.CONNECTED) graph.progress.request()
        }
    }
    val progress by graph.progress.progress.collectAsStateWithLifecycle()
    val levelUp by graph.progress.levelUp.collectAsStateWithLifecycle()
    val completedEvents by graph.eventAwards.waiting.collectAsStateWithLifecycle()

    // The tab shown before, the indicator of the tab bar slides from there.
    var lastTab by remember { mutableIntStateOf(0) }
    LaunchedEffect(tab) { if (tab >= 0) lastTab = tab }
    val tabBar: @Composable (Int) -> Unit = { selected ->
        val items = listOf(
            TabItem(Icons.Gamepad2, t.tabPlay, badges.games),
            TabItem(Icons.LayoutGrid, t.levels),
            TabItem(Icons.Users, t.friends, badges.friends),
            // The level of the player, filling up towards the next one.
            TabItem(Icons.User, t.profile, content = progress?.let { p -> { ink -> LevelRing(p.level, p.share, size = 24.dp, ink = ink) } }),
            TabItem(Icons.Settings, t.settings),
        )
        TabBar(
            items = shown.map { items[it] },
            selected = shown.indexOf(selected),
            from = shown.indexOf(lastTab).coerceAtLeast(0),
            onSelect = { nav.openTab(tabs[shown[it]]) },
        )
    }

    Box(Modifier.fillMaxSize()) {
        NavHost(
            nav,
            startDestination = PlayTab,
            modifier = Modifier.fillMaxSize(),
            // A new page slides in over the old one, which moves a little to the
            // side; back reverses it.
            enterTransition = {
                if (betweenTabs()) EnterTransition.None
                else slideInHorizontally(pageSlide) { it }
            },
            exitTransition = {
                if (betweenTabs()) ExitTransition.None
                else slideOutHorizontally(pageSlide) { -it / 4 }
            },
            popEnterTransition = {
                if (betweenTabs()) EnterTransition.None
                else slideInHorizontally(pageSlide) { -it / 4 }
            },
            popExitTransition = {
                if (betweenTabs()) ExitTransition.None
                else slideOutHorizontally(pageSlide) { it }
            },
        ) {
            screen<PlayTab>(bottomBar = { tabBar(0) }) { entry ->
                val online = viewModel { OnlineGamesViewModel(graph) }
                val offline = viewModel { GamesViewModel(graph) }
                val daily = viewModel { DailyViewModel(graph) }
                WhenSettled(entry, loggedIn) { if (loggedIn) { online.refresh(); daily.refresh() } }
                PlayScreen(
                    graph,
                    online,
                    offline,
                    daily,
                    onDaily = { nav.navigate(DailyRoute) },
                    onNewOnline = { nav.navigate(NewOnlineGameRoute) },
                    onNewOffline = { nav.navigate(NewGameRoute) },
                    onOnlineGame = { nav.navigate(OnlineGameRoute(it)) },
                    onOfflineGame = { nav.navigate(GameRoute(it)) },
                    onLogin = { nav.navigate(AccountRoute) },
                    onProfile = { nav.openTab(ProfileTab) },
                    onArchive = { nav.navigate(ArchiveRoute) },
                )
            }
            screen<ArchiveRoute> { entry ->
                val archive = viewModel { ArchiveViewModel(graph) }
                val offline = viewModel { GamesViewModel(graph) }
                // Coming back from a game reloads, so a game that just ended shows up.
                WhenSettled(entry, loggedIn) { if (loggedIn) archive.refresh() }
                ArchiveScreen(
                    graph,
                    archive,
                    offline,
                    onOnlineGame = { nav.navigate(OnlineGameRoute(it)) },
                    onOfflineGame = { nav.navigate(GameRoute(it)) },
                    onBack = { nav.popBackStack() },
                )
            }
            screen<LevelsTab>(bottomBar = { tabBar(1) }) { entry ->
                val vm = viewModel { CampaignViewModel(graph) }
                // Played levels change their medals, and so does a sync.
                val synced by graph.sync.status.collectAsStateWithLifecycle()
                WhenSettled(entry, synced.lastSynced) { vm.refresh() }
                CampaignScreen(graph, vm, onLevel = { language, number -> nav.navigate(LevelRoute(language, number)) })
            }
            screen<FriendsTab>(bottomBar = { tabBar(2) }) { entry ->
                if (!loggedIn) {
                    LoginPrompt(t.friends, t.loginForFriends) { nav.navigate(AccountRoute) }
                } else {
                    val vm = viewModel { FriendsViewModel(graph) }
                    WhenSettled(entry) { vm.refresh() }
                    FriendsScreen(graph, vm, onProfile = { nav.navigate(ProfileRoute(it)) })
                }
            }
            screen<ProfileTab>(bottomBar = { tabBar(3) }) { entry ->
                if (!loggedIn) {
                    LoginPrompt(t.profile, t.loginForProfile) { nav.navigate(AccountRoute) }
                } else {
                    val user = graph.account.user
                    val vm = viewModel(key = "profile-me-${user?.id}") { ProfileViewModel(graph, null) }
                    // Coming back to the tab shows the XP earned meanwhile.
                    WhenSettled(entry) { vm.refresh() }
                    ProfileScreen(graph, vm, onSettings = { nav.openTab(SettingsTab) }, onBack = null)
                }
            }
            screen<SettingsTab>(bottomBar = { tabBar(4) }) { entry ->
                val models = settingsModels(graph, nav, entry)
                WhenSettled(entry, models.settings) { models.settings.refresh(); if (loggedIn) models.push.refresh() }
                SettingsScreen(
                    graph,
                    models.settings,
                    models.push,
                    models.account,
                    onLogin = { nav.navigate(AccountRoute) },
                    onAccount = { nav.navigate(AccountSettingsRoute) },
                    onAppearance = { nav.navigate(AppearanceRoute) },
                    onNotifications = { nav.navigate(NotificationsRoute) },
                    onApp = { nav.navigate(AppAndSyncRoute) },
                )
            }
            screen<AccountSettingsRoute> { entry ->
                val settings = settingsModels(graph, nav, entry).settings
                WhenSettled(entry) { settings.refresh() }
                AccountSettingsScreen(settings, onBack = { nav.popBackStack<SettingsTab>(inclusive = false) })
            }
            screen<AppearanceRoute> { entry ->
                AppearanceScreen(graph, settingsModels(graph, nav, entry).settings, onBack = { nav.popBackStack() })
            }
            screen<NotificationsRoute> { entry ->
                val push = settingsModels(graph, nav, entry).push
                WhenSettled(entry) { push.refresh() }
                LaunchedEffect(loggedIn) { if (!loggedIn) nav.popBackStack<SettingsTab>(inclusive = false) }
                NotificationsScreen(push, onBack = { nav.popBackStack() })
            }
            screen<AppAndSyncRoute> { entry ->
                AppAndSyncScreen(
                    graph,
                    settingsModels(graph, nav, entry).account,
                    onDiagnostics = { nav.navigate(DiagnosticsRoute) },
                    onBack = { nav.popBackStack() },
                )
            }
            screen<LevelRoute> { entry ->
                val route = entry.toRoute<LevelRoute>()
                val vm = viewModel(key = "${route.language}-${route.number}") { LevelViewModel(graph, route.language, route.number) }
                // The ranking among friends changes once a move reached the server.
                val synced by graph.sync.status.collectAsStateWithLifecycle()
                LaunchedEffect(synced.lastSynced) { vm.loadRanking() }
                LevelScreen(
                    graph,
                    vm,
                    onNext = { next -> nav.navigate(LevelRoute(route.language, next)) { popUpTo<LevelsTab>() } },
                    onBack = { nav.popBackStack() },
                )
            }
            screen<NewGameRoute> {
                NewGameScreen(graph, viewModel { NewGameViewModel(graph) }, onStarted = { id -> nav.navigate(GameRoute(id)) { popUpTo<PlayTab>() } }, onBack = { nav.popBackStack() })
            }
            screen<GameRoute> { entry ->
                val id = entry.toRoute<GameRoute>().id
                GameScreen(graph, viewModel(key = "game-$id") { GameViewModel(graph, id) }, onAnalysis = { nav.navigate(AnalysisRoute(id, online = false)) }, onBack = { nav.popBackStack() })
            }
            screen<NewOnlineGameRoute> {
                NewOnlineGameScreen(graph, viewModel { NewOnlineGameViewModel(graph) }, onStarted = { id -> nav.navigate(OnlineGameRoute(id)) { popUpTo<PlayTab>() } }, onBack = { nav.popBackStack() })
            }
            screen<OnlineGameRoute> { entry ->
                val id = entry.toRoute<OnlineGameRoute>().id
                OnlineGameScreen(graph, viewModel(key = "online-$id") { OnlineGameViewModel(graph, id) }, onAnalysis = { nav.navigate(AnalysisRoute(id, online = true)) }, onBack = { nav.popBackStack() })
            }
            screen<AnalysisRoute> { entry ->
                val route = entry.toRoute<AnalysisRoute>()
                AnalysisScreen(graph, viewModel(key = "analysis-${route.online}-${route.id}") { AnalysisViewModel(graph, route.id, route.online) }, onBack = { nav.popBackStack() })
            }
            screen<AccountRoute> {
                AccountScreen(viewModel { AccountViewModel(graph) }, onBack = { nav.popBackStack() }, onDone = { nav.popBackStack() })
            }
            screen<ProfileRoute> { entry ->
                val username = entry.toRoute<ProfileRoute>().username
                ProfileScreen(graph, viewModel(key = "profile-$username") { ProfileViewModel(graph, username) }, onSettings = null, onBack = { nav.popBackStack() })
            }
            screen<DailyRoute> {
                DailyScreen(
                    graph,
                    viewModel { DailyViewModel(graph) },
                    onChallenge = { language, date -> nav.navigate(DailyChallengeRoute(language, date)) },
                    onBack = { nav.popBackStack() },
                )
            }
            screen<DailyChallengeRoute> { entry ->
                val route = entry.toRoute<DailyChallengeRoute>()
                DailyChallengeScreen(
                    graph,
                    viewModel(key = "daily-${route.language}-${route.date}") { DailyChallengeViewModel(graph, route.language, route.date) },
                    onBack = { nav.popBackStack() },
                )
            }
            screen<DiagnosticsRoute> {
                DiagnosticsScreen(viewModel { DiagnosticsViewModel(graph) }, onBack = { nav.popBackStack() })
            }
        }
        // One celebration at a time, a completed event comes first.
        EventOverlay(graph, completedEvents.firstOrNull(), onDismiss = graph.eventAwards::dismiss)
        LevelUpOverlay(graph, levelUp.takeIf { completedEvents.isEmpty() }, onDismiss = graph.progress::dismissLevelUp)
    }
}
