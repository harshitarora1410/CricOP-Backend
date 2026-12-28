#!/bin/sh
set -eu
umask 077
set -C
password=$(openssl rand -hex 24)
secret=$(openssl rand -hex 32)
cat > .env <<EOF
DB_PASSWORD=$password
DATABASE_URL=postgres://local:$password@127.0.0.1:5432/cric_op?sslmode=disable
JWT_SECRET=$secret
PORT=8080
EOF
