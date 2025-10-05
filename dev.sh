#!/bin/bash

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Trap Ctrl+C and cleanup
cleanup() {
    echo -e "\n${RED}Stopping development servers...${NC}"
    kill $TEMPL_PID $CSS_PID 2>/dev/null
    exit 0
}
trap cleanup INT

echo -e "${BLUE}Starting development environment...${NC}\n"

# Start Tailwind CSS watcher
echo -e "${GREEN}[1/2] Starting Tailwind CSS watcher...${NC}"
npm run watch:css &
CSS_PID=$!

# Start Templ watcher with proxy
echo -e "${GREEN}[2/2] Starting Templ watcher with live reload...${NC}"
templ generate --watch --proxy="http://localhost:8080" --cmd="go run ./cmd/app/main.go" &
TEMPL_PID=$!

echo -e "\n${BLUE}======================================${NC}"
echo -e "${GREEN}Development servers running!${NC}"
echo -e "${BLUE}======================================${NC}"
echo -e "App (direct):     ${GREEN}http://localhost:8080${NC}"
echo -e "App (live reload): ${GREEN}http://localhost:7331${NC} ${BLUE}← Use this!${NC}"
echo -e "\nPress ${RED}Ctrl+C${NC} to stop all servers\n"

# Wait for both processes
wait $TEMPL_PID $CSS_PID
