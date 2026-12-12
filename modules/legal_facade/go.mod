module github.com/providentia/digna/legal_facade

go 1.26.12

require github.com/providentia/digna/lifecycle v0.0.0

require github.com/mattn/go-sqlite3 v1.14.34 // indirect

replace (
	github.com/providentia/digna/core_lume => ../core_lume
	github.com/providentia/digna/lifecycle => ../lifecycle
)
