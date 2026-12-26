# ![Header](docs/header.svg)

A word game for 2 to 4 players, friends and bots, played asynchronously in the browser and on Android.

<p align="center">
  <img src="docs/screenshots/game.png" width="200" alt="A game against bots and a friend, with a move being scored">
  <img src="docs/screenshots/levels.png" width="200" alt="Single player levels with medals">
  <img src="docs/screenshots/daily.png" width="200" alt="Daily challenge with streak">
  <img src="docs/screenshots/profile.png" width="200" alt="Profile with XP level and tile skins">
</p>

## Features

- Online games for 2 to 4 players with friends and bots in three strengths
- Asynchronous turns with live updates, play whenever you have a minute
- Several board layouts, from the classic board to small quick ones
- Live preview of every move: legality, words and score while you drag tiles
- Optional assists: a move rating against the best possible move and a hint when no word fits
- Single player levels: one move per puzzle, earn bronze, silver, gold or champion
- Daily challenge in German and English with streaks, the best move revealed the next day and a ranking among friends
- Events with exclusive tile skins
- XP levels that unlock skins and avatars
- Friends, profiles and statistics
- Notifications when it is your turn, a friend invites you or the daily challenge is still waiting
- German and English, for the game and the interface
- Android app with offline levels, synced with your account

## Try it yourself

- Play in the browser at [schmubble.sowiemark.us](https://schmubble.sowiemark.us)
- Get the Android app from the [releases](https://github.com/SoWieMarkus/schmubble/releases)
- Run it yourself with Docker:

```bash
git clone https://github.com/SoWieMarkus/schmubble.git
cd schmubble
make up    # app on http://localhost:3000
```

## Development

Project layout, API, game rules, operations and tools are described in [docs/development.md](docs/development.md).
