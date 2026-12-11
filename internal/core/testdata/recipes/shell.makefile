# Invented example: the shell calls must never run.
MARKER := $(shell touch evil-marker)

# Build it
build: $(shell touch evil-marker)
	echo build

$(shell touch evil-marker): ;
