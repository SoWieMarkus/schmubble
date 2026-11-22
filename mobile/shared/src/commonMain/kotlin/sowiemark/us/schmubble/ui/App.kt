package sowiemark.us.schmubble.ui

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.rememberNavController
import androidx.navigation.toRoute
import kotlinx.serialization.Serializable
import sowiemark.us.schmubble.AppGraph
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.text.intl.Locale
import coil3.ImageLoader
import coil3.compose.setSingletonImageLoaderFactory
import coil3.network.ktor3.KtorNetworkFetcherFactory
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.i18n.textsFor

@Serializable private data object HomeRoute

@Serializable private data object CampaignRoute

@Serializable private data class LevelRoute(val language: String, val number: Int)

@Serializable private data object GamesRoute

@Serializable private data object NewGameRoute

@Serializable private data class GameRoute(val id: Long)

@Serializable private data object DiagnosticsRoute

@Serializable private data object AccountRoute

@Serializable private data object OnlineGamesRoute

@Serializable private data object NewOnlineGameRoute

@Serializable private data class OnlineGameRoute(val id: Long)

@Serializable private data object FriendsRoute

/** A profile; the own one without a username. */
@Serializable private data class ProfileRoute(val username: String? = null)

@Serializable private data object SettingsRoute

/** Entry point of the shared UI. */
@Composable
fun App(graph: AppGraph) {
    // Avatars and skins come from the server through the HTTP client of the app.
    setSingletonImageLoaderFactory { context ->
        ImageLoader.Builder(context).components { add(KtorNetworkFetcherFactory(graph.httpClient)) }.build()
    }
    val chosen by graph.account.language.collectAsStateWithLifecycle()
    val texts = textsFor(chosen ?: Locale.current.language)
    CompositionLocalProvider(LocalTexts provides texts) { AppContent(graph) }
}

@Composable
private fun AppContent(graph: AppGraph) {
    SchmubbleTheme {
        Surface(modifier = Modifier.fillMaxSize(), color = MaterialTheme.colorScheme.background) {
            val nav = rememberNavController()
            NavHost(nav, startDestination = HomeRoute, modifier = Modifier.safeDrawingPadding()) {
                composable<HomeRoute> {
                    HomeScreen(
                        graph = graph,
                        onAccount = { nav.navigate(AccountRoute) },
                        onCampaign = { nav.navigate(CampaignRoute) },
                        onGames = { nav.navigate(GamesRoute) },
                        onOnline = { nav.navigate(if (graph.account.user != null) OnlineGamesRoute else AccountRoute) },
                        onFriends = { nav.navigate(if (graph.account.user != null) FriendsRoute else AccountRoute) },
                        onProfile = { nav.navigate(if (graph.account.user != null) ProfileRoute() else AccountRoute) },
                        onSettings = { nav.navigate(SettingsRoute) },
                        onDiagnostics = { nav.navigate(DiagnosticsRoute) },
                    )
                }
                composable<CampaignRoute> { entry ->
                    val vm = viewModel { CampaignViewModel(graph) }
                    // Played levels change their medals, and so does a sync.
                    val synced by graph.sync.status.collectAsStateWithLifecycle()
                    LaunchedEffect(entry, synced.lastSynced) { vm.refresh() }
                    CampaignScreen(vm, onLevel = { language, number -> nav.navigate(LevelRoute(language, number)) })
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
                        onNext = {
                            nav.navigate(LevelRoute(route.language, route.number + 1)) { popUpTo<CampaignRoute>() }
                        },
                        onBack = { nav.popBackStack() },
                    )
                }
                composable<GamesRoute> {
                    GamesScreen(viewModel { GamesViewModel(graph) }, onNewGame = { nav.navigate(NewGameRoute) }, onGame = { nav.navigate(GameRoute(it)) })
                }
                composable<NewGameRoute> {
                    NewGameScreen(viewModel { NewGameViewModel(graph) }) { id ->
                        nav.navigate(GameRoute(id)) { popUpTo<GamesRoute>() }
                    }
                }
                composable<GameRoute> { entry ->
                    val id = entry.toRoute<GameRoute>().id
                    GameScreen(viewModel(key = "game-$id") { GameViewModel(graph, id) })
                }
                composable<OnlineGamesRoute> { entry ->
                    val vm = viewModel { OnlineGamesViewModel(graph) }
                    LaunchedEffect(entry) { vm.refresh() }
                    OnlineGamesScreen(vm, onNewGame = { nav.navigate(NewOnlineGameRoute) }, onGame = { nav.navigate(OnlineGameRoute(it)) })
                }
                composable<NewOnlineGameRoute> {
                    NewOnlineGameScreen(viewModel { NewOnlineGameViewModel(graph) }) { id ->
                        nav.navigate(OnlineGameRoute(id)) { popUpTo<OnlineGamesRoute>() }
                    }
                }
                composable<OnlineGameRoute> { entry ->
                    val id = entry.toRoute<OnlineGameRoute>().id
                    OnlineGameScreen(viewModel(key = "online-$id") { OnlineGameViewModel(graph, id) })
                }
                composable<AccountRoute> {
                    AccountScreen(viewModel { AccountViewModel(graph) })
                }
                composable<FriendsRoute> { entry ->
                    val vm = viewModel { FriendsViewModel(graph) }
                    LaunchedEffect(entry) { vm.refresh() }
                    FriendsScreen(graph, vm, onProfile = { nav.navigate(ProfileRoute(it)) })
                }
                composable<ProfileRoute> { entry ->
                    val username = entry.toRoute<ProfileRoute>().username
                    ProfileScreen(graph, viewModel(key = "profile-$username") { ProfileViewModel(graph, username) }, onSettings = { nav.navigate(SettingsRoute) })
                }
                composable<SettingsRoute> {
                    SettingsScreen(graph, viewModel { SettingsViewModel(graph) })
                }
                composable<DiagnosticsRoute> {
                    DiagnosticsScreen(viewModel { DiagnosticsViewModel(graph) })
                }
            }
        }
    }
}

