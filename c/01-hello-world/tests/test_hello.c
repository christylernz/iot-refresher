#include <stdio.h>
#include <string.h>
#include <assert.h>
#include "../src/hello.h"

void test_hello_world()
{
    const char *expected = "Hello, World!";
    const char *actual = get_hello_message();
    assert(strcmp(expected, actual) == 0);
    printf("Test get_hello_message() passed: %s\n", actual);
}

int main()
{
    test_hello_world();
    printf("My first test passed!\n");
    return 0;
}
