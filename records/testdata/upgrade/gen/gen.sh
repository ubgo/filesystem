#!/usr/bin/env bash
# gen.sh rewrites the naming-convention upgrade fixtures: for each module set
# (records with every plugin, variants, videoplatform), each engine (SQLite,
# Postgres 17, MySQL 8.4) and each configuration (default names, and
# WithTablePrefix("app_")), an empty database migrated by records v0.1.11,
# contrib/imaging v0.1.5 and contrib/videoplatform v0.1.4 (this module's
# go.mod), dumped with its ledger rows and gzipped to
#   records/testdata/upgrade/v0.1.11/<engine>-<config>.sql.gz
#   contrib/imaging/variants/testdata/upgrade/v0.1.11/<engine>-<config>.sql.gz
#   contrib/videoplatform/testdata/upgrade/v0.1.11/<engine>-<config>.sql.gz
# It starts its own Postgres and MySQL containers on free local ports and
# removes them on exit, pass or fail. Run it from anywhere:
#   records/testdata/upgrade/gen/gen.sh
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../.." && pwd)
tmp=$(mktemp -d)
pg=fsfixture-pg-$$ my=fsfixture-my-$$
cleanup() { docker rm -f "$pg" "$my" >/dev/null 2>&1 || true; rm -rf "$tmp"; }
trap cleanup EXIT
docker run -d --rm --name "$pg" -e POSTGRES_PASSWORD=pw -p 127.0.0.1::5432 postgres:17 >/dev/null
docker run -d --rm --name "$my" -e MYSQL_ROOT_PASSWORD=pw -p 127.0.0.1::3306 mysql:8.4 >/dev/null
pgport=$(docker port "$pg" 5432 | head -1 | sed 's/.*://')
myport=$(docker port "$my" 3306 | head -1 | sed 's/.*://')
(cd "$here" && GOWORK=off go build -o "$tmp/gen" .)
for i in $(seq 1 60); do docker exec "$pg" pg_isready -U postgres >/dev/null 2>&1 && break; sleep 1; done
for i in $(seq 1 90); do docker exec "$my" mysql -uroot -ppw -e "SELECT 1" >/dev/null 2>&1 && break; sleep 1; done

out_of() { case $1 in records) echo "$root/records/testdata/upgrade/v0.1.11" ;; variants) echo "$root/contrib/imaging/variants/testdata/upgrade/v0.1.11" ;; videoplatform) echo "$root/contrib/videoplatform/testdata/upgrade/v0.1.11" ;; esac; }

for set in records variants videoplatform; do
  out=$(out_of $set); mkdir -p "$out"
  for config in plain app; do
    prefix=""; [ "$config" = app ] && prefix="app_"
    db="fixture_${set}_${config}"
    # SQLite: gen prints the database itself.
    "$tmp/gen" -engine sqlite -dsn "file:$tmp/$db.sqlite" -prefix "$prefix" -set "$set" | gzip -9n > "$out/sqlite-$config.sql.gz"
    # Postgres: plain statements in the connection's schema, no session settings.
    docker exec "$pg" psql -U postgres -qc "CREATE DATABASE $db" >/dev/null
    "$tmp/gen" -engine postgres -dsn "postgres://postgres:pw@127.0.0.1:$pgport/$db?sslmode=disable" -prefix "$prefix" -set "$set"
    docker exec "$pg" pg_dump -U postgres --inserts --no-owner --no-privileges --no-comments --quote-all-identifiers "$db" \
      | grep -Ev '^(--|SET |SELECT pg_catalog\.set_config|\\(un)?restrict |$)' | sed 's/"public"\.//g' | gzip -9n > "$out/postgres-$config.sql.gz"
    # MySQL: tables and rows, no session settings.
    docker exec "$my" mysql -uroot -ppw -e "CREATE DATABASE $db" 2>/dev/null
    "$tmp/gen" -engine mysql -dsn "root:pw@tcp(127.0.0.1:$myport)/$db?parseTime=true&loc=UTC" -prefix "$prefix" -set "$set"
    docker exec "$my" mysqldump -uroot -ppw --compact --skip-dump-date --no-tablespaces --skip-extended-insert "$db" 2>/dev/null \
      | grep -Ev '^/\*!40[0-9]+ SET ' | gzip -9n > "$out/mysql-$config.sql.gz"
  done
done
ls -l "$(out_of records)" "$(out_of variants)" "$(out_of videoplatform)"
