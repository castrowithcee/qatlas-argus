# doctor: on a machine without just, a watched project that has a justfile and a remote that is not there gives an
# error for each and the exit code 3, and doctor changes nothing in the data directory or the project.
section_doctor() {
	doctor_data=$work/doctor-data
	dir=$work/doctor-demo
	mkdir -p "$doctor_data" "$work/doctor-bin"
	mkdir "$dir"
	printf 'green:\n\t@echo ok\n' >"$dir/justfile"
	git -C "$dir" init -q -b main || fail "git init"
	git -C "$dir" remote add origin "file://$work/doctor-gone.git"

	export QARGUS_DATA_DIR=$doctor_data
	"$qargus" project add "$dir" --name doctor-demo >/dev/null || fail "project add doctor-demo"
	"$qargus" project set doctor-demo --watch-branches main --watch-recipe green >/dev/null || fail "project set --watch"

	# The search path without the directories that hold just; git stays reachable if it shares one.
	doctor_path=$(printf '%s\n' "$PATH" | tr : '\n' | while read -r d; do
		[ -e "$d/just" ] || [ -e "$d/just.exe" ] || printf '%s:' "$d"
	done)
	PATH=$doctor_path command -v git >/dev/null || ln -s "$(command -v git)" "$work/doctor-bin/git"

	before=$(doctor_files)
	code=0
	out=$(PATH=$work/doctor-bin:$doctor_path "$qargus" --output json doctor) || code=$?
	[ "$code" -eq 3 ] || fail "doctor: exit code $code, want 3: $out"
	for id in just.doctor-demo remote.doctor-demo; do
		printf '%s\n' "$out" | tr '}' '\n' | grep -F "\"id\":\"$id\"" | grep -qF '"severity":"error"' ||
			fail "doctor has no error $id: $out"
	done
	[ "$(doctor_files)" = "$before" ] || fail "doctor changed files: $(doctor_files)"
	doctor_repair
	unset QARGUS_DATA_DIR
}

# doctor_repair: with --confirm doctor installs just and checks again. The search path holds only git and invented
# programs, so no real package manager and no real sudo is in reach. Not on Windows, which starts no shell script as
# a program, and not as root, which needs no sudo and gets nothing from Homebrew.
doctor_repair() {
	[ "$(id -u)" -ne 0 ] || return 0
	doctor_fakes=$work/doctor-fakes
	doctor_log=$work/doctor-fakes.log
	mkdir "$doctor_fakes"
	printf '#!/bin/sh\n' >"$work/doctor-just"
	chmod +x "$work/doctor-just"
	add_just="/bin/cp '$work/doctor-just' '$doctor_fakes/just'"
	case $(uname -s) in
	Linux)
		doctor_fake sudo '[ "$1" = -n ] || exit 1; shift; exec "$@"'
		doctor_fake apt-cache 'exit 0'
		doctor_fake apt-get "[ \"\$1\" != install ] || $add_just"
		want='sudo -n apt-get update,apt-get update,apt-cache show just,sudo -n apt-get install -y just,apt-get install -y just,'
		;;
	Darwin)
		doctor_fake brew "$add_just"
		want='brew install --formula just,'
		;;
	*) return 0 ;;
	esac
	ln -s "$(command -v git)" "$doctor_fakes/git"

	code=0
	out=$(PATH=$doctor_fakes "$qargus" --output json doctor just.doctor-demo </dev/null) || code=$?
	[ "$code" -eq 3 ] || fail "doctor without a confirmation: exit code $code, want 3: $out"
	[ ! -e "$doctor_log" ] || fail "doctor repaired without a confirmation: $(cat "$doctor_log")"
	out=$(PATH=$doctor_fakes "$qargus" --output json doctor just.doctor-demo --confirm </dev/null 2>"$work/doctor-repair.err") ||
		fail "doctor --confirm: $out $(cat "$work/doctor-repair.err")"
	case $out in *'"severity":"ok"'*) ;; *) fail "just is still missing after the repair: $out" ;; esac
	[ "$(tr '\n' , <"$doctor_log")" = "$want" ] || fail "the repair ran $(cat "$doctor_log")"
}

# doctor_fake writes the program $1, which notes its call and then does $2.
doctor_fake() {
	printf '#!/bin/sh\nprintf "%%s\\n" "%s $*" >>"%s"\n%s\n' "$1" "$doctor_log" "$2" >"$doctor_fakes/$1"
	chmod +x "$doctor_fakes/$1"
}

doctor_files() {
	find "$doctor_data" "$dir" "$home" -type f -exec cksum {} + | sort
}
