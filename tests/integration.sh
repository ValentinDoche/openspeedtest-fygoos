#!/bin/bash
# Integration test: install and run the built package the way FygoOS does,
# then check the socket, the localhost port, the speed test routes, the page,
# External access, the port change, the upgrade and the desktop entry. Used by
# the release workflow; also runs in WSL.
#   tests/integration.sh [package.fpk]
set -u
APP=openspeedtest PREFIX=/app/openspeedtest PORT=13000 NEW_PORT=13001 SHARE="" OK="200"
PKG="${1:-dist/openspeedtest.fpk}"
W="$(mktemp -d)"
fails=0

check() { # name, expected (regex), actual
  if [[ "$3" =~ ^($2)$ ]]; then echo "ok   $1 ($3)"; else echo "FAIL $1: got '$3', want '$2'"; fails=$((fails + 1)); fi
}
code() { curl -s -m 5 -o /dev/null -w '%{http_code}' "$@"; }
sock() { code --unix-socket "$W/app/app.sock" "$@"; }
transfer() { # download|upload, curl arguments: print the code and the bytes transferred
  curl -s -m 20 -o /dev/null -w "%{http_code} %{size_$1}" "${@:2}"
}
wait_code() { # expected (regex), url: retry for 10 s (settings are re-read every 5 s), print the last code
  local c end=$((SECONDS + 10))
  while c="$(code "$2")"; [[ ! "$c" =~ ^($1)$ ]] && [ "$SECONDS" -lt "$end" ]; do sleep 0.5; done
  echo "$c"
}
saved_port() { sed -n 's/^port=//p' "$W/var/settings"; }
settings() { xargs < "$W/var/settings"; } # on one line
# The scripts never write the desktop entry: it stays the file of the package.
entry_kept() { check "desktop entry untouched after $1" yes "$(cmp -s "$W/config.packaged" "$W/app/ui/config" && echo yes || echo no)"; }
dump() { echo "--- error file"; cat "$W/err" 2>/dev/null; echo "--- logs"; tail -n 30 "$W"/var/*.log "$W"/var/*.out 2>/dev/null; }
holder=""
cleanup() { [ -n "$holder" ] && kill "$holder" 2>/dev/null; bash "$W/pkg/cmd/main" stop >/dev/null 2>&1; rm -rf "$W"; }
trap cleanup EXIT

mkdir -p "$W/pkg" "$W/app" "$W/var"
tar -xzf "$PKG" -C "$W/pkg" && tar -xzf "$W/pkg/app.tgz" -C "$W/app" || { echo "FAIL cannot extract $PKG"; exit 1; }
cp "$W/app/ui/config" "$W/config.packaged"
export TRIM_APPDEST="$W/app" TRIM_PKGVAR="$W/var" TRIM_TEMP_LOGFILE="$W/err" TRIM_APPNAME="$APP"
if [ -n "$SHARE" ]; then
  mkdir -p "$W/share/$SHARE"
  export TRIM_DATA_SHARE_PATHS="$W/share/$SHARE"
fi
lan="$(hostname -I | awk '{print $1}')"
cmd() { bash "$W/pkg/cmd/$1" "${@:2}" >/dev/null 2>&1; echo $?; }

check "no CRLF in cmd/*" 0 "$(grep -l $'\r' "$W"/pkg/cmd/* | wc -l)"
check "cmd/main is executable" yes "$([ -x "$W/pkg/cmd/main" ] && echo yes || echo no)"
check "packaged desktop entry is a window" 1 "$(grep -c '"type": "iframe"' "$W/config.packaged")"
check "no choice of what the icon opens" 0 "$([ -s "$W/pkg/wizard/config" ] && grep -c wizard_open_mode "$W/pkg/wizard/config")"

# Settings already there: only an upgrade keeps them. An upgrade without settings,
# or with an empty file, writes them.
check "install over old settings" 0 "$(printf 'port_access=false\nport=%s\n' "$PORT" > "$W/var/settings"; TRIM_APP_STATUS=INSTALL wizard_port=$NEW_PORT wizard_port_access=true cmd install_callback)"
check "settings written over the old ones" "port_access=true port=$NEW_PORT" "$(settings)"
rm -f "$W/var/settings"
check "upgrade without settings" 0 "$(TRIM_APP_STATUS=UPGRADE wizard_port=$NEW_PORT wizard_port_access=true cmd install_callback)"
check "settings written by that upgrade" "port_access=true port=$NEW_PORT" "$(settings)"
: > "$W/var/settings"
check "upgrade with an empty settings file" 0 "$(TRIM_APP_STATUS=UPGRADE cmd install_callback)"
check "default settings written over the empty file" "port_access=false port=3000" "$(settings)"
rm -f "$W/var/settings"

check install_callback 0 "$(wizard_port=$PORT wizard_port_access=false cmd install_callback)"
check "settings written by the install" "port_access=false port=$PORT" "$(settings)"
entry_kept "the install"
r="$(cmd main start)"; check start 0 "$r"; [ "$r" = 0 ] || dump
check status 0 "$(cmd main status)"
check "socket answers" "$OK" "$(sock "http://x$PREFIX/")"
check "localhost port answers" "$OK" "$(wait_code "$OK" "http://127.0.0.1:$PORT$PREFIX/")"
check "LAN blocked" 000 "$(code "http://$lan:$PORT$PREFIX/")"

# Speed test routes, 30 MB each way: with the prefix on the socket, without it
# on the port, like the browser.
SIZE=31457280
head -c "$SIZE" /dev/zero > "$W/30mb"
check "download through the socket" "200 $SIZE" "$(transfer download --unix-socket "$W/app/app.sock" "http://x$PREFIX/downloading")"
check "download through the port" "200 $SIZE" "$(transfer download "http://127.0.0.1:$PORT/downloading")"
check "upload through the socket" "200 $SIZE" "$(transfer upload --data-binary "@$W/30mb" --unix-socket "$W/app/app.sock" "http://x$PREFIX/upload")"
check "upload through the port" "200 $SIZE" "$(transfer upload --data-binary "@$W/30mb" "http://127.0.0.1:$PORT/upload")"

# The page as served: FygoOS theme, no dark mode detection, CSP.
get() { curl -s -m 5 --unix-socket "$W/app/app.sock" "http://x$PREFIX/$1" "${@:2}"; }
get "" -D "$W/headers" -o "$W/page"
get assets/js/darkmode.js -o "$W/darkmode.js"
check "CSP header" 1 "$(grep -ci '^content-security-policy:' "$W/headers")"
check "page loads fygoos-theme.js" 1 "$(grep -c '<script src="fygoos-theme.js"></script>' "$W/page")"
check "fygoos-theme.js answers" 200 "$(sock "http://x$PREFIX/fygoos-theme.js")"
check "darkmode.js answers" 200 "$(sock "http://x$PREFIX/assets/js/darkmode.js")"
for f in page darkmode.js; do
  check "no dark mode detection in $f" 0 "$([ -s "$W/$f" ] && grep -cF '(prefers-color-scheme: dark)' "$W/$f")"
done
inline="$(perl -0777 -MDigest::SHA=sha256_base64 -ne 'print sha256_base64($1), "=\n" while m{<script(?![^>]*\ssrc=)[^>]*>(.*?)</script>}gis' "$W/page" | sort)"
allowed="$(grep -i '^content-security-policy:' "$W/headers" | grep -o "'sha256-[^']*'" | sed "s/^'sha256-//; s/'$//" | sort)"
check "one CSP hash per inline script" yes "$([ -n "$inline" ] && [ "$inline" = "$allowed" ] && echo yes || echo no)"

check "External access on" 0 "$(wizard_port=$PORT wizard_port_access=true cmd config_callback)"
check "LAN open" "$OK" "$(wait_code "$OK" "http://$lan:$PORT$PREFIX/")"
entry_kept "External access on"

# The server keeps the old port for up to 5 s: going back to it at once is fine.
check "port change, then back" "0 0" "$(for p in "$NEW_PORT" "$PORT"; do wizard_port=$p wizard_port_access=true cmd config_callback; done | xargs)"
check "previous port saved" "$PORT" "$(saved_port)"
check "previous port answers" "$OK" "$(wait_code "$OK" "http://127.0.0.1:$PORT$PREFIX/")"

check "port change" 0 "$(wizard_port=$NEW_PORT wizard_port_access=true cmd config_callback)"
check "new port answers" "$OK" "$(wait_code "$OK" "http://$lan:$NEW_PORT$PREFIX/")"
check "old port closed" 000 "$(wait_code 000 "http://127.0.0.1:$PORT$PREFIX/")"
entry_kept "the port change"
PORT=$NEW_PORT

check "External access off" 0 "$(wizard_port=$PORT wizard_port_access=false cmd config_callback)"
check "LAN closed again" 000 "$(wait_code 000 "http://$lan:$PORT$PREFIX/")"
check "localhost port still answers" "$OK" "$(wait_code "$OK" "http://127.0.0.1:$PORT$PREFIX/")"

check "port 80 refused" 1 "$(wizard_port=80 cmd config_callback)"
cp "$W/var/settings" "$W/settings.bak"
check "leading zero refused" 1 "$(wizard_port=0$PORT wizard_port_access=false cmd config_callback)"
cp "$W/settings.bak" "$W/var/settings"
check "empty port accepted" 0 "$(wizard_port="" wizard_port_access=false cmd config_callback)"
check "empty port keeps the saved one" "$PORT" "$(saved_port)"
# A port saved with a leading zero by an older version is cleaned up; the same
# port typed that way is still refused.
sed -i 's/^port=/port=0/' "$W/var/settings"
check "saved leading zero, typed again: refused" 1 "$(wizard_port=0$PORT wizard_port_access=false cmd config_callback)"
check "saved leading zero, empty port accepted" 0 "$(wizard_port="" wizard_port_access=false cmd config_callback)"
check "saved leading zero gone from the settings" "$PORT" "$(saved_port)"
mv "$W/settings.bak" "$W/var/settings"
# The link points to a valid copy, so only the symbolic link check can refuse
# it. The values asked for differ from the saved ones: a write would show.
mv "$W/var/settings" "$W/target" && cp "$W/target" "$W/target.bak" && ln -s "$W/target" "$W/var/settings"
rm -f "$W/err"
check "symlinked settings refused" 1 "$(wizard_port=$PORT wizard_port_access=true cmd config_callback)"
check "symlinked settings message" "Cannot write .*/var/settings: it is a symbolic link\." "$(cat "$W/err" 2>/dev/null)"
check "symlinked settings left in place" yes "$([ -L "$W/var/settings" ] && cmp -s "$W/target" "$W/target.bak" && echo yes || echo no)"
rm -f "$W/var/settings" && mv "$W/target" "$W/var/settings"

check stop 0 "$(cmd main stop)"
check "status after stop" 3 "$(cmd main status)"
check "socket removed" no "$([ -e "$W/app/app.sock" ] && echo yes || echo no)"

# Upgrade from 2.0.9-8, which also saved open_mode. FygoOS runs install_callback
# without showing the form, then upgrade_callback: the settings must not change,
# even if form values are given.
printf 'port_access=true\nport=%s\nopen_mode=tab\n' "$PORT" > "$W/var/settings"
cp "$W/var/settings" "$W/settings.bak"
check "upgrade, install_callback" 0 "$(TRIM_APP_STATUS=UPGRADE cmd install_callback)"
check "upgrade, upgrade_callback" 0 "$(TRIM_APP_STATUS=UPGRADE cmd upgrade_callback)"
check "settings untouched by the upgrade" yes "$(cmp -s "$W/settings.bak" "$W/var/settings" && echo yes || echo no)"
check "upgrade with other form values" 0 "$(TRIM_APP_STATUS=UPGRADE wizard_port=3000 wizard_port_access=false cmd install_callback)"
check "form values ignored by the upgrade" yes "$(cmp -s "$W/settings.bak" "$W/var/settings" && echo yes || echo no)"
entry_kept "the upgrade"
check "start after the upgrade" 0 "$(cmd main start)"
check "custom port answers after the upgrade" "$OK" "$(wait_code "$OK" "http://127.0.0.1:$PORT$PREFIX/")"
check "LAN still open after the upgrade" "$OK" "$(wait_code "$OK" "http://$lan:$PORT$PREFIX/")"
check "settings saved after the upgrade" 0 "$(wizard_port=$PORT wizard_port_access=true cmd config_callback)"
check "open_mode gone, port and External access kept" "port_access=true port=$PORT" "$(settings)"
entry_kept "saving the settings"
check "stop after the upgrade" 0 "$(cmd main stop)"

# Another program takes the saved port while the server is stopped: the server
# starts for the FygoOS window, but saving that port again is refused.
perl -MIO::Socket::INET -e '$s = IO::Socket::INET->new(Listen => 1, LocalAddr => "127.0.0.1", LocalPort => shift) or die; sleep 60' "$PORT" &
holder=$!
for _ in {1..50}; do ss -Hltn "( sport = :$PORT )" | grep -q . && break; sleep 0.1; done
check "start with the port taken" 0 "$(cmd main start)"
rm -f "$W/err"
check "saved port held by another program refused" 1 "$(wizard_port=$PORT wizard_port_access=false cmd config_callback)"
check "held port message" "Port $PORT is already used on the NAS\. Choose another one\." "$(cat "$W/err" 2>/dev/null)"
kill "$holder"; wait "$holder" 2>/dev/null; holder=""
check "stop with the port taken" 0 "$(cmd main stop)"

# A killed server leaves its socket behind. A start whose server fails (no page
# to serve) must not take that socket for its own.
check "start before the kill" 0 "$(cmd main start)"
pid="$(cat "$W/var/server.pid")"
kill -KILL "$pid"
for _ in {1..50}; do kill -0 "$pid" 2>/dev/null || break; sleep 0.1; done
check "killed server leaves its socket" yes "$([ -S "$W/app/app.sock" ] && echo yes || echo no)"
mv "$W/app/www/index.html" "$W/index.html"
rm -f "$W/err"
check "failed start after a kill" 1 "$(cmd main start)"
check "failed start message" "The server did not start\. See .*/server\.log\." "$(cat "$W/err" 2>/dev/null)"
check "status after a failed start" 3 "$(cmd main status)"
mv "$W/index.html" "$W/app/www/index.html"
check "start after a failed start" 0 "$(cmd main start)"
check "socket answers again" "$OK" "$(sock "http://x$PREFIX/")"
check "last stop" 0 "$(cmd main stop)"

# FygoOS may reach the app folder through a symbolic link.
ln -s "$W/app" "$W/applink"
export TRIM_APPDEST="$W/applink"
check "start through a symlinked app folder" 0 "$(cmd main start)"
holder="$(cat "$W/var/server.pid")"
check "status through a symlinked app folder" 0 "$(cmd main status)"
check "socket answers through a symlinked app folder" "$OK" "$(sock "http://x$PREFIX/")"
check "stop through a symlinked app folder" 0 "$(cmd main stop)"
check "server gone after that stop" yes "$(kill -0 "$holder" 2>/dev/null && echo no || echo yes)"
kill "$holder" 2>/dev/null; holder=""
export TRIM_APPDEST="$W/app"

if [ "$fails" -eq 0 ]; then echo "All checks passed."; else echo "$fails check(s) failed."; exit 1; fi
