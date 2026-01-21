COMPILER = g++
FLAGS = -Wall --std=c++17
SHARED_FLAGS = --shared -fPIC

SRC_FOLDER = src
BUILD_FOLDER = .
TEST_FOLDER = tests

hello: $(SRC_FOLDER)/main.cpp $(SRC_FOLDER)/hello.cpp $(SRC_FOLDER)/hello.h
	$(COMPILER) $(FLAGS) -o $(BUILD_FOLDER)/hello $(SRC_FOLDER)/main.cpp $(SRC_FOLDER)/hello.cpp

test-cpp: $(TEST_FOLDER)/test_hello.cpp $(SRC_FOLDER)/hello.h
	$(COMPILER) $(FLAGS) -o $(BUILD_FOLDER)/test_hello $(TEST_FOLDER)/test_hello.cpp $(SRC_FOLDER)/hello.cpp
	$(BUILD_FOLDER)/test_hello

test-python: $(TEST_FOLDER)/test_hello.cpp $(SRC_FOLDER)/hello.h
	$(COMPILER) $(FLAGS) $(SHARED_FLAGS) -o $(BUILD_FOLDER)/test_hello.so $(TEST_FOLDER)/test_hello.cpp $(SRC_FOLDER)/hello.cpp
	pytest $(TEST_FOLDER)/test_hello.py

clean:
	rm -f $(BUILD_FOLDER)/hello $(BUILD_FOLDER)/test_hello $(BUILD_FOLDER)/test_hello.so