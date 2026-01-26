package main

import "testing"

func TestGreeting(test *testing.T) {
	expected := "Hello World!"
	actual := getHelloMessage()
	if actual != expected {
		test.Errorf("Wanted %s but got %s", expected, actual)
	}
}
