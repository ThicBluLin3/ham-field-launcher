package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func shortcutDirs() []string {
	var out []string
	for _, id := range []*windows.KNOWNFOLDERID{windows.FOLDERID_Programs, windows.FOLDERID_CommonPrograms, windows.FOLDERID_Desktop, windows.FOLDERID_PublicDesktop} {
		if p, err := windows.KnownFolderPath(id, 0); err == nil {
			out = append(out, p)
		}
	}
	return out
}

func programRoots() []string {
	var out []string
	add := func(p string) {
		if p != "" {
			out = append(out, p)
		}
	}
	add(os.Getenv("ProgramW6432"))
	add(os.Getenv("ProgramFiles"))
	add(os.Getenv("ProgramFiles(x86)"))
	if l := os.Getenv("LOCALAPPDATA"); l != "" {
		add(filepath.Join(l, "Programs"))
	}
	return out
}

func runningExes() map[string]bool {
	out := map[string]bool{}
	h, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return out
	}
	defer windows.CloseHandle(h)
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = windows.Process32First(h, &e); err == nil; err = windows.Process32Next(h, &e) {
		out[strings.ToLower(windows.UTF16ToString(e.ExeFile[:]))] = true
	}
	return out
}

// shellOpen starts a file the way a double-click does, so shortcuts, and
// programs that ask for administrator rights, both work.
func shellOpen(path, args, dir string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED|windows.COINIT_DISABLE_OLE1DDE) == nil {
		defer windows.CoUninitialize()
	}
	if dir == "" && strings.EqualFold(filepath.Ext(path), ".exe") {
		dir = filepath.Dir(path)
	}
	opt := func(s string) *uint16 {
		if s == "" {
			return nil
		}
		p, _ := windows.UTF16PtrFromString(s)
		return p
	}
	verb, _ := windows.UTF16PtrFromString("open")
	err := windows.ShellExecute(0, verb, opt(path), opt(args), opt(dir), windows.SW_SHOWNORMAL)
	if errors.Is(err, windows.ERROR_CANCELLED) {
		return errors.New("Windows permission was not given")
	}
	return err
}

// showFile opens the folder a file is in, with the file selected.
func showFile(path string) error {
	return shellOpen(filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"), `/select,"`+path+`"`, "")
}

func documentsDir() string {
	p, _ := windows.KnownFolderPath(windows.FOLDERID_Documents, 0)
	return p
}

type openFileName struct {
	size                         uint32
	owner, instance              uintptr
	filter, customFilter         *uint16
	maxCustomFilter, filterIndex uint32
	file                         *uint16
	maxFile                      uint32
	fileTitle                    *uint16
	maxFileTitle                 uint32
	initialDir, title            *uint16
	flags                        uint32
	fileOffset, fileExtension    uint16
	defExt                       *uint16
	custData, hook               uintptr
	templateName                 *uint16
	pvReserved                   uintptr
	dwReserved, flagsEx          uint32
}

func pickFile() (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED) == nil {
		defer windows.CoUninitialize()
	}
	buf := make([]uint16, 4096)
	filter := append(windows.StringToUTF16("Programs"), windows.StringToUTF16("*.exe;*.lnk;*.bat;*.cmd")...)
	filter = append(filter, append(windows.StringToUTF16("All files"), windows.StringToUTF16("*.*")...)...)
	filter = append(filter, 0)
	title, _ := windows.UTF16PtrFromString("Choose a program")
	o := openFileName{owner: uintptr(windows.GetForegroundWindow()), filter: &filter[0], file: &buf[0], maxFile: uint32(len(buf)), title: title,
		flags: 0x00080000 | 0x00001000 | 0x00000008 | 0x00000004 | 0x00100000} // explorer, must exist, keep folder, no read-only box, keep links
	o.size = uint32(unsafe.Sizeof(o))
	ok, _, _ := windows.NewLazySystemDLL("comdlg32.dll").NewProc("GetOpenFileNameW").Call(uintptr(unsafe.Pointer(&o)))
	runtime.KeepAlive(filter)
	if ok == 0 {
		return "", nil // cancelled
	}
	return windows.UTF16ToString(buf), nil
}

