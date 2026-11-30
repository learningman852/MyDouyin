#!/usr/bin/env python3
"""Patches a copy of MyGo's CLI for the phone builds of CI (.github/workflows/mobile.yml).

- iOS: with MYGO_IOS_UNSIGNED set, `mygo build -platform ios` signs ad hoc
  instead of asking for a provisioning profile, for an .ipa that a
  sideloading tool signs with the user's own Apple ID.
- iOS simulator: with MYGO_IOS_SIM_ARCH=amd64, `mygo build -platform
  ios/simulator` builds for x86_64, the simulator of Intel Macs (CI's
  macos-*-intel runners), instead of arm64.
- Android: the app's manifest allows cleartext HTTP, which MediaPlayer needs
  to read the loopback proxy at http://127.0.0.1 (internal/media/proxy.go).

Usage: patch-mygo.py <dir of a writable copy of github.com/egoist/mygo>
"""
import pathlib
import sys

root = pathlib.Path(sys.argv[1])


def patch(rel, old, new):
    p = root / rel
    s = p.read_text()
    if s.count(old) != 1:
        sys.exit(f"patch-mygo: {rel}: expected one match of {old!r}, found {s.count(old)}")
    p.write_text(s.replace(old, new))
    print(f"patched {rel}")


patch("cmd/mygo/ios.go",
      "\tvar prof *profile\n\tif !simulator {",
      "\tvar prof *profile\n\tunsigned := os.Getenv(\"MYGO_IOS_UNSIGNED\") != \"\"\n\tif !simulator && !unsigned {")
patch("cmd/mygo/ios.go",
      "\t\tif simulator {\n\t\t\terr = signForSimulator(bundle)\n\t\t} else {",
      "\t\tif simulator || unsigned {\n\t\t\terr = signForSimulator(bundle)\n\t\t} else {")
patch("cmd/mygo/ios.go",
      "\tif simulator {\n\t\tt.target += \"-simulator\"\n\t}\n",
      "\tif simulator {\n\t\tt.target += \"-simulator\"\n\t\tif os.Getenv(\"MYGO_IOS_SIM_ARCH\") == \"amd64\" {\n\t\t\tt.target = \"x86_64-apple-ios\" + t.minimumVersion + \"-simulator\"\n\t\t}\n\t}\n")
patch("cmd/mygo/ios.go",
      '"GOOS=ios", "GOARCH=arm64",',
      '"GOOS=ios", "GOARCH=" + map[bool]string{true: "amd64", false: "arm64"}[strings.HasPrefix(t.target, "x86_64")],')
patch("cmd/mygo/android.go",
      '        android:supportsRtl="true"\n',
      '        android:supportsRtl="true"\n        android:usesCleartextTraffic="true"\n')