@Composable
private fun HomeScreen(
    graph: AppGraph,
    onAccount: () -> Unit,
    onCampaign: () -> Unit,
    onGames: () -> Unit,
    onOnline: () -> Unit,
    onFriends: () -> Unit,
    onProfile: () -> Unit,
    onSettings: () -> Unit,
    onDiagnostics: () -> Unit,
) {
    val t = LocalTexts.current
    val account by graph.account.state.collectAsStateWithLifecycle()
    val sync by graph.sync.status.collectAsStateWithLifecycle()
    Column(
        modifier = Modifier.fillMaxSize().padding(24.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp, Alignment.CenterVertically),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Text("schmubble", style = MaterialTheme.typography.displaySmall)
        Text(t.tagline, style = MaterialTheme.typography.bodyMedium)
        AccountCard(graph, account, sync, onClick = onAccount)
        Button(onClick = onOnline, modifier = Modifier.fillMaxWidth()) { Text(t.playOnline) }
        Button(onClick = onCampaign, modifier = Modifier.fillMaxWidth()) { Text(t.campaign) }
        Button(onClick = onGames, modifier = Modifier.fillMaxWidth()) { Text(t.playOffline) }
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            OutlinedButton(onClick = onFriends) { Text(t.friends) }
            OutlinedButton(onClick = onProfile) { Text(t.profile) }
            OutlinedButton(onClick = onSettings) { Text(t.settings) }
        }
        TextButton(onClick = onDiagnostics) { Text(t.diagnostics) }
    }
}

@Composable
private fun DiagnosticsScreen(viewModel: DiagnosticsViewModel) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    Column(
        modifier = Modifier.fillMaxSize().padding(16.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Text("schmubble", style = MaterialTheme.typography.headlineMedium)
        Text("Go core version ${state.coreVersion}", style = MaterialTheme.typography.bodyMedium)

        for (language in state.languages) {
            Card(modifier = Modifier.fillMaxWidth()) {
                Column(modifier = Modifier.padding(12.dp)) {
                    Text(language.code.uppercase(), style = MaterialTheme.typography.titleMedium)
                    Text("Dictionary ${language.dictionaryId}", fontFamily = FontFamily.Monospace)
                    Text("${language.levels} levels")
                }
            }
        }

        OutlinedTextField(
            value = state.serverUrl,
            onValueChange = viewModel::setServerUrl,
            label = { Text("Server") },
            singleLine = true,
            modifier = Modifier.fillMaxWidth(),
        )
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Button(onClick = viewModel::sync, enabled = !state.busy) { Text("Sync content") }
            Button(onClick = viewModel::solveFirstLevels, enabled = !state.busy) { Text("Solve level 1") }
            Button(onClick = viewModel::benchmarkJokers, enabled = !state.busy) { Text("Two jokers") }
            Button(onClick = viewModel::playBotGame, enabled = !state.busy) { Text("Bot game") }
        }
        if (state.busy) LinearProgressIndicator(modifier = Modifier.fillMaxWidth())

        LazyColumn(verticalArrangement = Arrangement.spacedBy(6.dp)) {
            items(state.log) { line ->
                Text(line, style = MaterialTheme.typography.bodySmall, fontFamily = FontFamily.Monospace)
            }
        }
    }
}
