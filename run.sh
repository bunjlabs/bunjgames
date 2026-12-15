#!/bin/bash

cleanup() {
    kill 0
}
trap cleanup EXIT

(cd client && npm ci && BROWSER=none HOST=0.0.0.0 PORT=3000 npm start) &

echo "Server URL: http://localhost:8000"
cd server && go build -o bunjgames-server . && HOST_STATIC_FILES=true CLIENT_PROXY_URL=http://localhost:3000 PORT=8000 ./bunjgames-server
