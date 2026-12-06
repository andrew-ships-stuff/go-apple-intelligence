// Command fminstall downloads and installs the native dylib required by the
// fm package of github.com/andrew-ships-stuff/go-apple-intelligence.
//
// Usage:
//
//	go run github.com/andrew-ships-stuff/go-apple-intelligence/cmd/fminstall@latest
//
// By default it installs libFoundationModels.dylib to /usr/local/lib, a
// default dyld search path, so binaries built against the library need no
// rpath or environment variables at runtime.
//
// Flags:
//
//	-version   release tag to install (e.g. v0.1.0), or "latest" (default)
//	-prefix    directory to install into (default /usr/local/lib)
//	-dry-run   download and verify only; do not install
//
// If you install somewhere other than /usr/local/lib, your build must add
// the directory to the linker search path and embed an rpath, e.g.:
//
//	CGO_ENABLED=1 CGO_LDFLAGS="-L/path/to/lib" go build -ldflags="-r /path/to/lib" ./...
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
)

const (
	repo          = "andrew-ships-stuff/go-apple-intelligence"
	dylibName     = "libFoundationModels.dylib"
	defaultPrefix = "/usr/local/lib"
	// Mach-O 64-bit magic (little-endian), first bytes of a valid dylib.
	machOMagic64 = "\xcf\xfa\xed\xfe"
	// Anything smaller than this is not a real Foundation Models dylib.
	minDylibSize = 100 * 1024
)

func main() {
	version := flag.String("version", "latest", `release tag to install (e.g. v0.1.0), or "latest"`)
	prefix := flag.String("prefix", defaultPrefix, "directory to install the dylib into")
	dryRun := flag.Bool("dry-run", false, "download and verify only; do not install")
	flag.Parse()

	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		die("fminstall installs a macOS Apple Silicon dylib (got %s/%s); build it from source instead with 'make build-native'",
			runtime.GOOS, runtime.GOARCH)
	}

	url := releaseURL(*version)
	fmt.Printf("Downloading %s from %s\n", dylibName, url)

	tmp, err := download(url)
	if err != nil {
		die("download failed: %v", err)
	}
	defer os.Remove(tmp)

	if err := verify(tmp); err != nil {
		die("%v", err)
	}
	newSum, err := fileSHA256(tmp)
	if err != nil {
		die("%v", err)
	}
	fmt.Printf("Downloaded and verified %s (sha256 %s)\n", dylibName, newSum)

	if *dryRun {
		fmt.Printf("Dry run: leaving the file at %s\n", tmp)
		return
	}

	dst := filepath.Join(*prefix, dylibName)
	if oldSum, err := fileSHA256(dst); err == nil && oldSum == newSum {
		fmt.Printf("%s is already installed and up to date\n", dst)
		return
	}

	if err := install(tmp, dst, *prefix); err != nil {
		die("install failed: %v", err)
	}
	fmt.Printf("Installed %s\n\n", dst)

	if *prefix == defaultPrefix {
		fmt.Println("Done. Build your app with plain:")
		fmt.Println("    CGO_ENABLED=1 go build ./...")
	} else {
		fmt.Println("Note: this directory is not a default dyld search path.")
		fmt.Printf("Build your app with:\n")
		fmt.Printf("    CGO_ENABLED=1 CGO_LDFLAGS=\"-L%s\" go build -ldflags=\"-r %s\" ./...\n", *prefix, *prefix)
	}
}

func releaseURL(version string) string {
	base := "https://github.com/" + repo + "/releases"
	if version == "latest" {
		return base + "/latest/download/" + dylibName
	}
	return fmt.Sprintf("%s/download/%s/%s", base, version, dylibName)
}

func download(url string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GET %s: %s", url, resp.Status)
	}

	tmp, err := os.CreateTemp("", "libFoundationModels-*.dylib")
	if err != nil {
		return "", err
	}
	defer tmp.Close()

	n, err := io.Copy(tmp, resp.Body)
	if err != nil {
		return "", err
	}
	if n < minDylibSize {
		return "", fmt.Errorf("downloaded only %d bytes — unexpected payload", n)
	}
	return tmp.Name(), nil
}

// verify checks that the file is a plausible Mach-O 64-bit dylib.
func verify(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var magic [4]byte
	if _, err := f.Read(magic[:]); err != nil {
		return err
	}
	if string(magic[:]) != machOMagic64 {
		return fmt.Errorf("%s does not look like a Mach-O 64-bit dylib", path)
	}
	return nil
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// install copies the dylib into prefix, escalating to sudo when the
// directory is not writable (or creatable) by the current user.
func install(src, dst, prefix string) error {
	if err := os.MkdirAll(prefix, 0o755); err != nil {
		return sudoInstall(src, dst, prefix)
	}
	if syscall.Access(prefix, 2) != nil { // W_OK
		return sudoInstall(src, dst, prefix)
	}
	return run("install", "-m", "0755", src, dst)
}

func sudoInstall(src, dst, prefix string) error {
	fmt.Printf("Installing to %s requires administrator privileges\n", prefix)
	if err := run("sudo", "mkdir", "-p", prefix); err != nil {
		return err
	}
	return run("sudo", "install", "-m", "0755", src, dst)
}

func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func die(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "fminstall: "+format+"\n", args...)
	os.Exit(1)
}
