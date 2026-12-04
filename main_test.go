package main

import "testing"

func TestSample(t *testing.T) {
    got := 1 + 1
    if got != 2 {
        t.Errorf("got %d; want 2", got)
    }
}
