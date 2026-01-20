COMPILER = gcc
FLAGS = -Wall -Wextra -std=c11

all: test hello

hello: src/main.c src/hello.c src/hello.h
	$(COMPILER) $(FLAGS) -o hello  src/main.c src/hello.c

test-c: ./tests/test_hello.c ./src/hello.h
	$(COMPILER) $(FLAGS) -o test_hello ./tests/test_hello.c ./src/hello.c
	./test_hello

test-python: ./tests/test_hello.c ./src/hello.h
	$(COMPILER) $(FLAGS) -shared -o test_hello.so ./tests/test_hello.c ./src/hello.c
	pytest ./tests/test_hello.py
clean:
	rm -f hello test_hello test_hello.so