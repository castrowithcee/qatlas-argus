# vault: without a vault nothing is created; a person at a terminal creates it, and only a vault that is kept unlocked
# opens again without the passphrase after its process ended. Without a terminal and with --agent nothing changes. It
# also keeps the token of a Git access.
section_vault() {
	d=$work/vault
	mkdir -p "$d/bin" "$d/project"
	# The recipe prints the value and its length, as the log must not show the value.
	printf 'show:\n\t@echo "len=$${#MAIL_TOKEN} token=$$MAIL_TOKEN"\n' >"$d/project/Makefile"
	mkdir "$d/other"
	cp "$d/project/Makefile" "$d/other/Makefile"
	vault_bin=$d/bin/qargus$(go env GOEXE)
	cp "$qargus" "$vault_bin"
	(cd "$root" && go build -o "$d/pty$(go env GOEXE)" ./e2e/pty) || fail "the pty helper does not build"
	export QARGUS_DATA_DIR="$d/data"
	# Short, as the path of a socket has about 100 bytes.
	vault_run=$(mktemp -d /tmp/qv.XXXXXX)
	runtime=${XDG_RUNTIME_DIR-}
	export XDG_RUNTIME_DIR="$vault_run"
	"$vault_bin" project add "$d/project" --name shop >/dev/null || fail "project add failed"
	"$vault_bin" project add "$d/other" --name other >/dev/null || fail "project add failed"

	vault_state absent
	"$vault_bin" vault list >/dev/null || fail "list without a vault failed"
	expect_fail "$vault_bin" vault lock
	expect_fail "$vault_bin" vault add --name mail --variable MAIL_TOKEN --all-projects
	[ ! -e "$d/data/vault" ] && [ ! -e "$d/data/vault-machine-key" ] || fail "a vault came about without one"

	value=not-a-real-value-$$ pass=not-a-real-passphrase
	vault_at 'New passphrase:' "$pass" 'Repeat the new passphrase:' "$pass" 'Value:' "$value" '[y/N]' n -- \
		"$vault_bin" vault add --name mail --variable MAIL_TOKEN --project shop
	grep -q 'RECOVERY_KEY' "$d/screen" || fail "no recovery key: $(cat "$d/screen")"
	vault_state unlocked
	expect_fail "$vault_bin" vault lock
	expect_fail "$d/pty" -- "$vault_bin" --agent vault lock
	expect_fail "$d/pty" -- "$vault_bin" --agent vault add --name other --variable OTHER --all-projects
	vault_state unlocked
	out=$("$vault_bin" --output json vault list) || fail "list failed"
	case $out in *'"name":"mail"'*'"projects":"shop"'* | *'"name": "mail"'*'"projects": "shop"'*) ;; *) fail "list: $out" ;; esac
	case $out in *"$value"*) fail "list shows the value" ;; esac

	out=$("$vault_bin" --output json test run shop show 2>"$d/log") || fail "test run with a value: $(cat "$d/log")"
	case $out in *'"variables":["MAIL_TOKEN"]'*) ;; *) fail "the run does not name its variable: $out" ;; esac
	grep -q "^len=${#value} token=" "$d/log" || fail "the recipe did not get the value: $(cat "$d/log")"
	id=${out#*'"id":"'}
	log=$("$vault_bin" test log "${id%%'"'*}") || fail "test log failed"
	case $out$log$(cat "$d/log") in *"$value"*) fail "the value is in the output of the run" ;; esac
	vault_other

	vault_kill
	vault_state locked
	out=$("$vault_bin" --output json test run shop show 2>&1) && fail "a run started with a locked vault: $out"
	case $out in *vault-locked*) ;; *) fail "a locked vault is not named: $out" ;; esac
	vault_other

	vault_at 'Passphrase:' "$pass" -- "$vault_bin" vault keep-unlocked on
	vault_state unlocked
	vault_kill
	vault_state unlocked

	vault_at -- "$vault_bin" vault lock
	[ ! -e "$d/data/vault-machine-key" ] || fail "lock kept the machine key"
	vault_state locked
	vault_git_token

	vault_stop
	unset QARGUS_DATA_DIR XDG_RUNTIME_DIR
	[ -z "$runtime" ] || export XDG_RUNTIME_DIR="$runtime"
}

