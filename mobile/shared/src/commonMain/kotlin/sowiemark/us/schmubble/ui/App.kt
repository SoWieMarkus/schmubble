package sowiemark.us.schmubble.ui

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInHorizontally
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.slideOutHorizontally
import androidx.compose.animation.slideOutVertically
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.intl.Locale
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
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.i18n.textsFor
import sowiemark.us.schmubble.ui.kit.Icons
import sowiemark.us.schmubble.ui.kit.Motion
import sowiemark.us.schmubble.ui.kit.OverlayRoot
import sowiemark.us.schmubble.ui.kit.SchmubbleTheme
import sowiemark.us.schmubble.ui.screens.AccountScreen
import sowiemark.us.schmubble.ui.screens.AccountSection
import sowiemark.us.schmubble.ui.screens.CampaignScreen
import sowiemark.us.schmubble.ui.screens.DiagnosticsScreen
import sowiemark.us.schmubble.ui.screens.FriendsScreen
import sowiemark.us.schmubble.ui.screens.GameScreen
import sowiemark.us.schmubble.ui.screens.LevelScreen
import sowiemark.us.schmubble.ui.screens.OnlineGameScreen
import sowiemark.us.schmubble.ui.screens.LoginPrompt
import sowiemark.us.schmubble.ui.screens.NewGameScreen
import sowiemark.us.schmubble.ui.screens.NewOnlineGameScreen
import sowiemark.us.schmubble.ui.screens.PlayScreen
import sowiemark.us.schmubble.ui.screens.ProfileScreen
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

@Serializable private data object AccountRoute

/** The profile of another player. */
@Serializable private data class ProfileRoute(val username: String)

@Serializable private data object DiagnosticsRoute

private val tabs = listOf(PlayTab, LevelsTab, FriendsTab, ProfileTab, SettingsTab)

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

