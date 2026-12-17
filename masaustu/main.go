// Emreye Gotten Verme Gunu sitesini acar ve kendini Windows baslangicina ekler.
// "--kaldir" ile calistirilirsa baslangictan cikarir.
package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	siteURL = "https://aga-h.github.io/Emreyegottenvermegunu/"
	appName = "EmreyeGottenVermeGunu"
	runKey  = `Software\Microsoft\Windows\CurrentVersion\Run`
	exeName = appName + ".exe"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--kaldir" {
		if k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.SET_VALUE); err == nil {
			k.DeleteValue(appName)
			k.Close()
		}
		return
	}

	installForStartup()
	openSite()
}

// Exe'yi %LOCALAPPDATA% altina kopyalar (indirilen dosya silinse de calissin diye)
// ve oradaki kopyayi kullanicinin baslangic listesine yazar.
func installForStartup() {
	self, err := os.Executable()
	if err != nil {
		return
	}
	target := self
	if dir := os.Getenv("LOCALAPPDATA"); dir != "" {
		dest := filepath.Join(dir, appName, exeName)
		if strings.EqualFold(filepath.Clean(self), filepath.Clean(dest)) || copyFile(self, dest) == nil {
			target = dest
		}
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	k.SetStringValue(appName, `"`+target+`"`)
}

func openSite() {
	verb, _ := windows.UTF16PtrFromString("open")
	url, _ := windows.UTF16PtrFromString(siteURL)
	windows.ShellExecute(0, verb, url, nil, nil, windows.SW_SHOWNORMAL)
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	out.Close()
	return os.Rename(tmp, dst)
}
