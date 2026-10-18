# Release Binaries

本仓库只保留 `release.yml`，通过 `workflow_dispatch` 手动发布稳定版。

## 使用方法

1. 在 GitHub 的 **Actions → Release Binaries → Run workflow** 中选择分支。
2. 填写尚未使用的稳定版本号，例如 `1.5.11` 或 `v1.5.11`。
3. 点击 **Run workflow**，等待完成。

无需预先创建标签或 Release。工作流从本次运行选定的精确提交构建，
将填写的版本号嵌入 `update.CurrentVersion`，运行测试并交叉编译全部平台。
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

版本号必须是三段数字，可带 `v` 前缀；不接受快照或预发布后缀。
安全版仓库的正式发布继续使用 `1.5.11` 这样的版本号，以兼容稳定版自动更新。
构建时嵌入的版本号覆盖源码中的 `-safe.1` 默认版本号。

已有标签或 Release（包括草稿）会在构建前报错，避免覆盖已发布版本。
所有发布运行串行执行。测试或编译失败不会创建 Release；上传失败则保留草稿，
不会向自动更新客户端公开不完整版本。若上传或发布失败，先删除本次残留草稿及其标签，
然后重新运行。

工作流使用仓库自带的 `GITHUB_TOKEN`，仅需 `contents: write` 权限，
无需额外配置 Secret。不再单独运行发行说明、Docker 或快照工作流。
