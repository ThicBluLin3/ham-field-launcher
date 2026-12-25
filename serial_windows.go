package main

import (
	"errors"
	"regexp"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	portsClass = windows.GUID{Data1: 0x4d36e978, Data2: 0xe325, Data3: 0x11ce, Data4: [8]byte{0xbf, 0xc1, 0x08, 0x00, 0x2b, 0xe1, 0x03, 0x18}}
	comInName  = regexp.MustCompile(`\s*\((COM\d+)\)$`)
)

// serialPorts lists the COM ports that are plugged in, without opening any.
func serialPorts() []GPSPort {
	out := []GPSPort{}
	set, err := windows.SetupDiGetClassDevsEx(&portsClass, "", 0, windows.DIGCF_PRESENT, 0, "")
	if err != nil {
		return out
	}
	defer set.Close()
	for i := 0; ; i++ {
		d, err := set.EnumDeviceInfo(i)
		if err != nil {
			if errors.Is(err, windows.ERROR_NO_MORE_ITEMS) {
				return out
			}
			if i > 255 {
				return out
			}
			continue
		}
		v, _ := set.DeviceRegistryProperty(d, windows.SPDRP_FRIENDLYNAME)
		name, _ := v.(string)
		if m := comInName.FindStringSubmatch(name); m != nil {
			out = append(out, GPSPort{Port: m[1], Name: strings.TrimSuffix(name, m[0])})
		}
	}
}

type comPort struct{ h windows.Handle }

// openSerial opens a port for reading, with the RTS and DTR lines off, because
// those are what key a radio.
func openSerial(port string, baud uint32) (serialPort, error) {
	name, err := windows.UTF16PtrFromString(`\\.\` + port)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(name, windows.GENERIC_READ, 0, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		if errors.Is(err, windows.ERROR_ACCESS_DENIED) || errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
			return nil, errors.New("another program is using the GPS. Close it and try again")
		}
		return nil, errors.New("the GPS could not be opened. Unplug it, plug it back in, and try again")
	}
	d := windows.DCB{}
	d.DCBlength = uint32(unsafe.Sizeof(d))
	if err = windows.GetCommState(h, &d); err == nil {
		d.BaudRate, d.Flags, d.ByteSize, d.Parity, d.StopBits = baud, 1, 8, 0, 0 // binary, no flow control
		if err = windows.SetCommState(h, &d); err == nil {
			// Answer as soon as there is anything, or after a tenth of a second.
			t := windows.CommTimeouts{ReadIntervalTimeout: ^uint32(0), ReadTotalTimeoutMultiplier: ^uint32(0), ReadTotalTimeoutConstant: 100}
			err = windows.SetCommTimeouts(h, &t)
		}
	}
	if err != nil {
		windows.CloseHandle(h)
		return nil, errors.New("the GPS could not be set up")
	}
	windows.PurgeComm(h, windows.PURGE_RXCLEAR)
	return comPort{h}, nil
}

func (c comPort) Read(b []byte) (int, error) {
	var n uint32
	begun := time.Now()
	err := windows.ReadFile(c.h, b, &n, nil)
	if err == nil && n == 0 && time.Since(begun) < 10*time.Millisecond {
		time.Sleep(20 * time.Millisecond) // a driver that does not wait
	}
	return int(n), err
}

func (c comPort) Close() error { return windows.CloseHandle(c.h) }