# vault_git_token keeps the token of a Git access in the locked vault. list and show only say that there is one, the
# hidden command gives it to no one, and removing the access removes it.
vault_git_token() {
	token=not-a-real-git-token-$$
	vault_at 'Token:' "$token" 'Passphrase:' "$pass" -- \
		"$vault_bin" git-access add --name work --server git.example.com --token
	! grep -qF -- "$token" "$d/screen" || fail "the terminal shows the token"
	out=$("$vault_bin" --agent --output json git-access show work) || fail "git-access show failed"
	case $out in *'"source":"vault","token_stored":true'*) ;; *) fail "show: $out" ;; esac
	listed=$("$vault_bin" --output json git-access list) || fail "git-access list failed"
	text=$("$vault_bin" git-access show work </dev/null) || fail "git-access show as text failed"
	case $out$listed$text in *"$token"*) fail "the token is shown" ;; esac
	got=$(printf 'protocol=https\nhost=git.example.com\n\n' | "$vault_bin" git-credential get 2>&1) &&
		fail "git-credential answered by hand: $got"
	case $got in *"$token"*) fail "git-credential gave the token" ;; esac

	vault_at 'Passphrase:' "$pass" -- "$vault_bin" git-access remove work --yes
	out=$("$vault_bin" --output json git-access list) || fail "git-access list failed"
	[ "$out" = "[]" ] || fail "the access is still there: $out"
}

# vault_other runs the recipe of a project without a value, which gets none, whatever state the vault is in.
vault_other() {
	"$vault_bin" test run other show >/dev/null 2>"$d/log" || fail "test run without a value: $(cat "$d/log")"
	grep -q '^len=0 token=$' "$d/log" || fail "another project got the value"
}

# vault_at runs a command at a terminal, answers its prompts and keeps what it showed, which never holds the value.
vault_at() {
	"$d/pty" "$@" >"$d/screen" || fail "at a terminal: $(cat "$d/screen")"
	! grep -qF -- "$value" "$d/screen" || fail "the terminal shows the value"
}

vault_state() {
	out=$("$vault_bin" --output json vault status) || fail "vault status failed"
	case $out in *'"state":"'"$1"'"'* | *'"state": "'"$1"'"'*) ;; *) fail "the vault is not $1: $out" ;; esac
}

# vault_kill ends the vault process of this section as a restart of the machine does, and no other one.
vault_kill() {
	tag=${work##*/}
	case $(uname -s) in
	MINGW* | MSYS* | CYGWIN*)
		# Get-Process with a name that no process has makes powershell exit with 1, although there is nothing to end.
		powershell -NoProfile -Command "\$ErrorActionPreference = 'Stop'; Get-Process | Where-Object { \$_.ProcessName -eq 'qargus' -and \$_.Path -like '*\\$tag\\vault\\bin\\qargus.exe' } | ForEach-Object { Stop-Process -Id \$_.Id -Force; \$_.WaitForExit() }" ||
			fail "the vault process could not be ended" ;;
	*)
		pkill -f "$tag/vault/bin/qargus vault serve" || return 0
		n=0
		while pgrep -f "$tag/vault/bin/qargus vault serve" >/dev/null; do
			n=$((n + 1))
			[ "$n" -lt 30 ] || fail "the vault process does not end"
			sleep 1
		done ;;
	esac
}

# vault_stop ends what the section started; run.sh calls it on exit.
vault_stop() {
	[ -n "${vault_run-}" ] || return 0
	vault_kill
	rm -rf "$vault_run"
	vault_run=
}
