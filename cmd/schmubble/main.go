// Command schmubble runs the schmubble API server.
//
//	@title				schmubble API
//	@version			1.0
//	@description		Asynchronous word game with friends and bots.
//	@description		Authentication uses an HttpOnly session cookie issued by POST /auth/login. State changing requests from other origins are rejected.
//	@description		Errors are returned as RFC 9457 problem details with a stable machine readable code.
//	@BasePath			/api/v1
//	@tag.name			auth
//	@tag.description	Login, registration and logout
//	@tag.name			account
//	@tag.description	The logged in user, profile, password and sessions
//	@tag.name			users
//	@tag.description	Public profiles and user search
//	@tag.name			friends
//	@tag.description	Friends and friend requests
//	@tag.name			games
//	@tag.description	Games, invitations, moves and previews
//	@tag.name			realtime
//	@tag.description	Live events over a websocket
//	@tag.name			push
//	@tag.description	Notifications while the app is closed
//	@tag.name			meta
//	@tag.description	Languages and avatars
package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/SoWieMarkus/schmubble/internal/app"
)

// version is set at build time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "-version" || os.Args[1] == "--version") {
		fmt.Println(version)
		return
	}
	if err := app.Run(version); err != nil {
		slog.Error("fatal", "error", err)
		os.Exit(1)
	}
}
