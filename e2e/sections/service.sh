# service: `qargus service` sets the service up in the real user manager, with the search path and the data folder
# of the terminal. It answers on the socket, runs a test, asks before a stop cancels one, comes back after a crash
# and leaves no unit behind. systemd resolves the home of the user itself, so this section writes into the real one:
# it runs only in CI and never where qargus is installed there. Skipped outside Linux, where the service does not run.
section_service() {
	service_prepare service || return 0
	cp "$qargus" "$service_exe"
	printf '#!/bin/sh\necho found the tool\n' >"$work/service-tools/only-in-terminal"
	chmod +x "$work/service-tools/only-in-terminal"
	printf 'tool:\n\t@only-in-terminal\n\nhang:\n\t@echo hang started; sleep 300\n' >"$work/service-demo/Makefile"
	svc project add "$work/service-demo" --name service-demo >/dev/null || fail "project add service-demo"

	expect_fail svc service start
	service_linger
	out=$(svc --output json service install) || fail "service install"
	service_has "$out" '"installed":true,"running":false'
	service_has "$out" '"path":"'"$work/service-tools:"
	service_by_hand
	out=$(svc --output json service start) || fail "service start: $(service_journal)"
	service_has "$out" '"installed":true,"running":true'
	service_has "$out" '"by_hand":false'
	linger=false
	[ "$(loginctl show-user "$(id -u)" --property=Linger)" != Linger=yes ] || linger=true
	service_has "$out" '"linger":'$linger

	svc host add own "$service_sock" >/dev/null || fail "host add own"
	out=$(svc --output json --host own test run service-demo tool 2>"$work/service-tool.err") ||
		fail "a program of the search path of the terminal is missing in the service: $out $(cat "$work/service-tool.err")"
	service_has "$out" '"state":"passed"'
	service_stop_cancels
	service_crash

	svc service remove >/dev/null || fail "service remove"
	[ ! -e "$service_unit" ] || fail "the unit is still there after the removal"
	if service_ctl cat qargus.service >/dev/null 2>&1; then fail "systemd still knows the unit after the removal"; fi
	out=$(svc --output json service status) || fail "service status"
	service_has "$out" '"installed":false,"running":false'
	service_has "$out" '"path":""'
	service_cleanup
}

# service_prepare makes the folders of the section $1 and marks the real home as used; it fails where the section
# is skipped.
service_prepare() {
	case $(uname -s) in
	Linux) ;;
	*)
		printf 'e2e: section %s skipped: the service runs on Linux only\n' "$1"
		return 1
		;;
	esac
	if [ -z "${CI:-}" ]; then
		printf 'e2e: section %s skipped: it uses the real home, so it runs in CI only\n' "$1"
		return 1
	fi
	service_run=/run/user/$(id -u)
	service_exe=$real_home/.local/bin/qargus
	service_unit=$real_home/.config/systemd/user/qargus.service
	service_data=$work/$1-data
	service_man=$real_home/.local/share/man/man1/qargus.1
	service_sock=$service_run/qatlas-argus/serve.sock
	service_ctl show --property=Version >/dev/null || fail "no user manager is reachable"
	for f in "$service_exe" "$service_unit" "$service_man" "$service_sock"; do [ ! -e "$f" ] || fail "$f exists already"; done
	service_own=1
	mkdir -p "$(dirname "$service_exe")" "$work/service-tools" "$work/service-demo"
}

# svc runs the installed qargus as the person at the terminal would: real home and user manager, own data folder.
svc() { (svc_exec "$@"); }

# svc_exec replaces the shell, so that a background call has the process ID of qargus.
svc_exec() { svc_env "$service_exe" "$@"; }

svc_env() {
	exec env -u XDG_CONFIG_HOME -u XDG_STATE_HOME HOME="$real_home" XDG_RUNTIME_DIR="$service_run" \
		QARGUS_DATA_DIR="$service_data" PATH="$work/service-tools:$PATH" "$@"
}

service_ctl() { XDG_RUNTIME_DIR=$service_run systemctl --user "$@"; }

service_journal() { XDG_RUNTIME_DIR=$service_run journalctl --user -u qargus.service -n 30 --no-pager 2>&1; }

service_has() {
	case $1 in *"$2"*) ;; *) fail "service: no $2 in: $1" ;; esac
}

