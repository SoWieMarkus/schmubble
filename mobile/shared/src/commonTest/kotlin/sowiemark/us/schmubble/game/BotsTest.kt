package sowiemark.us.schmubble.game

import kotlinx.serialization.json.Json
import kotlin.test.Test
import kotlin.test.assertEquals

class BotsTest {
    private val chester = Bot(
        id = "c",
        name = "Chester",
        level = "hard",
        avatar = "chester.jpg",
        personas = mapOf(
            "fr" to Persona("Monsieur Chester", "chester-fr.jpg"),
            "de" to Persona("Herr Chester"),
        ),
    )

    @Test
    fun personaOfTheGameLanguage() {
        assertEquals(Pair("Monsieur Chester", "chester-fr.jpg"), chester.forLanguage("fr").let { it.name to it.avatar })
        assertEquals(Pair("Herr Chester", "chester.jpg"), chester.forLanguage("de").let { it.name to it.avatar })
    }

    @Test
    fun defaultWithoutPersona() {
        assertEquals(chester, chester.forLanguage("en"))
        assertEquals(chester, chester.forLanguage(null))
    }

    @Test
    fun parsesPersonasOfTheRoster() {
        val json = Json { ignoreUnknownKeys = true }
        val bot = json.decodeFromString(
            Bot.serializer(),
            """{"id":"c","name":"Chester","level":"hard","personas":{"fr":{"name":"Monsieur Chester"}}}""",
        )
        assertEquals("Monsieur Chester", bot.forLanguage("fr").name)
    }
}
