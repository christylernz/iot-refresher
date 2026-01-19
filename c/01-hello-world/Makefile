COMPILER = gcc
FLAGS = -Wall -Wextra -std=c11

all: test hello

hello: src/main.c src/hello.c src/hello.h
	$(COMPILER) $(FLAGS) -o hello  src/main.c src/hello.c

test: ./tests/test_hello.c ./src/hello.h
	$(COMPILER) $(FLAGS) -o test_hello ./tests/test_hello.c ./src/hello.c
	./test_hello
clean:
	rm -f hello test_hello