# service_linger: install leaves lingering off without --confirm and goes through sudo with it; a sudo that refuses
# fails nothing. loginctl and sudo are invented, so nothing changes for the real user.
service_linger() {
	service_fakes=$work/service-fakes
	mkdir "$service_fakes"
	printf '#!/bin/sh\ncase "$*" in *enable-linger*) exit 1 ;; esac\n[ -e "%s/on" ] && echo Linger=yes || echo Linger=no\n' \
		"$service_fakes" >"$service_fakes/loginctl"
	printf '#!/bin/sh\necho "$*" >>"%s/log"\n[ -e "%s/allow" ] || exit 1\n: >"%s/on"\n' \
		"$service_fakes" "$service_fakes" "$service_fakes" >"$service_fakes/sudo"
	chmod +x "$service_fakes/loginctl" "$service_fakes/sudo"
	enable="loginctl enable-linger $(id -u)"

	out=$(service_faked --output json service install </dev/null) || fail "service install without a confirmation"
	service_has "$out" '"linger":false'
	service_has "$out" 'loginctl enable-linger'
	[ ! -e "$service_fakes/log" ] || fail "sudo ran without a confirmation"
	out=$(service_faked --output json service install --confirm </dev/null) || fail "service install where sudo refuses"
	service_has "$out" '"installed":true'
	service_has "$out" "sudo $enable"
	: >"$service_fakes/allow"
	out=$(service_faked --output json service install --confirm </dev/null) || fail "service install --confirm"
	service_has "$out" '"linger":true'
	[ "$(sort -u "$service_fakes/log")" = "-n $enable" ] || fail "sudo ran $(cat "$service_fakes/log")"
}

# service_faked is svc with the invented programs before the real ones on the search path.
service_faked() { (PATH=$service_fakes:$PATH && svc_exec "$@"); }

# service_by_hand: beside `qargus serve` in a terminal, start refuses and systemd starts nothing.
service_by_hand() {
	svc_exec serve >/dev/null 2>"$work/service-hand.err" &
	service_hand=$!
	service_until "qargus serve to listen" test -S "$service_sock"
	code=0
	out=$(svc service start 2>&1) || code=$?
	[ "$code" -ne 0 ] || fail "start succeeded beside qargus serve"
	service_has "$out" "started by hand"
	[ "$(service_ctl show --property=ActiveState,NRestarts qargus.service | sort | xargs)" = "ActiveState=inactive NRestarts=0" ] ||
		fail "systemd tried to start the service beside qargus serve"
	kill "$service_hand"
	wait "$service_hand" || fail "qargus serve did not end cleanly"
	service_hand=
}

# service_stop_cancels: stop asks while a test runs, and with --yes the run ends as cancelled, not as failed.
service_stop_cancels() {
	svc --output json --host own test run service-demo hang >"$work/service-hang.out" 2>"$work/service-hang.err" &
	service_client=$!
	service_until "the hanging test" grep -q "hang started" "$work/service-hang.err"
	service_has "$(svc --output json service status)" '"tests":1'
	expect_fail svc service stop </dev/null
	service_has "$(svc --output json service status)" '"running":true'
	svc service stop --yes >/dev/null || fail "service stop"
	wait "$service_client" || true
	service_has "$(cat "$work/service-hang.out")" '"state":"cancelled"'
	service_has "$(cat "$work/service-hang.out")" '"reason":"service-stopped"'
}

# service_crash: systemd starts a killed service again.
service_crash() {
	svc service start >/dev/null || fail "second service start: $(service_journal)"
	old=$(service_ctl show --property=MainPID --value qargus.service)
	kill -KILL "$old"
	service_until "the service to come back" service_is_new "$old"
}

service_is_new() {
	new=$(service_ctl show --property=MainPID --value qargus.service)
	[ "$new" != 0 ] && [ "$new" != "$1" ] && svc --output json service status | grep -q '"version":"[^"]'
}

# service_until waits with a limit until the command succeeds.
service_until() {
	what=$1
	shift
	i=0
	until "$@" 2>/dev/null; do
		i=$((i + 1))
		[ "$i" -lt $((300 * ${TEST_TIME_SCALE:-1})) ] || fail "waited for $what: $(service_journal)"
		sleep 0.1
	done
}

# service_cleanup removes what this section put into the real home; also called from the exit trap of run.sh.
service_cleanup() {
	[ -n "${service_own:-}" ] || return 0
	service_own=
	[ -z "${service_hand:-}" ] || kill "$service_hand" 2>/dev/null || true
	service_ctl unset-environment QARGUS_TEST_WATCH_INTERVAL >/dev/null 2>&1 || true
	service_ctl disable --now qargus.service >/dev/null 2>&1 || true
	rm -f "$service_unit" "$service_exe" "$service_man"
	service_ctl daemon-reload >/dev/null 2>&1 || true
}
