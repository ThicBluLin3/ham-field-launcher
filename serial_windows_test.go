package main

import (
	"os"
	"testing"
	"time"
)

// Set HFL_TEST_COM to a port with a receiver on it.
func TestSerial(t *testing.T) {
	t.Log(osVersion(), serialPorts())
	port := os.Getenv("HFL_TEST_COM")
	if port == "" {
		t.Skip("no port to try")
	}
	p, err := openSerial(port, 4800)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	fix, err := listenGPS(p, 4800, 3*time.Second, time.Now().Add(8*time.Second))
	t.Log(fix, err)
	if err != nil {
		t.Fatal(err)
	}
}
