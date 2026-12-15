# settings: the release v0.2.0 writes its settings file, updates itself to this version, and this version keeps theme
# and language but not the start page, which nobody chose there. A start page chosen now stays. The interface runs on
# a pseudo terminal of util-linux, so the section runs on Linux only; the Go tests read such a file on every system.
section_settings() {
	[ "$(uname -s)" = Linux ] || { printf 'e2e: settings: skipped, no script of util-linux\n'; return 0; }
	command -v script >/dev/null || fail "script of util-linux is missing"
	d=$work/settings
	mkdir -p "$d/src" "$d/home"
	update_build "$d" "$d/unused"
	git -C "$root" archive v0.2.0 >"$d/src.tar" || fail "the tag v0.2.0 is missing, run: git fetch origin tag v0.2.0"
	tar -x -f "$d/src.tar" -C "$d/src"
	pkg=github.com/castrowithcee/qatlas-argus/internal
	# The version number only has to be older than the one the fake release carries.
	(cd "$d/src" && go build -ldflags "-X $pkg/cli.version=v0.0.9 -X '$pkg/release.testKeyLines=$("$d/fakerelease" key "$d/keys")'" -o "$d/qargus" .) ||
		fail "go build v0.2.0"
	file=$d/home/.qatlas/argus/tui.yaml

	settings_tui l t q
	settings_file 'language: deutsch'
	settings_file 'start: projects'
	grep -q '^theme: terminal$' "$file" && fail "the old version did not change the theme"
	theme=$(sed -n 's/^theme: //p' "$file")
	# Another start page shows that it is not taken over, whatever the standard is.
	sed 's/^start: .*/start: code/' "$file" >"$d/tui.yaml" && cat "$d/tui.yaml" >"$file"

	(export HOME="$d/home"; "$d/fakerelease" serve "$d/keys" "$d/new" v0.1.1 -- "$d/qargus" update --yes) >/dev/null ||
		fail "the update of v0.2.0 failed"
	[ "$("$d/qargus" version)" = "qargus v0.1.1" ] || fail "the installed program is not the new version"

	settings_tui q
	settings_screen 'Ein Projekt ist ein Ordner'
	settings_screen '!tui.yaml'
	# left from the first area opens Settings; then down into the form, to the start page, and one value on, from the
	# standard Overview to Projects
	settings_tui "$left" "$down" "$down" "$down" "$down" "$right" "$f2" q
	settings_screen "$theme"
	settings_file "theme: $theme"
	settings_file 'language: deutsch'
	settings_file 'start: projects'
	settings_tui q
	settings_screen 'Noch keine Projekte. Mit n'
	settings_screen '!Ein Projekt ist ein Ordner'
}

left=$(printf '\033[D') right=$(printf '\033[C') down=$(printf '\033[B') f2=$(printf '\033OQ')

# settings_api is a local address where nothing listens: the interface of a test build checks for a newer release at
# its start and must never reach the real server. A build that does not know the variable does not check.
settings_api=http://127.0.0.1:9/repos/none/none

# settings_tui runs the interface of the installed program, gives it the keys one by one and keeps what it drew.
settings_tui() {
	{
		sleep $((2 * ${TEST_TIME_SCALE:-1}))
		for key in "$@"; do
			printf '%s' "$key"
			sleep 1
		done
	} | HOME=$d/home TERM=xterm-256color QARGUS_RELEASE_API=$settings_api timeout $((60 * ${TEST_TIME_SCALE:-1})) \
		script -qec "stty rows 40 cols 100; exec '$d/qargus'" /dev/null >"$d/screen" || fail "the interface failed: $(cat "$d/screen")"
}

# settings_screen checks that the interface drew $1, or with a leading ! that it did not.
settings_screen() {
	case $1 in
	'!'*) ! grep -qF -- "${1#!}" "$d/screen" || fail "the interface shows ${1#!}" ;;
	*) grep -qF -- "$1" "$d/screen" || fail "the interface does not show $1: $(cat "$d/screen")" ;;
	esac
}

settings_file() { grep -qxF -- "$1" "$file" || fail "no line '$1' in the settings file: $(cat "$file")"; }