@Composable
private fun AppContent(graph: AppGraph) {
    val t = LocalTexts.current
    val nav = rememberNavController()
    val entry by nav.currentBackStackEntryAsState()
    val tab = entry?.destination?.tabIndex() ?: 0
    val badges by viewModel { BadgesViewModel(graph) }.badges.collectAsStateWithLifecycle()
    val loggedIn = graph.account.state.collectAsStateWithLifecycle().value is sowiemark.us.schmubble.account.AccountState.LoggedIn

    Box(Modifier.fillMaxSize()) {
        NavHost(
            nav,
            startDestination = PlayTab,
            modifier = Modifier.fillMaxSize(),
            enterTransition = {
                if (initialState.destination.tabIndex() >= 0 && targetState.destination.tabIndex() >= 0) fadeIn(Motion.tween(Motion.Fast))
                else slideInHorizontally(Motion.tween()) { it / 5 } + fadeIn(Motion.tween())
            },
            exitTransition = {
                if (initialState.destination.tabIndex() >= 0 && targetState.destination.tabIndex() >= 0) fadeOut(Motion.tween(Motion.Fast))
                else slideOutHorizontally(Motion.tween()) { -it / 10 } + fadeOut(Motion.tween(Motion.Fast))
            },
            popEnterTransition = { slideInHorizontally(Motion.tween()) { -it / 10 } + fadeIn(Motion.tween()) },
            popExitTransition = { slideOutHorizontally(Motion.tween()) { it / 5 } + fadeOut(Motion.tween(Motion.Fast)) },
        ) {
            composable<PlayTab> { entry ->
                val online = viewModel { OnlineGamesViewModel(graph) }
                val offline = viewModel { GamesViewModel(graph) }
                LaunchedEffect(entry, loggedIn) { if (loggedIn) online.refresh() }
                PlayScreen(
                    graph,
                    online,
                    offline,
                    onNewOnline = { nav.navigate(NewOnlineGameRoute) },
                    onNewOffline = { nav.navigate(NewGameRoute) },
                    onOnlineGame = { nav.navigate(OnlineGameRoute(it)) },
                    onOfflineGame = { nav.navigate(GameRoute(it)) },
                    onLogin = { nav.navigate(AccountRoute) },
                    onProfile = { nav.openTab(ProfileTab) },
                )
            }
            composable<LevelsTab> { entry ->
                val vm = viewModel { CampaignViewModel(graph) }
                // Played levels change their medals, and so does a sync.
                val synced by graph.sync.status.collectAsStateWithLifecycle()
                LaunchedEffect(entry, synced.lastSynced) { vm.refresh() }
                CampaignScreen(vm, onLevel = { language, number -> nav.navigate(LevelRoute(language, number)) })
            }
            composable<FriendsTab> { entry ->
                if (!loggedIn) {
                    LoginPrompt(t.friends, t.loginForFriends) { nav.navigate(AccountRoute) }
                } else {
                    val vm = viewModel { FriendsViewModel(graph) }
                    LaunchedEffect(entry) { vm.refresh() }
                    FriendsScreen(graph, vm, onProfile = { nav.navigate(ProfileRoute(it)) })
                }
            }
            composable<ProfileTab> {
                if (!loggedIn) {
                    LoginPrompt(t.profile, t.loginForProfile) { nav.navigate(AccountRoute) }
                } else {
                    val user = graph.account.user
                    ProfileScreen(graph, viewModel(key = "profile-me-${user?.id}") { ProfileViewModel(graph, null) }, onSettings = { nav.openTab(SettingsTab) }, onBack = null)
                }
            }
            composable<SettingsTab> {
                val account = viewModel { AccountViewModel(graph) }
                SettingsScreen(
                    graph,
                    viewModel(key = "settings-$loggedIn") { SettingsViewModel(graph) },
                    account = { AccountSection(graph, account, onLogin = { nav.navigate(AccountRoute) }) },
                    onDiagnostics = { nav.navigate(DiagnosticsRoute) },
                )
            }
            composable<LevelRoute> { entry ->
                val route = entry.toRoute<LevelRoute>()
                val vm = viewModel(key = "${route.language}-${route.number}") { LevelViewModel(graph, route.language, route.number) }
                // The ranking among friends changes once a move reached the server.
                val synced by graph.sync.status.collectAsStateWithLifecycle()
                LaunchedEffect(synced.lastSynced) { vm.loadRanking() }
                LevelScreen(
                    graph,
                    vm,
                    onNext = { nav.navigate(LevelRoute(route.language, route.number + 1)) { popUpTo<LevelsTab>() } },
                    onBack = { nav.popBackStack() },
                )
            }
            composable<NewGameRoute> {
                NewGameScreen(graph, viewModel { NewGameViewModel(graph) }, onStarted = { id -> nav.navigate(GameRoute(id)) { popUpTo<PlayTab>() } }, onBack = { nav.popBackStack() })
            }
            composable<GameRoute> { entry ->
                val id = entry.toRoute<GameRoute>().id
                GameScreen(graph, viewModel(key = "game-$id") { GameViewModel(graph, id) }, onBack = { nav.popBackStack() })
            }
            composable<NewOnlineGameRoute> {
                NewOnlineGameScreen(graph, viewModel { NewOnlineGameViewModel(graph) }, onStarted = { id -> nav.navigate(OnlineGameRoute(id)) { popUpTo<PlayTab>() } }, onBack = { nav.popBackStack() })
            }
            composable<OnlineGameRoute> { entry ->
                val id = entry.toRoute<OnlineGameRoute>().id
                OnlineGameScreen(graph, viewModel(key = "online-$id") { OnlineGameViewModel(graph, id) }, onBack = { nav.popBackStack() })
            }
            composable<AccountRoute> {
                AccountScreen(viewModel { AccountViewModel(graph) }, onBack = { nav.popBackStack() }, onDone = { nav.popBackStack() })
            }
            composable<ProfileRoute> { entry ->
                val username = entry.toRoute<ProfileRoute>().username
                ProfileScreen(graph, viewModel(key = "profile-$username") { ProfileViewModel(graph, username) }, onSettings = null, onBack = { nav.popBackStack() })
            }
            composable<DiagnosticsRoute> {
                DiagnosticsScreen(viewModel { DiagnosticsViewModel(graph) }, onBack = { nav.popBackStack() })
            }
        }

        AnimatedVisibility(
            visible = tab >= 0,
            modifier = Modifier.align(Alignment.BottomCenter),
            enter = slideInVertically(Motion.tween()) { it } + fadeIn(),
            exit = slideOutVertically(Motion.tween(Motion.Fast)) { it } + fadeOut(),
        ) {
            TabBar(
                items = listOf(
                    TabItem(Icons.Gamepad2, t.tabPlay, badges.games),
                    TabItem(Icons.LayoutGrid, t.levels),
                    TabItem(Icons.Users, t.friends, badges.friends),
                    TabItem(Icons.User, t.profile),
                    TabItem(Icons.Settings, t.settings),
                ),
                selected = tab,
                onSelect = { nav.openTab(tabs[it]) },
            )
        }
    }
}
