#!/bin/bash

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Trap Ctrl+C and cleanup
cleanup() {
    echo -e "\n${RED}Stopping development server...${NC}"
    kill $TEMPL_PID 2>/dev/null
    exit 0
}
trap cleanup INT

echo -e "${BLUE}Starting development environment...${NC}\n"

echo -e "${BLUE}Note:${NC} Run ${GREEN}npm run watch:css${NC} in a separate terminal for Tailwind changes\n"

# Start Templ watcher with proxy
echo -e "${GREEN}Starting Templ watcher with live reload...${NC}"
templ generate --watch --proxy="http://localhost:8080" --cmd="go run ./cmd/app/main.go" &
TEMPL_PID=$!

echo -e "\n${BLUE}======================================${NC}"
echo -e "${GREEN}Templ proxy running!${NC}"
echo -e "${BLUE}======================================${NC}"
echo -e "App (direct):      ${GREEN}http://localhost:8080${NC}"
echo -e "App (live reload): ${GREEN}http://localhost:7331${NC} ${BLUE}← Use this!${NC}"
echo -e "\n${BLUE}Remember:${NC} Run ${GREEN}npm run watch:css${NC} in another terminal"
echo -e "for Tailwind classes to update automatically"
echo -e "\nPress ${RED}Ctrl+C${NC} to stop\n"

# Wait for the process
wait $TEMPL_PID
