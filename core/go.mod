module FeedDashboard

go 1.25.0

require (
	github.com/a-h/templ v0.3.1001
	github.com/ancarvalho/widgets/all v0.0.0-00010101000000-000000000000
	github.com/google/uuid v1.6.0
	github.com/gorilla/mux v1.8.1
	github.com/rs/zerolog v1.34.0
	golang.org/x/net v0.51.0
)

require (
	github.com/google/go-cmp v0.7.0 // indirect
	github.com/mattn/go-colorable v0.1.13 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/mattn/go-sqlite3 v1.14.34
	golang.org/x/sys v0.41.0 // indirect
)

replace github.com/ancarvalho/widgets/all => ../widgets/all
