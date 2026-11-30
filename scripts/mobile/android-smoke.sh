#!/usr/bin/env bash
# Runs the phone build on the emulator of .github/workflows/mobile-test.yml:
# installs it, opens it, then takes the screen and the log as it plays,
# swipes to the next video and taps to pause. Writes into out/.
set -x
out="${1:-out}"
pkg=dev.margbug.mydouyin
mkdir -p "$out"
# A booted emulator is busy for a while (its system apps' first start): the
# app's first minute then measures that rather than the app.
sleep 60
adb shell am broadcast -a android.intent.action.CLOSE_SYSTEM_DIALOGS >/dev/null 2>&1 || true
# The emulator draws in software: a smaller screen draws in a quarter of
# the time, and its ANR dialogs (slow frames, not a hung app) stay away.
adb shell wm size 720x1600
adb shell wm density 320
adb shell settings put global hide_error_dialogs 1
adb install -r -g build.noindex/android/*.apk || adb install -r build.noindex/android/*.apk
adb shell wm size
adb logcat -c
adb logcat -v time > "$out/android-logcat.txt" 2>&1 &
logpid=$!
adb shell monkey -p "$pkg" -c android.intent.category.LAUNCHER 1
shot() { sleep "$1"; adb exec-out screencap -p > "$out/android-$2.png"; adb shell dumpsys activity activities | grep -m2 -E "mResumedActivity|topResumedActivity" || true; }
size="$(adb shell wm size | grep -oE '[0-9]+x[0-9]+' | tail -1)"
w="${size%x*}"; h="${size#*x}"
shot 12 01-start
shot 15 02-feed
shot 15 03-playing
shot 10 04-playing-later
adb shell input swipe $((w/2)) $((h*3/4)) $((w/2)) $((h/4)) 250
shot 4 05-after-swipe
shot 12 06-next-playing
adb shell input tap $((w/2)) $((h*2/5))
shot 3 07-after-tap-pause
adb shell input tap $((w/2)) $((h*2/5))
shot 8 08-resumed
adb shell input swipe $((w/2)) $((h*3/4)) $((w/2)) $((h/4)) 250
shot 15 09-third
# The settings and the comments, as a finger opens them.
adb shell uiautomator dump /sdcard/ui.xml >/dev/null 2>&1 && adb pull /sdcard/ui.xml "$out/android-ui.xml" || true
shot 20 10-later
# 设置, the gear at the top bar's right end.
adb shell input tap $((w*95/100)) $((h*78/1000))
shot 4 11-settings
adb shell input keyevent KEYCODE_BACK
# 评论, the bubble on the right of the video.
adb shell input tap $((w*905/1000)) $((h*515/1000))
shot 5 12-comments
adb shell input keyevent KEYCODE_BACK
shot 3 13-back
adb shell pidof "$pkg" && echo "app alive" || echo "app NOT running"
adb shell dumpsys meminfo "$pkg" | head -30 || true
kill $logpid || true
grep -E "mygo|AndroidRuntime|FATAL|MediaPlayer|chromium" "$out/android-logcat.txt" | grep -vE "^\s*$" > "$out/android-app-log.txt" || true
exit 0
