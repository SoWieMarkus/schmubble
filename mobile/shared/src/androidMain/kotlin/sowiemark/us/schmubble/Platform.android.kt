package sowiemark.us.schmubble

import android.content.Context
import app.cash.sqldelight.driver.android.AndroidSqliteDriver
import app.cash.sqldelight.db.SqlDriver
import io.ktor.client.HttpClient
import io.ktor.client.engine.okhttp.OkHttp
import sowiemark.us.schmubble.db.SchmubbleDatabase

/** The database of the app in its private storage. */
fun androidDatabaseDriver(context: Context): SqlDriver =
    AndroidSqliteDriver(SchmubbleDatabase.Schema, context, "schmubble.db")

/** The HTTP client of the app. */
fun androidHttpClient(): HttpClient = HttpClient(OkHttp)
