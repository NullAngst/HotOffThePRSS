A data folder written by the release before the prss/ restructure (commit
d58550c): config.json, user.json and a text dump of prss_state.db. Two feeds
(one with two sources), a generic webhook and a Discord destination, two
accounts, seeded memory and four delivered posts.

test_migrations.py loads it, points its addresses at the test server, moves
its timestamps to the present, and checks that the current code upgrades it
without reposting anything. `meta.json` holds the server address and time it
was made with.
