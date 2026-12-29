package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

// A pretend serial line, with a GPS talking at the other end.
func TestDarwinSerial(t *testing.T) {
	m, err := unix.Open("/dev/ptmx", unix.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(m)
	name := make([]byte, 128)
	for _, x := range []struct {
		req uint
		arg uintptr
	}{{unix.TIOCPTYGRANT, 0}, {unix.TIOCPTYUNLK, 0}, {unix.TIOCPTYGNAME, uintptr(unsafe.Pointer(&name[0]))}} {
		if _, _, e := unix.Syscall(unix.SYS_IOCTL, uintptr(m), uintptr(x.req), x.arg); e != 0 {
			t.Fatal(e)
		}
	}
	port := string(name[:bytes.IndexByte(name, 0)])
	p, err := openSerial(port, 9600)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	began := time.Now()
	if n, err := p.Read(make([]byte, 16)); n != 0 || err != nil || time.Since(began) > 2*time.Second {
		t.Fatalf("a quiet line gave %d, %v after %v", n, err, time.Since(began))
	}
	go func() {
		for range 6 {
			s := "GPRMC," + time.Now().UTC().Format("150405.00") + ",A,3944.3520,N,10459.4200,W,0.0,0.0," + time.Now().UTC().Format("020106") + ",,"
			var x byte
			for i := range len(s) {
				x ^= s[i]
			}
			unix.Write(m, fmt.Appendf(nil, "$%s*%02X\r\n", s, x))
			time.Sleep(200 * time.Millisecond)
		}
	}()
	fix, err := listenGPS(p, 9600, 3*time.Second, time.Now().Add(5*time.Second))
	if err != nil || fix.Lat < 39.7 || fix.Lat > 39.8 {
		t.Fatalf("%+v, %v", fix, err)
	}
}

func TestDarwinSystem(t *testing.T) {
	if v := osVersion(); !strings.HasPrefix(v, "macOS 1") && !strings.HasPrefix(v, "macOS 2") {
		t.Error(v)
	} else {
		t.Log(v)
	}
	if v := fileVersion("/System/Applications/Calculator.app"); v == "" {
		t.Error("no version was read from Calculator")
	}
	if len(registryApps()) == 0 || selfUpdates || pageText == nil {
		t.Error("the Mac parts are not in use")
	}
	t.Log("on battery:", onBattery(), "ports:", serialPorts())
	if err := shellOpen("/no/such/file", "", ""); err == nil {
		t.Error("opening a missing file gave no error")
	}
	if d := documentsDir(); d == "" || os.Getenv("HOME") == "" {
		t.Error("no Documents folder")
	}
}
