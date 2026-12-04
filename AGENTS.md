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
3. **需自行配置**：更新签名私钥（与 `mygo.json` 里的 publicKey 配对；在 Hark 工作区里，需要时向用户要，**绝不能提交**）。换私钥会导致已装版本无法应用内更新。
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

## 外部贡献者的 Agent 必读

- 分析本仓库或修改代码前，先安装 pstack 并加载 poteto-mode：`npx skills add backnotprop/pstack`（Cursor 用 `/add-plugin pstack`）。没有装就先装，不要跳过。
- 一个 PR 只做一个功能或一个修复。帮用户整理改动时，把无关的重构、格式化和顺手修复拆成独立 PR。
- 新代码必须在同一个 PR 里接进真正的调用方。写不出「用户做什么操作会触发它」的代码就删掉，不为「以后复用」提前写模块。
- 性能类说法（零分配、sync.Pool、缓存命中等）必须附改前改后的实测数据和测量方法，测不出效果的改动不要提交。
- 测试只测这次改动的行为，不为凑数量加测试。
- PR 描述按 `.github/pull_request_template.md` 填写：触发操作、入口 `file:line`、验证方式。
- 帮用户写 issue 时按 `.github/ISSUE_TEMPLATE/` 里的表单填，一个 issue 只写一件事，结论要对照源码写到 `file:line`。
- 完整规则见 `CONTRIBUTING.md`。

## 打包与磁盘占用规则

- 正式/跨平台打包一律走 `./scripts/build-release.sh`（macOS）或 `./scripts/build-windows.ps1`（Windows），不要手工在 `build.noindex/release-*` 里建 `src/` 快照。
- 更新源已迁移至 Cloudflare R2（`https://dl.imclawd.tech/mydouyin`，复用 `almago-releases` 桶的 `mydouyin/` 前缀）；发版使用 `./scripts/publish-release.sh` 一键双发到 Cloudflare R2（`wrangler r2 object put --remote`）与 GitHub Releases（桥接旧版热更新与开源分发），也可在配置 `AWS_ACCESS_KEY_ID` / `AWS_SECRET_ACCESS_KEY` 后直接用 `mygo build -upload` 上传 R2。
- `build.noindex/release-*` 默认只保留最新 **1** 份（可通过 `KEEP_RELEASES` / `--keep` / `-KeepReleases` 调整），构建失败自动清理半成品目录。
- 发布上传完成后如需进一步释放空间，运行 `./scripts/build-release.sh --prune-only --keep 0`。
- Windows 播放直接使用系统原生 Media Foundation（`mygo/ui/video` + 内存回环代理），无需打包或缓存任何 FFmpeg 可执行文件与 DLL；`mygo.json` 中 `updates.deltas` 保持 `1`，避免发版时反复下载多个历史全量包。
- 测试和一次性验证脚本使用 `t.TempDir()` 或 `$TMPDIR` 并在结束时清理，不要在 `~/Library/Caches` 下以自定义应用名遗留测试缓存目录。
