#include <string>
#include "hello.h"

static std::string message = "Hello, World!";

extern "C"
{

    const char *get_hello_message()
    {
        return message.c_str();
    }
}