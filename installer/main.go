package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"
)

const repository = "jasonburns201/whiskey"
const manifestURL = "https://github.com/" + repository + "/releases/latest/download/install.json"

var httpClient = &http.Client{Timeout: 10 * time.Minute}
var digestPattern = regexp.MustCompile("^[0-9a-f]{64}$")

type pack struct {
	SHA256  string
	Members map[string]string
}
type manifest struct {
	Schema         int
	Tag, Version   string
	Launcher, Core string
	Base           pack
}

func readURL(url string) (io.ReadCloser, error) {
	res, err := httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, fmt.Errorf("%s returned %s", url, res.Status)
	}
	return res.Body, nil
}
func hashFile(path string) string {
	f, e := os.Open(path)
	if e != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	if _, e = io.Copy(h, f); e != nil {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}
func stageFile(dir string, r io.Reader, expected string) (string, error) {
	f, e := os.CreateTemp(dir, "part-")
	if e != nil {
		return "", e
	}
	h := sha256.New()
	_, err := io.Copy(io.MultiWriter(f, h), r)
	closeErr := f.Close()
	if err != nil {
		return "", err
	}
	if closeErr != nil {
		return "", closeErr
	}
	if hex.EncodeToString(h.Sum(nil)) != expected {
		return "", errors.New("download failed SHA-256 verification")
	}
	return f.Name(), nil
}
func download(dir, url, hash string) (string, error) {
	r, e := readURL(url)
	if e != nil {
		return "", e
	}
	defer r.Close()
	return stageFile(dir, r, hash)
}
func safeMember(s string) bool {
	if !filepath.IsLocal(filepath.FromSlash(s)) || strings.ContainsAny(s, "\\:") || filepath.ToSlash(filepath.Clean(s)) != s {
		return false
	}
	switch s {
	case "SDL3.dll", "sdl3-license.txt", "LICENSE", "License.txt", "Credits.txt", "D3D12/D3D12Core.dll", "D3D12/LICENSE.txt", "D3D12/LICENSE-CODE.txt":
		return true
	}
	return strings.HasPrefix(s, "shader-replace/") && strings.Count(s, "/") == 1
}
func exclusiveLock(path string) (func(), error) {
	p, e := syscall.UTF16PtrFromString(path)
	if e != nil {
		return nil, e
	}
	h, e := syscall.CreateFile(p, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if e != nil {
		return nil, fmt.Errorf("cannot lock the installation (another update may be running): %w", e)
	}
	return func() { syscall.CloseHandle(h) }, nil
}
func update(root string) error {
	run := filepath.Join(root, "run")
	if e := os.MkdirAll(run, 0755); e != nil {
		return e
	}
	unlock, e := exclusiveLock(filepath.Join(root, "update.lock"))
	if e != nil {
		return e
	}
	defer unlock()
	r, e := readURL(manifestURL)
	if e != nil {
		return e
	}
	defer r.Close()
	var m manifest
	if e = json.NewDecoder(io.LimitReader(r, 1024*1024)).Decode(&m); e != nil {
		return e
	}
	if m.Schema != 1 || !regexp.MustCompile("^live-[0-9]+-[0-9]+$").MatchString(m.Tag) || !digestPattern.MatchString(m.Base.SHA256) || !digestPattern.MatchString(m.Core) || !digestPattern.MatchString(m.Launcher) || len(m.Base.Members) == 0 {
		return errors.New("invalid release manifest")
	}
	raw := "https://raw.githubusercontent.com/" + repository + "/" + m.Tag + "/"
	stage, e := os.MkdirTemp(root, "stage-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(stage)
	pending := map[string]string{}
	for _, item := range []struct{ name, hash string }{{"Whiskey.exe", m.Launcher}, {"vodka.exe", m.Core}} {
		if hashFile(filepath.Join(run, item.name)) == item.hash {
			continue
		}
		fmt.Println("Downloading", item.name, "for Whiskey", m.Version)
		pending[item.name], e = download(stage, raw+"release/"+item.name, item.hash)
		if e != nil {
			return e
		}
	}
	needed := map[string]string{}
	for name, h := range m.Base.Members {
		if !safeMember(name) || !digestPattern.MatchString(h) {
			return errors.New("invalid runtime member")
		}
		if hashFile(filepath.Join(run, name)) != h {
			needed[name] = h
		}
	}
	if len(needed) > 0 {
		fmt.Println("Downloading runtime libraries and shaders...")
		pkg, e := download(stage, raw+"installer/runtime-base.zip", m.Base.SHA256)
		if e != nil {
			return e
		}
		z, e := zip.OpenReader(pkg)
		if e != nil {
			return e
		}
		defer z.Close()
		for _, member := range z.File {
			name := strings.ReplaceAll(member.Name, "\\", "/")
			h, ok := needed[name]
			if !ok {
				continue
			}
			rd, e := member.Open()
			if e != nil {
				return e
			}
			pending[name], e = stageFile(stage, rd, h)
			rd.Close()
			if e != nil {
				return e
			}
			delete(needed, name)
		}
		if len(needed) > 0 {
			return errors.New("incomplete runtime package")
		}
	}
	names := make([]string, 0, len(pending))
	for name := range pending {
		names = append(names, name)
	}
	sort.Strings(names)
	// Replace each verified file atomically. An interrupted update is repaired before the next launch.
	if e = os.WriteFile(filepath.Join(root, "update.pending"), nil, 0600); e != nil {
		return e
	}
	for _, name := range names {
		dest := filepath.Join(run, name)
		if e = os.MkdirAll(filepath.Dir(dest), 0755); e != nil {
			return e
		}
		if e = os.Rename(pending[name], dest); e != nil {
			return fmt.Errorf("close Whiskey and the game, then retry: %w", e)
		}
	}
	if e = os.Remove(filepath.Join(root, "update.pending")); e != nil {
		return e
	}
	fmt.Println("Whiskey", m.Version, "is ready.")
	return nil
}

func ensureWebView() error {
	ps := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	script := "$ErrorActionPreference='Stop'; $key='Microsoft/EdgeUpdate/Clients/{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}'; foreach($prefix in 'HKCU:/Software','HKLM:/Software/WOW6432Node','HKLM:/Software'){if((Get-ItemProperty ($prefix+'/'+$key) -ErrorAction SilentlyContinue).pv -match '^[1-9]'){exit 0}};exit 1"
	if exec.Command(ps, "-NoProfile", "-NonInteractive", "-Command", script).Run() == nil {
		return nil
	}
	fmt.Println("Installing Microsoft Edge WebView2...")
	dir, e := os.MkdirTemp("", "whiskey-webview-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "MicrosoftEdgeWebview2Setup.exe")
	r, e := readURL("https://go.microsoft.com/fwlink/p/?LinkId=2124703")
	if e != nil {
		return e
	}
	defer r.Close()
	f, e := os.Create(path)
	if e != nil {
		return e
	}
	_, e = io.Copy(f, r)
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	verify := exec.Command(ps, "-NoProfile", "-NonInteractive", "-Command", "$s=Get-AuthenticodeSignature -LiteralPath $env:WHISKEY_WEBVIEW_PATH; if($s.Status -ne 'Valid' -or $s.SignerCertificate.GetNameInfo('SimpleName',$false) -ne 'Microsoft Corporation'){exit 1}")
	verify.Env = append(os.Environ(), "WHISKEY_WEBVIEW_PATH="+path)
	if e = verify.Run(); e != nil {
		return errors.New("could not verify the Microsoft WebView2 installer")
	}
	return exec.Command(path, "/silent", "/install").Run()
}
func needsInstall(root string) bool {
	if _, err := os.Stat(filepath.Join(root, "update.pending")); !os.IsNotExist(err) {
		return true
	}
	for _, file := range []string{"Whiskey.exe", "vodka.exe"} {
		info, err := os.Stat(filepath.Join(root, "run", file))
		if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			return true
		}
	}
	return false
}

func launchOptions(root string) (bool, bool, error) {
	flag := filepath.Join(root, "auto-update.off")
	_, err := os.Stat(flag)
	if err != nil && !os.IsNotExist(err) {
		return false, false, err
	}
	enabled := os.IsNotExist(err)
	ps := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	cmd := exec.Command(ps, "-NoProfile", "-STA", "-Command", `
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Windows.Forms
[Windows.Forms.Application]::EnableVisualStyles()
$window = New-Object Windows.Forms.Form -Property @{
    Text = 'Whiskey by SoChilla'
    StartPosition = 'CenterScreen'
    FormBorderStyle = 'FixedDialog'
    MaximizeBox = $false
    ClientSize = New-Object Drawing.Size(360,122)
}
$auto = New-Object Windows.Forms.CheckBox -Property @{
    Text = 'Automatically install updates on launch'
    Checked = $env:WHISKEY_AUTO -eq 'true'
    AutoSize = $true
    Left = 20
    Top = 20
}
$play = New-Object Windows.Forms.Button -Property @{
    Text = 'Launch Whiskey'
    DialogResult = 'OK'
    Left = 184
    Top = 67
    Width = 156
    Height = 34
}
$once = New-Object Windows.Forms.Button -Property @{
    Text = 'Update now && launch'
    DialogResult = 'Yes'
    Left = 20
    Top = 67
    Width = 156
    Height = 34
}
$window.Controls.AddRange(@($auto,$play,$once))
$window.AcceptButton = $play
$result = $window.ShowDialog()
if ($result -in 'OK','Yes') {
    Write-Output "$result $($auto.Checked)"
}
`)
	cmd.Env = append(os.Environ(), fmt.Sprintf("WHISKEY_AUTO=%t", enabled))
	cmd.Stderr = os.Stderr
	output, err := cmd.Output()
	if err != nil || len(output) == 0 {
		return false, false, err
	}
	choice := strings.TrimSpace(string(output))
	auto := strings.HasSuffix(choice, " True")
	if auto != enabled {
		if auto {
			err = os.Remove(flag)
		} else if err = os.MkdirAll(root, 0755); err == nil {
			err = os.WriteFile(flag, nil, 0600)
		}
	}
	return true, auto || strings.HasPrefix(choice, "Yes ") || needsInstall(root), err
}

func main() {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		fmt.Fprintln(os.Stderr, "LOCALAPPDATA is unavailable")
		os.Exit(1)
	}
	root := filepath.Join(local, "Whiskey")
	dir := filepath.Dir(os.Args[0])
	if _, e := os.Stat(filepath.Join(dir, "run", "vodka.exe")); e == nil {
		root = dir
	}
	check := len(os.Args) == 2 && os.Args[1] == "--install-only"
	var e error
	refresh := true
	if !check {
		var launch bool
		launch, refresh, e = launchOptions(root)
		if !launch && e == nil {
			return
		}
	}
	if e == nil && refresh {
		fmt.Println("Whiskey by SoChilla - checking for updates...")
		e = update(root)
	}
	if e == nil {
		e = ensureWebView()
	}
	if e == nil && !check {
		run := filepath.Join(root, "run")
		cmd := exec.Command(filepath.Join(run, "Whiskey.exe"), os.Args[1:]...)
		cmd.Dir = run
		cmd.Env = append(os.Environ(), "WHISKEY_CHECKED_LAUNCH=1")
		e = cmd.Start()
	}
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		if !check {
			fmt.Println("Press Enter to close.")
			fmt.Scanln()
		}
		os.Exit(1)
	}
}
