#!/bin/sh
# Démarre PostgreSQL avec des réglages calculés d'après la mémoire dont le conteneur dispose.
# PostgreSQL ne lit pas la limite du conteneur : sans ce script, il garde ses valeurs par défaut
# (shared_buffers = 128 Mo) quelle que soit la mémoire accordée.
# La limite vient de `mem_limit` (variable DB_MEMORY dans .env). Sans limite, on prend la mémoire de la machine.
# `tune.sh --print` affiche les réglages sans démarrer PostgreSQL.

print=no; [ "$1" = "--print" ] && print=yes

# Mémoire disponible, en Mo
limit=""
for f in /sys/fs/cgroup/memory.max /sys/fs/cgroup/memory/memory.limit_in_bytes; do
  [ -r "$f" ] && limit=$(cat "$f") && break
done
host=$(awk '/MemTotal/ {print int($2 / 1024)}' /proc/meminfo)
case "$limit" in
  ''|max) mb=$host ;;
  *) mb=$((limit / 1024 / 1024)); [ "$mb" -gt "$host" ] && mb=$host ;;   # v1 : « illimité » = très grand nombre
esac
[ "$mb" -lt 256 ] && mb=256

conns=40                                  # API (10) + checker (10), avec de la marge
shared=$((mb / 4))                        # cache propre à PostgreSQL : 25 % de la mémoire
[ "$shared" -lt 64 ] && shared=64
cache=$((mb * 70 / 100))                  # estimation (cache de l'OS compris) servant au planificateur
maint=$((mb / 16)); [ "$maint" -gt 512 ] && maint=512; [ "$maint" -lt 32 ] && maint=32
work=$((mb * 40 / 100 / conns))           # par tri ou agrégat : les calculs de p95 et de séries trient beaucoup de lignes
[ "$work" -gt 64 ] && work=64; [ "$work" -lt 4 ] && work=4

set -- \
  -c shared_buffers="${shared}MB" \
  -c effective_cache_size="${cache}MB" \
  -c work_mem="${work}MB" \
  -c maintenance_work_mem="${maint}MB" \
  -c max_connections="$conns" \
  -c random_page_cost=1.1 \
  -c effective_io_concurrency=200 \
  -c wal_compression=on

if [ "$print" = yes ]; then
  echo "mémoire retenue : ${mb} Mo"
  echo "  shared_buffers=${shared}MB effective_cache_size=${cache}MB work_mem=${work}MB maintenance_work_mem=${maint}MB max_connections=${conns}"
  exit 0
fi
echo "tune.sh : ${mb} Mo -> shared_buffers=${shared}MB effective_cache_size=${cache}MB work_mem=${work}MB maintenance_work_mem=${maint}MB"
exec docker-entrypoint.sh postgres "$@"
