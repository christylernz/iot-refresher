
from ctypes import CDLL
import ctypes
import pytest



@pytest.fixture
def lib():
    lib = CDLL("./test_hello.so")
    lib.get_hello_message.restype = ctypes.c_char_p
    yield lib

@pytest.mark.parametrize("expected", ["Hello, World!"])
def test_hello_world(lib, expected):
    actual = lib.get_hello_message()
    assert actual == b"Hello, World!"#expected