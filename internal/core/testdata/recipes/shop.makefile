# Invented example Makefile

CC := gcc
OUT = build/out
.PHONY: all test clean release

# Build everything
all: app
	gcc -o app main.c

# Run the tests
test:
	./run-tests

clean:
	rm -f app

%.o: %.c
	$(CC) -c $<

$(OUT): main.o
	gcc -o $@ $^

define helper
not-a-target: x
endef
