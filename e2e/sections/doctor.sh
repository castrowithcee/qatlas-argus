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
	unset QARGUS_DATA_DIR
}

doctor_files() {
	find "$doctor_data" "$dir" "$home" -type f -exec cksum {} + | sort
}
