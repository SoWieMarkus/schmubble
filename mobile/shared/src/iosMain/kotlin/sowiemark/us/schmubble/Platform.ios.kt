package sowiemark.us.schmubble

import app.cash.sqldelight.db.SqlDriver
import app.cash.sqldelight.driver.native.NativeSqliteDriver
import io.ktor.client.HttpClient
import io.ktor.client.engine.darwin.Darwin
import sowiemark.us.schmubble.db.SchmubbleDatabase

/** The database of the app in its private storage. */
fun iosDatabaseDriver(): SqlDriver = NativeSqliteDriver(SchmubbleDatabase.Schema, "schmubble.db")

/** The HTTP client of the app. */
fun iosHttpClient(): HttpClient = HttpClient(Darwin)
