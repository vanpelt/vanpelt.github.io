.PHONY: build dev og generate clean

generate:
	go tool templ generate

build: generate
	go run . -out public

# Live-reloading dev server at http://localhost:7331 (proxying :8080).
# Rebuilds on .go, .templ, .md and static/ changes; includes drafts.
dev:
	go tool templ generate -watch -proxy=http://localhost:8080 -open-browser=false \
		-watch-pattern='(.+\.go$$)|(.+\.templ$$)|(.+_templ\.txt$$)|(.+\.md$$)|(static/.+)|(styles/.+)|(components/.+)' \
		-cmd='go run . -drafts -serve :8080'

# OG image worker on http://localhost:8787, reading pages from the dev server.
og:
	cd worker && npx wrangler dev --var SITE_ORIGIN:http://localhost:8080

clean:
	rm -rf public