func messageBox(title, text string) {
	t, _ := windows.UTF16PtrFromString(title)
	m, _ := windows.UTF16PtrFromString(text)
	windows.MessageBox(0, m, t, windows.MB_ICONERROR|windows.MB_SETFOREGROUND)
}

func findBrowser() string {
	for _, exe := range []string{"msedge.exe", "chrome.exe"} {
		for _, root := range []registry.Key{registry.LOCAL_MACHINE, registry.CURRENT_USER} {
			k, err := registry.OpenKey(root, `SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths\`+exe, registry.QUERY_VALUE)
			if err != nil {
				continue
			}
			p, _, err := k.GetStringValue("")
			k.Close()
			p = strings.Trim(p, `"`)
			if _, err2 := os.Stat(p); err == nil && err2 == nil {
				return p
			}
		}
		for _, r := range programRoots() {
			for _, sub := range []string{`Microsoft\Edge\Application`, `Google\Chrome\Application`} {
				p := filepath.Join(r, sub, exe)
				if _, err := os.Stat(p); err == nil {
					return p
				}
			}
		}
	}
	return ""
}

func openWindow(url, dir string) {
	if b := findBrowser(); b != "" {
		c := exec.Command(b, "--app="+url, "--user-data-dir="+filepath.Join(dir, "window"), "--window-size=1240,820",
			"--no-first-run", "--no-default-browser-check", "--disable-sync",
			// Keep the clock and the station ID timer exact behind other windows.
			"--disable-background-timer-throttling", "--disable-renderer-backgrounding", "--disable-backgrounding-occluded-windows")
		c.SysProcAttr = &syscall.SysProcAttr{}
		if err := c.Start(); err == nil {
			go c.Wait()
			return
		}
	}
	if err := shellOpen(url, "", ""); err != nil {
		fatal(fmt.Sprintf("No web browser could be opened. Install Microsoft Edge, then start again.\n%v", err))
	}
}

type installedApp struct{ name, version, icon, dir string }

// installedApps reads the list behind "Installed apps" in Windows Settings.
func installedApps() []installedApp {
	var out []installedApp
	const key = `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`
	for _, v := range []struct {
		root registry.Key
		view uint32
	}{{registry.LOCAL_MACHINE, registry.WOW64_64KEY}, {registry.LOCAL_MACHINE, registry.WOW64_32KEY}, {registry.CURRENT_USER, 0}} {
		k, err := registry.OpenKey(v.root, key, registry.READ|v.view)
		if err != nil {
			continue
		}
		names, _ := k.ReadSubKeyNames(-1)
		k.Close()
		for _, n := range names {
			a, err := registry.OpenKey(v.root, key+`\`+n, registry.QUERY_VALUE|v.view)
			if err != nil {
				continue
			}
			var x installedApp
			x.name, _, _ = a.GetStringValue("DisplayName")
			x.version, _, _ = a.GetStringValue("DisplayVersion")
			x.icon, _, _ = a.GetStringValue("DisplayIcon")
			x.dir, _, _ = a.GetStringValue("InstallLocation")
			system, _, _ := a.GetIntegerValue("SystemComponent")
			a.Close()
			if x.name != "" && system != 1 {
				out = append(out, x)
			}
		}
	}
	return out
}

func registryApps() []App {
	var out []App
	for _, x := range installedApps() {
		p := exeFromIcon(os.ExpandEnv(x.icon))
		if p == "" || !canOpen(p) {
			p = mainExe(strings.Trim(x.dir, `" `), x.name)
		}
		if p != "" {
			out = append(out, App{Name: x.name, Path: p, Source: "Installed programs"})
		}
	}
	return out
}

func registryVersions() [][2]string {
	var out [][2]string
	for _, x := range installedApps() {
		out = append(out, [2]string{x.name, x.version})
	}
	return out
}

// fileVersion reads the version written inside a program file.
func fileVersion(path string) string {
	if !strings.EqualFold(filepath.Ext(path), ".exe") {
		return ""
	}
	n, err := windows.GetFileVersionInfoSize(path, nil)
	if err != nil || n == 0 {
		return ""
	}
	b := make([]byte, n)
	if windows.GetFileVersionInfo(path, 0, n, unsafe.Pointer(&b[0])) != nil {
		return ""
	}
	var f *windows.VS_FIXEDFILEINFO
	var l uint32
	if windows.VerQueryValue(unsafe.Pointer(&b[0]), `\`, unsafe.Pointer(&f), &l) != nil || f == nil || f.FileVersionMS|f.FileVersionLS == 0 {
		return ""
	}
	return fmt.Sprintf("%d.%d.%d.%d", f.FileVersionMS>>16, f.FileVersionMS&0xffff, f.FileVersionLS>>16, f.FileVersionLS&0xffff)
}

func onBattery() bool {
	var s struct {
		ac, flag, percent, saver byte
		life, full               uint32
	}
	ok, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetSystemPowerStatus").Call(uintptr(unsafe.Pointer(&s)))
	return ok != 0 && s.ac == 0
}

type shellExecuteInfo struct {
	size, mask              uint32
	owner                   uintptr
	verb, file, params, dir *uint16
	show                    int32
	instance, idList        uintptr
	class                   *uint16
	classKey                uintptr
	hotKey                  uint32
	icon                    uintptr
	process                 windows.Handle
}

// runInstaller starts an installer, with the Windows permission prompt it asks
// for, and waits for it to end.
func runInstaller(path, args string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED|windows.COINIT_DISABLE_OLE1DDE) == nil {
		defer windows.CoUninitialize()
	}
	verb, _ := windows.UTF16PtrFromString("open")
	file, _ := windows.UTF16PtrFromString(path)
	params, _ := windows.UTF16PtrFromString(args)
	x := shellExecuteInfo{mask: 0x40 | 0x100, verb: verb, file: file, params: params, show: windows.SW_SHOWNORMAL} // keep the process handle, start before returning
	x.size = uint32(unsafe.Sizeof(x))
	ok, _, err := windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW").Call(uintptr(unsafe.Pointer(&x)))
	if ok == 0 {
		if errors.Is(err, windows.ERROR_CANCELLED) {
			return errors.New("Windows permission was not given")
		}
		return err
	}
	if x.process == 0 {
		return errors.New("the installer could not be followed")
	}
	defer windows.CloseHandle(x.process)
	if r, _ := windows.WaitForSingleObject(x.process, 15*60*1000); r != windows.WAIT_OBJECT_0 {
		return errors.New("the installer did not finish within 15 minutes")
	}
	var code uint32
	if err := windows.GetExitCodeProcess(x.process, &code); err != nil {
		return err
	}
	if code != 0 && code != 3010 { // 3010: done, restart needed
		return fmt.Errorf("the installer stopped with code %d", code)
	}
	return nil
}

func winget(limit time.Duration, args ...string) (string, error) {
	exe := filepath.Join(os.Getenv("LOCALAPPDATA"), `Microsoft\WindowsApps\winget.exe`)
	if _, err := os.Lstat(exe); err != nil {
		return "", os.ErrNotExist
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	c := exec.CommandContext(ctx, exe, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	b, err := c.Output()
	return string(b), err
}

// wingetUpgrades asks Windows' own package manager what can be updated. A PC
// without it is not an error; those programs are then checked another way.
func wingetUpgrades() ([]wingetRow, error) {
	out, err := winget(3*time.Minute, "upgrade", "--source", "winget", "--disable-interactivity")
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	rows := parseWinget(out)
	if err != nil && len(rows) == 0 {
		var x *exec.ExitError
		if errors.As(err, &x) && (uint32(x.ExitCode()) == 0x8a15002b || uint32(x.ExitCode()) == 0x8a150014) { // nothing to update
			return nil, nil
		}
		return nil, errors.New("Windows could not list updates")
	}
	return rows, nil
}

// wingetInstall runs winget with the verb install or upgrade.
func wingetInstall(verb, id string) error {
	out, err := winget(45*time.Minute, verb, "--id", id, "--exact", "--source", "winget", "--silent", "--accept-package-agreements", "--disable-interactivity")
	if err != nil {
		log.Printf("winget %s %s: %v\n%s", verb, id, err, out)
		return errors.New("Windows could not install it")
	}
	return nil
}

func searchRoots() []scanRoot {
	var out []scanRoot
	for _, p := range programRoots() {
		out = append(out, scanRoot{p, 4})
	}
	if l := os.Getenv("LOCALAPPDATA"); l != "" {
		out = append(out, scanRoot{l, 3})
	}
	for _, id := range []*windows.KNOWNFOLDERID{windows.FOLDERID_RoamingAppData, windows.FOLDERID_Desktop, windows.FOLDERID_Downloads, windows.FOLDERID_Documents} {
		if p, err := windows.KnownFolderPath(id, 0); err == nil {
			out = append(out, scanRoot{p, 3})
		}
	}
	if exe, err := os.Executable(); err == nil { // programs carried on the same USB stick
		out = append(out, scanRoot{filepath.Dir(exe), 4})
	}
	mask, _ := windows.GetLogicalDrives()
	for i := range 26 {
		if mask&(1<<i) == 0 {
			continue
		}
		root := string(rune('A'+i)) + `:\`
		p, _ := windows.UTF16PtrFromString(root)
		if windows.GetDriveType(p) == windows.DRIVE_FIXED {
			out = append(out, scanRoot{root, 4})
		}
	}
	return out
}

// comObject is any COM object, seen as its table of functions.
type comObject struct{ table *[12]uintptr }

func (o *comObject) call(slot int, args ...uintptr) bool {
	hr, _, _ := syscall.SyscallN(o.table[slot], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	return hr == 0
}

func (o *comObject) release() { o.call(2) }

var (
	iidShellItem    = windows.GUID{Data1: 0x43826d1e, Data2: 0xe718, Data3: 0x42ee, Data4: [8]byte{0xbc, 0x55, 0xa1, 0xe2, 0x61, 0xc3, 0x7b, 0xfe}}
	iidShellFolder  = windows.GUID{Data1: 0x000214e6, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
	bhidShellFolder = windows.GUID{Data1: 0x3981e224, Data2: 0xf559, Data3: 0x11d3, Data4: [8]byte{0x8e, 0x3a, 0x00, 0xc0, 0x4f, 0x68, 0x37, 0xd5}}
)

// meteredNetwork tells whether Windows counts the data used on the present
// connection, as it does for most phone hotspots.
func meteredNetwork() bool {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED) == nil {
		defer windows.CoUninitialize()
	}
	class := windows.GUID{Data1: 0xdcb00c01, Data2: 0x570f, Data3: 0x4a9b, Data4: [8]byte{0x8d, 0x69, 0x19, 0x9f, 0xdb, 0xa5, 0x72, 0x3b}} // NetworkListManager
	iid := windows.GUID{Data1: 0xdcb00008, Data2: 0x570f, Data3: 0x4a9b, Data4: [8]byte{0x8d, 0x69, 0x19, 0x9f, 0xdb, 0xa5, 0x72, 0x3b}}   // INetworkCostManager
	var m *comObject
	const anyServer = 0x17
	hr, _, _ := windows.NewLazySystemDLL("ole32.dll").NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&class)), 0, anyServer, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&m)))
	if hr != 0 || m == nil {
		return false
	}
	defer m.release()
	var cost uint32
	if !m.call(3, uintptr(unsafe.Pointer(&cost)), 0) { // GetCost
		return false
	}
	const fixed, variable, overLimit, roaming = 0x2, 0x4, 0x10000, 0x40000
	return cost&(fixed|variable|overLimit|roaming) != 0
}

// folderItems lists a Windows shell folder as pairs of name and address.
func folderItems(folder string) [][2]string {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED) == nil {
		defer windows.CoUninitialize()
	}
	path, _ := windows.UTF16PtrFromString(folder)
	var item, dir, list *comObject
	hr, _, _ := windows.NewLazySystemDLL("shell32.dll").NewProc("SHCreateItemFromParsingName").Call(
		uintptr(unsafe.Pointer(path)), 0, uintptr(unsafe.Pointer(&iidShellItem)), uintptr(unsafe.Pointer(&item)))
	if hr != 0 || item == nil {
		log.Printf("%s cannot be read: %#x", folder, uint32(hr))
		return nil
	}
	defer item.release()
	if !item.call(3, 0, uintptr(unsafe.Pointer(&bhidShellFolder)), uintptr(unsafe.Pointer(&iidShellFolder)), uintptr(unsafe.Pointer(&dir))) || dir == nil {
		log.Printf("%s cannot be opened", folder)
		return nil
	}
	defer dir.release()
	if !dir.call(4, 0, 0x20|0x40, uintptr(unsafe.Pointer(&list))) || list == nil { // folders and items
		log.Printf("%s cannot be listed", folder)
		return nil
	}
	defer list.release()
	toStr := windows.NewLazySystemDLL("shlwapi.dll").NewProc("StrRetToStrW")
	name := func(id unsafe.Pointer, form uintptr) string {
		var ret [272]byte // STRRET
		var p *uint16
		if !dir.call(11, uintptr(id), form, uintptr(unsafe.Pointer(&ret))) {
			return ""
		}
		if hr, _, _ := toStr.Call(uintptr(unsafe.Pointer(&ret)), uintptr(id), uintptr(unsafe.Pointer(&p))); hr != 0 || p == nil {
			return ""
		}
		defer windows.CoTaskMemFree(unsafe.Pointer(p))
		return windows.UTF16PtrToString(p)
	}
	var out [][2]string
	for {
		var id unsafe.Pointer
		var n uint32
		if !list.call(3, 1, uintptr(unsafe.Pointer(&id)), uintptr(unsafe.Pointer(&n))) || n == 0 {
			return out
		}
		out = append(out, [2]string{name(id, 0), name(id, 0x8001)}) // name shown, address inside the folder
		windows.CoTaskMemFree(id)
	}
}

// storeApps reads Windows' full app list, the only place that Microsoft Store
// apps are listed.
func storeApps() []App { return appList(folderItems("shell:AppsFolder")) }

// runningFile is where Windows says this program's file is now, which follows
// a move that os.Executable does not see.
func runningFile() string {
	b := make([]uint16, 32768)
	n := uint32(len(b))
	if windows.QueryFullProcessImageName(windows.CurrentProcess(), 0, &b[0], &n) != nil {
		return ""
	}
	return windows.UTF16ToString(b[:n])
}

func osVersion() string {
	v := windows.RtlGetVersion()
	name, bits := "Windows 10", "32-bit"
	if v.BuildNumber >= 22000 {
		name = "Windows 11"
	}
	if os.Getenv("ProgramW6432") != "" {
		bits = "64-bit"
	}
	_, err := os.Lstat(filepath.Join(os.Getenv("LOCALAPPDATA"), `Microsoft\WindowsApps\winget.exe`))
	pack := "with winget"
	if err != nil {
		pack = "without winget"
	}
	return fmt.Sprintf("%s, build %d.%d.%d, %s, %s", name, v.MajorVersion, v.MinorVersion, v.BuildNumber, bits, pack)
}

func detach() bool                   { return false } // only a Mac needs it
func showWindow(string, string) bool { return false }
func closeWindow()                   {}

func windowOpen() (open, own bool) { return false, false }
