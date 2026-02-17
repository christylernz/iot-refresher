COMPILER = gcc
FLAGS = -Wall -Wextra -std=c18

SRC_FOLDER = src
BUILD_FOLDER = .
TEST_FOLDER = tests


hello: $(SRC_FOLDER)/main.c $(SRC_FOLDER)/hello.c $(SRC_FOLDER)/hello.h
	$(COMPILER) $(FLAGS) -o $(BUILD_FOLDER)/hello  $(SRC_FOLDER)/main.c $(SRC_FOLDER)/hello.c

test-c: ./tests/test_hello.c ./src/hello.h
	$(COMPILER) $(FLAGS) -o $(BUILD_FOLDER)/test_hello $(TEST_FOLDER)/test_hello.c $(SRC_FOLDER)/hello.c
	$(BUILD_FOLDER)/test_hello

test-python: $(TEST_FOLDER)/test_hello.c $(SRC_FOLDER)/hello.h
	$(COMPILER) $(FLAGS) -shared -o $(BUILD_FOLDER)/test_hello.so $(TEST_FOLDER)/test_hello.c $(SRC_FOLDER)/hello.c
	pytest $(TEST_FOLDER)/test_hello.py
	
clean:
	rm -f $(BUILD_FOLDER)/hello $(BUILD_FOLDER)/test_hello $(BUILD_FOLDER)/test_hello.so