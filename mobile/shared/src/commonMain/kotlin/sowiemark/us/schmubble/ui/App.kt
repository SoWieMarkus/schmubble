package sowiemark.us.schmubble.ui

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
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

@Serializable private data object HomeRoute

@Serializable private data object CampaignRoute

@Serializable private data class LevelRoute(val language: String, val number: Int)

@Serializable private data object GamesRoute

@Serializable private data object NewGameRoute

@Serializable private data class GameRoute(val id: Long)

@Serializable private data object DiagnosticsRoute

@Serializable private data object AccountRoute

/** Entry point of the shared UI. */
@Composable
fun App(graph: AppGraph) {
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
                    LevelScreen(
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
                composable<AccountRoute> {
                    AccountScreen(viewModel { AccountViewModel(graph) })
                }
                composable<DiagnosticsRoute> {
                    DiagnosticsScreen(viewModel { DiagnosticsViewModel(graph) })
                }
            }
        }
    }
}

@Composable
private fun HomeScreen(graph: AppGraph, onAccount: () -> Unit, onCampaign: () -> Unit, onGames: () -> Unit, onDiagnostics: () -> Unit) {
    val account by graph.account.state.collectAsStateWithLifecycle()
    val sync by graph.sync.status.collectAsStateWithLifecycle()
    Column(
        modifier = Modifier.fillMaxSize().padding(24.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp, Alignment.CenterVertically),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Text("schmubble", style = MaterialTheme.typography.displaySmall)
        Text("Works offline: the campaign and games against bots.", style = MaterialTheme.typography.bodyMedium)
        AccountCard(account, sync, onClick = onAccount)
        Button(onClick = onCampaign, modifier = Modifier.fillMaxWidth()) { Text("Campaign") }
        Button(onClick = onGames, modifier = Modifier.fillMaxWidth()) { Text("Play against bots") }
        TextButton(onClick = onDiagnostics) { Text("Diagnostics") }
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
