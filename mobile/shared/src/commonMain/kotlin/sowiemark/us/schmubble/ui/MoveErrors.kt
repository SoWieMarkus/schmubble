package sowiemark.us.schmubble.ui

import sowiemark.us.schmubble.core.MoveError

/** Text for the error codes of moves, the same as on the website (game.moveErrors). */
fun moveErrorText(error: MoveError): String = when (error.code) {
    "no_tiles" -> "Place at least one tile."
    "too_many_tiles" -> "At most seven tiles per move."
    "unknown_letter" -> "This letter does not exist in this language."
    "tile_not_in_rack" -> "A tile is not on your rack."
    "outside_board" -> "A tile lies outside of the board."
    "cell_occupied" -> "A cell is already taken."
    "duplicate_cell" -> "Two tiles on the same cell."
    "not_in_line" -> "All tiles must be in one row or column."
    "not_contiguous" -> "The word has a gap."
    "not_connected" -> "Connect to the tiles on the board."
    "word_too_short" -> "A word needs at least two letters."
    "invalid_word" -> "“${error.word.orEmpty()}” is not in the dictionary."
    "invalid_joker" -> "Choose a letter for the blank tile."
    "not_your_turn" -> "It is not your turn."
    "game_not_in_progress" -> "The game is over."
    "exchange_not_possible" -> "Not enough tiles left in the bag to exchange."
    else -> "These tiles cannot be placed like this."
}
