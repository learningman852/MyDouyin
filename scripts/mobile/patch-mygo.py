#!/usr/bin/env python3
"""Patches a copy of MyGo's CLI for the phone builds of CI (.github/workflows/mobile.yml).

- iOS: with MYGO_IOS_UNSIGNED set, `mygo build -platform ios` signs ad hoc
  instead of asking for a provisioning profile, for an .ipa that a
  sideloading tool signs with the user's own Apple ID.
- iOS simulator: MyGo 0.11 picks x86_64 itself on an Intel Mac (CI's
  macos-*-intel runners), so that needs no patch any more.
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
patch("cmd/mygo/android.go",
      '        android:supportsRtl="true"\n',
      '        android:supportsRtl="true"\n        android:usesCleartextTraffic="true"\n')
