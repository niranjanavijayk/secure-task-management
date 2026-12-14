#!/usr/bin/env bash
# Runs the 11 assessment cases against a running API.
B=http://localhost:8080/api; S=$(date +%s); PASS=Passw0rd!
call(){ # label expected method path token body
  r=$(curl -s -w '\n%{http_code}' -X $3 $B$4 ${5:+-H "Authorization: Bearer $5"} ${6:+-d "$6"})
  c=${r##*$'\n'}; BODY=${r%$'\n'*}; [ $c = $2 ] && m=PASS || { m=FAIL; F=1; }
  echo "$m  $1  [$3 $4 -> $c]"; echo "      $(echo "$BODY" | sed -E 's/"token":"[^"]+"/"token":"<jwt>"/' | head -c 110)"; }
tok(){ echo "$BODY" | sed -E 's/.*"token":"([^"]+)".*/\1/'; }
id(){ echo "$BODY" | sed -E 's/^\{"id":([0-9]+).*/\1/'; }
b64(){ openssl base64 -A | tr '+/' '-_' | tr -d '='; }
A="{\"name\":\"Asha\",\"email\":\"a$S@test.com\",\"password\":\"$PASS\"}"
call "1 Register" 201 POST /auth/register "" "$A"
call "2 Duplicate email" 400 POST /auth/register "" "$A"
call "3 Login" 200 POST /auth/login "" "{\"email\":\"a$S@test.com\",\"password\":\"$PASS\"}"; UA=$(tok)
call "4 Wrong password" 401 POST /auth/login "" "{\"email\":\"a$S@test.com\",\"password\":\"wrongpass\"}"
call "5 No token" 401 GET /tasks
call "6a Invalid token" 401 GET /tasks bad.token.here
H=$(printf '{"alg":"HS256","typ":"JWT"}' | b64).$(printf '{"sub":"1","exp":1}' | b64)
call "6b Expired token" 401 GET /tasks $H.$(printf %s $H | openssl dgst -sha256 -hmac "$JWT_SECRET" -binary | b64)
call "7 Create task" 201 POST /tasks $UA '{"title":"Write README","description":"Project docs"}'; T=$(id)
call "8 Own tasks" 200 GET /tasks $UA
call "-- Register user B" 201 POST /auth/register "" "{\"name\":\"Bala\",\"email\":\"b$S@test.com\",\"password\":\"$PASS\"}"
call "-- Login user B" 200 POST /auth/login "" "{\"email\":\"b$S@test.com\",\"password\":\"$PASS\"}"; UB=$(tok)
call "9a B updates A's task" 403 PUT /tasks/$T $UB '{"title":"x","status":"Completed"}'
call "9b B deletes A's task" 403 DELETE /tasks/$T $UB
call "10 User on admin API" 403 GET /admin/users $UA
call "-- Admin login" 200 POST /auth/login "" "{\"email\":\"$ADMIN_EMAIL\",\"password\":\"$ADMIN_PASSWORD\"}"; AD=$(tok)
call "11a Admin updates task" 200 PUT /tasks/$T $AD '{"title":"Reviewed","status":"Completed"}'
call "11b Admin deletes task" 200 DELETE /tasks/$T $AD
call "-- Missing task" 404 GET /tasks/$T $AD
exit ${F:-0}
