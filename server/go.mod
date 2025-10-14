module github.com/SoWieMarkus/schmubble/server

go 1.25.3

require (
	github.com/go-gorp/gorp/v3 v3.1.0
	github.com/kelseyhightower/envconfig v1.4.0
	github.com/lib/pq v1.10.9
	github.com/mattn/go-sqlite3 v1.14.32
)

require (
	github.com/SoWieMarkus/schmubble/core v0.0.0
	golang.org/x/crypto v0.43.0
)

replace github.com/SoWieMarkus/schmubble/core => ../core
