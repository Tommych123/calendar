#!/bin/bash

BASE_URL="http://localhost:8080"

GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Проверка наличия текста в ответе
function check_response() {
    local desc="$1"
    local expected="$2"
    local response="$3"

    if echo "$response" | grep -qi "$expected"; then
        echo -e "${GREEN}[OK]${NC} $desc"
    else
        echo -e "${RED}[FAIL]${NC} $desc"
        echo "Response: $response"
    fi
}

# Проверка отсутствия текста в ответе
function check_absent() {
    local desc="$1"
    local absent_text="$2"
    local response="$3"

    if echo "$response" | grep -qi "$absent_text"; then
        echo -e "${RED}[FAIL]${NC} $desc"
        echo "Response: $response"
    else
        echo -e "${GREEN}[OK]${NC} $desc"
    fi
}

echo "=== 1. Health Check ==="
resp=$(curl -s "$BASE_URL/health")
check_response "Health check" "ok" "$resp"
echo ""

echo "=== 2. Create events ==="
resp1=$(curl -s -X POST "$BASE_URL/create_event" \
    -H "Content-Type: application/json" \
    -d '{"user_id":1,"date":"2024-12-31","title":"Событие 1"}')
ID1=$(echo "$resp1" | grep -oE '[0-9]+')
check_response "Create event 1" "Event created" "$resp1"

resp2=$(curl -s -X POST "$BASE_URL/create_event" \
    -H "Content-Type: application/json" \
    -d '{"user_id":1,"date":"2024-12-30","title":"Событие 2"}')
ID2=$(echo "$resp2" | grep -oE '[0-9]+')
check_response "Create event 2" "Event created" "$resp2"

resp3=$(curl -s -X POST "$BASE_URL/create_event" \
    -H "Content-Type: application/json" \
    -d '{"user_id":2,"date":"2024-12-31","title":"Событие 3"}')
ID3=$(echo "$resp3" | grep -oE '[0-9]+')
check_response "Create event 3 (user 2)" "Event created" "$resp3"
echo ""

echo "=== 3. Get events for day ==="
resp_day=$(curl -s "$BASE_URL/events_for_day?user_id=1&date=2024-12-31")
check_response "Events for 2024-12-31 user 1" "Событие 1" "$resp_day"

resp_day2=$(curl -s "$BASE_URL/events_for_day?user_id=2&date=2024-12-31")
check_response "Events for 2024-12-31 user 2" "Событие 3" "$resp_day2"
echo ""

echo "=== 4. Get events for week ==="
resp_week=$(curl -s "$BASE_URL/events_for_week?user_id=1&date=2024-12-31")
check_response "Events for week (user 1)" "Событие 1" "$resp_week"
check_response "Events for week (user 1)" "Событие 2" "$resp_week"
echo ""

echo "=== 5. Get events for month ==="
resp_month=$(curl -s "$BASE_URL/events_for_month?user_id=1&date=2024-12-01")
check_response "Events for month (user 1)" "Событие 1" "$resp_month"
check_response "Events for month (user 1)" "Событие 2" "$resp_month"
echo ""

echo "=== 6. Update event ==="
resp_update=$(curl -s -X POST "$BASE_URL/update_event" \
    -H "Content-Type: application/json" \
    -d "{\"id\":$ID1,\"title\":\"Событие 1 Обновлено\"}")
check_response "Update event 1" "updated" "$resp_update"

resp_day_updated=$(curl -s "$BASE_URL/events_for_day?user_id=1&date=2024-12-31")
check_response "Check updated event title" "Обновлено" "$resp_day_updated"
echo ""

echo "=== 7. Delete event ==="
resp_delete=$(curl -s -X POST "$BASE_URL/delete_event" \
    -H "Content-Type: application/json" \
    -d "{\"id\":$ID2}")
check_response "Delete event 2" "deleted" "$resp_delete"

resp_month_after_delete=$(curl -s "$BASE_URL/events_for_month?user_id=1&date=2024-12-01")
check_absent "Check month events after delete" "Событие 2" "$resp_month_after_delete"
echo ""

echo "=== 8. Error handling ==="
resp_err1=$(curl -s "$BASE_URL/events_for_day?user_id=0&date=2024-12-31")
check_response "Invalid user_id" "invalid user_id" "$resp_err1"

resp_err2=$(curl -s "$BASE_URL/events_for_day?user_id=1&date=invalid")
check_response "Invalid date" "invalid date" "$resp_err2"

resp_err3=$(curl -s -X POST "$BASE_URL/delete_event" \
    -H "Content-Type: application/json" \
    -d '{"id":999}')
check_response "Delete non-existent event" "event not found" "$resp_err3"
echo ""

echo "=== 9. Test finished ==="
