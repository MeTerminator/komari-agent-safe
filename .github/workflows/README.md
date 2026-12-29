# Release Binaries

本仓库只保留 `release.yml`，通过 `workflow_dispatch` 手动发布稳定版。

## 使用方法

1. 在 GitHub 的 **Actions → Release Binaries → Run workflow** 中选择分支。
2. 填写尚未使用的稳定版本号，例如 `1.7-safe.1`。
3. 点击 **Run workflow**，等待完成。

无需预先创建标签或 Release。工作流从本次运行选定的精确提交构建，
将填写的版本号嵌入 `update.CurrentVersion`，运行竞态测试、静态检查并交叉编译全部平台。
全部构建成功后，自动生成发行说明，创建标签和 Release 草稿，上传全部文件，
最后发布为正式 Release 并设为 Latest。普通 push 不会触发发布。

## 发布产物

- Windows：amd64、arm64、386（`.exe`）。
- Linux：amd64、arm64、386、arm、loong64。
- macOS：amd64、arm64。
- FreeBSD：amd64、arm64、386、arm。
- `SHA256SUMS`：所有 14 个二进制文件的 SHA-256 校验和。

二进制名称保持为 `komari-agent-${GOOS}-${GOARCH}`，Windows 添加 `.exe`，
兼容现有安装脚本和自动更新。构建使用 `go.mod` 指定的 Go 版本、`CGO_ENABLED=0`、
`-trimpath` 和 `-s -w`。

## 失败和重复发布

版本号采用 `X.Y-safe.N`，N 从 1 开始。首次发布 `1.7-safe.1` 时还会创建 `1.5.13`，让旧版更新器发现相同的二进制。两个标签指向同一提交，只有安全版标签设为 Latest。后续发布无需兼容标签。

构建前检查所有目标标签和 Release（含草稿），遇到重复就停止。上传失败时先检查草稿，确认均未公开后再清理本次未发布的草稿与标签并重试。如果正式版已经公开，只补齐兼容草稿并核对 SHA256SUMS，保持正式版为 Latest，切勿删除或覆盖已发布的文件。

工作流使用仓库自带的 `GITHUB_TOKEN`，仅需 `contents: write` 权限，
无需额外配置 Secret。不再单独运行发行说明、Docker 或快照工作流。
