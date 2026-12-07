# MyDouyin — learningman852 自用 fork

> **Codex / 编码代理先读这一节。** 本仓库是 [margbug01/MyDouyin](https://github.com/margbug01/MyDouyin) 的 fork（公开仓库），2026-11-28 起在 Hark 里开发，2026-12-04 起改在 Codex 里继续。下面「上游原文」部分是上游写给外部贡献者的规则，**给上游提 PR 时**照做；fork 自用开发以本节为准。⚠️ 公开仓库：不要提交更新签名私钥、Cookie、账号信息。

## fork 目标与现状（v0.2.81，2026-12-04）
- 给 fork 主人自用的 抖音 / TikTok / 红果短剧 桌面客户端（主要用 **Windows**），并跟进上游。
- 2026-12-04 已合并上游 v0.2.80（375 个提交，提交 0c61997），版本 0.2.81；随后 ba14397 给电视版内核加 tvcore 标签。
- fork 自有功能（合并上游时都要保留）：
  - 推荐不看直播（设置→播放「推荐不看直播」）。
  - 「设置→过滤」：点赞少于 N（支持 5000/1万/2w）、时长上下限、屏蔽关键词、屏蔽作者、不看广告/合集短剧/直播；作用于推荐、精选、引力场（关注、搜索不过滤）；视频「更多」→不看这个作者。**抖音和 TikTok 各一套过滤设置**；TikTok 预置一组中国政治/历史类屏蔽关键词（`internal/app/filter.go`）。
  - 看过的视频去重：播过 1 秒记住（最近 5000 条，持久化），抖音推荐/精选/引力场和 TikTok For You 再出现就跳过，整页都看过自动拉下一页（`tt_seen.go` 等）。
  - TikTok 外语文案自动翻成中文、打开评论区自动翻译前 10 条（设置→播放→翻译 开关，可「查看原文」）。
  - 清晰度默认最高（4K 档）；预加载下一个视频 6 MB。
  - 窗口固定（右上角图钉，置顶并记住）。
  - 修复：TikTok 点赞/收藏/关注 403（补 CSRF 头）、Windows 深色主题下窗口按钮看不见、顶栏搜索框压住账号。
  - **应用内更新源改为本仓库 `updates` 分支**（`mygo.json` → `updates.url` = raw.githubusercontent.com/learningman852/MyDouyin/updates，`updates.publicKey` 为 fork 自己的公钥），上游版本不会覆盖。
  - 手机版（MyGo 移动端）：iOS 未签名 IPA + 安卓 APK，`internal/app/mobile.go`（顶栏页签、上下滑、点按暂停、评论底部弹层、红果手机播放页）、`internal/media/mobile*.go`（AVPlayer / MediaPlayer + 本地代理），工作流 `.github/workflows/mobile.yml`（workflow_dispatch 或 `mobile-v*` tag），发到 prerelease `mobile-latest`（MyDouyin-ios.ipa、MyDouyin-android.apk、MyDouyin-android-tv.apk）。

## 发版（Windows 应用内更新）
1. 改 `mygo.json` 的 version，在 `CHANGELOG.md` 顶部加「## x.y.z（自用版）」小节，提交推 main。
2. 用 mygo 打 windows-amd64 包并用**更新签名私钥**签名（环境变量 `MYGO_UPDATER_PRIVATE_KEY`），把 `*.tar.gz`、`*.delta`、`SHA256SUMS`、`update-windows-amd64.json` 和 `MyDouyin-win.zip` 提交到 `updates` 分支（只留最近 4 个全量包）。先推包文件、最后推 manifest。
3. Windows 更新签名私钥保存在本机 `%LOCALAPPDATA%\MyDouyinRelease\windows-updater-v2\mygo-update.dpapi`，仅发版账号可用 Windows DPAPI 解密。打包时只向构建进程设置 `MYGO_UPDATER_PRIVATE_KEY`，严禁提交私钥。旧公钥版本需手动覆盖安装 v0.2.95 或更新版本一次。
- 不要用上游的 `publish-release.sh`（它发到上游自己的 R2 和 Release）。
- 手动下载地址：https://github.com/learningman852/MyDouyin/raw/updates/MyDouyin-win.zip

## 已知问题 / 待办
- 手机版只在云端模拟器验证过：iOS 模拟器播放正常；安卓模拟器软件渲染下卡顿、上滑/设置无响应，需真机确认。上游新模式（B 站、YouTube、人人、MyTV）在手机界面没适配。
- **安卓签名 keystore `mobile/android-release.p12`（原密钥已公开）**：手机版和电视版沿用同一签名证书。`mobile.yml` 的两个安卓任务以及 `mobile-test.yml` 的安卓任务从仓库 Actions Secrets `ANDROID_KEYSTORE_BASE64`、`ANDROID_KEYSTORE_PASSWORD` 恢复签名配置。本地构建仍可使用同一路径，Git 已忽略 p12、jks 和电视版签名配置。
  - 2026-12-04 手动运行 Mobile（`publish=false`），用 `apksigner verify --print-certs` 确认两个新 APK 的签名证书 SHA-256 分别与旧 `mobile-latest` 的 APK 一致。手动运行可取消勾选 `publish` 来只构建并上传 Actions 产物。
  - 历史中公开的 p12 和密码仍然有效，任何持有副本的人仍可用同一证书签名 APK。是否更换密钥由用户决定。Windows 应用内更新使用独立的签名密钥。
- 同步上游：`git remote add upstream https://github.com/margbug01/MyDouyin.git && git fetch upstream && git merge upstream/main`，保留上面的 fork 功能和 updates 更新源。

## 用户偏好
- 改完直接发版，让用户在软件里点更新；说明简短（版本 + 改了什么 + 在哪设置）。
- 用户说「不用管」「发错了」就停手。回复用简体中文。

---

# 上游原文

# MyDouyin

Go desktop + Android TV client (`internal/core`, `tv/android`). Verify with `go test -short . ./internal/...`.
