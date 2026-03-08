set -euo pipefail

CYAN='\033[0;36m'
GREEN='\033[0;32m'
BOLD='\033[1m'
RESET='\033[0m'

echo -e "${BOLD}${CYAN}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${RESET}"
echo -e "${BOLD}${CYAN}  hotreload — demo${RESET}"
echo -e "${BOLD}${CYAN}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${RESET}"


echo -e "\n${GREEN}→ Building hotreload...${RESET}"
mkdir -p bin
go build -o bin/hotreload ./cmd/hotreload
echo -e "${GREEN}✓ hotreload built${RESET}\n"


echo -e "  ${BOLD}Edit testserver/cmd/server/main.go and save.${RESET}"
echo -e "  The server will rebuild and restart automatically."
echo ""
echo -e "  Test endpoints (in another terminal):"
echo -e "    curl http://localhost:8080/"
echo -e "    curl http://localhost:8080/hello"
echo -e "    curl http://localhost:8080/health"
echo ""
echo -e "${BOLD}${CYAN}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${RESET}"

./bin/hotreload \
  --root ./testserver \
  --build "go build -o ./bin/testserver ./testserver/cmd/server" \
  --exec "./bin/testserver"