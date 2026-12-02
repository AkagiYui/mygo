package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo/internal/nativelib"
)

func TestNativesOfTargetSimulatorKey(t *testing.T) {
	c := &Config{}
	pkgs := []nativePackage{{
		dir: "/fake/terminal",
		manifest: nativelib.Manifest{
			Libraries: []nativelib.Library{{
				Name: "libghostty-vt",
				Files: map[string]nativelib.File{
					"ios-arm64":           {Name: "libghostty-vt.dylib"},
					"ios-simulator-arm64": {Name: "libghostty-vt.dylib"},
				},
			}},
		},
	}}

	// Verify target prefix lookup distinguishes device vs simulator without
	// hitting the network (missing key must name ios-simulator/arm64).
	delete(pkgs[0].manifest.Libraries[0].Files, "ios-simulator-arm64")
	_, err := c.nativesOfTarget(pkgs, "ios", "arm64", "ios-simulator")
	if err == nil || !strings.Contains(err.Error(), "ios-simulator/arm64") {
		t.Fatalf("expected missing ios-simulator/arm64 error, got: %v", err)
	}
}

func TestStageIOSDylibFramework(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("install_name_tool requires macOS")
	}
	// Use a real Mach-O dylib from the system SDK or skip if unavailable.
	src := "/tmp/ghostty-vt-ios/lib/libghostty-vt.dylib"
	if _, err := os.Stat(src); err != nil {
		t.Skip("no local iOS dylib fixture available")
	}
	bundle := t.TempDir()
	cfg := &Config{Identifier: "com.example.app"}
	tc := &iosToolchain{simulator: false, minimumVersion: "17.0"}
	if err := tc.stageIOSDylibFramework(cfg, bundle, "libghostty-vt.dylib", src); err != nil {
		t.Fatalf("stageIOSDylibFramework failed: %v", err)
	}
	fwBin := filepath.Join(bundle, "Frameworks", "libghostty-vt.framework", "libghostty-vt")
	if info, err := os.Stat(fwBin); err != nil || info.Size() == 0 {
		t.Fatalf("expected framework binary at %s: %v", fwBin, err)
	}
	plistData, err := os.ReadFile(filepath.Join(bundle, "Frameworks", "libghostty-vt.framework", "Info.plist"))
	if err != nil {
		t.Fatalf("read framework Info.plist: %v", err)
	}
	plist := string(plistData)
	for _, want := range []string{"FMWK", "com.example.app.libghostty-vt", "17.0", "iPhoneOS"} {
		if !strings.Contains(plist, want) {
			t.Errorf("framework Info.plist missing %q:\n%s", want, plist)
		}
	}
}

func TestAndroidSkipABIWarning(t *testing.T) {
	msg := androidSkipABIWarning("armeabi-v7a", &missingNativeError{
		pkgDir:  "/path/to/plugins/terminal",
		library: "libghostty-vt",
		target:  "android/arm",
	})
	for _, want := range []string{"armeabi-v7a", `"terminal"`, "libghostty-vt", "android/arm", "android.abis", "64-bit"} {
		if !strings.Contains(msg, want) {
			t.Errorf("warning missing %q: %s", want, msg)
		}
	}
}
