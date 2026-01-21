#include <string>
#include <cassert>
#include <iostream>
#include "../src/hello.h"

void test_hello_world()
{
    std::string expected = "Hello, World!";
    std::string actual = get_hello_message();
    assert(expected == actual);
    std::cout << "Test get_hello_message passed\n";
}

int main()
{
    test_hello_world();
    std::cout << "My first test passed!" << std::endl;
    return 0;
}