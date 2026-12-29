# komari-agent

## 安全版差异

当前安全版为 `1.7-safe.1`。在上次同步至 `0be05ea` 的基础上，选择性移植了 7 项上游修复。保留监控上报、基础信息更新、自动发现、流量统计、GPU 监控、自动更新和安装脚本；删除远程 Shell、远程命令执行、ICMP/TCP/HTTP 主动探测，以及文件浏览、上传、下载、修改和删除。Agent 的 v2 能力声明仅包含 `message` 和 `event`，不会读取或执行远控事件携带的参数；同时禁用上游新增的启动配置回传和远程版本切换。

安全版不注入 MOTD 或登录安全提示，不修改系统登录公告。

自动更新和安装脚本均只从 `MeTerminator/komari-agent-safe` 获取稳定版或快照，避免升级回带有远程操作功能的上游版本。

`--disable-web-ssh`、`AGENT_DISABLE_WEB_SSH` 和 `disable_web_ssh` 仅为兼容原有部署配置而保留；无论它们取何值，本构建都始终禁用上述远程操作。

安全版包含自动更新下载大小和 SHA-256 摘要校验、后台更新检查、更新前保存流量统计、容器内禁用二进制自更新，以及 Windows 安装路径含空格时的修复。稳定版自动更新只选择本仓库正式发布的 `X.Y-safe.N`，按数字比较系列和修订号，可跨系列升级。快照继续跟随安全版仓库的最新快照。

旧版开启自动更新后可通过兼容标签 `1.5.13` 升级，其二进制与 `1.7-safe.1` 相同。容器部署请更新镜像。

本次修复流量统计竞态和异常峰值、无效定时器间隔、双栈连接回退、macOS APFS 重复计数、Windows 虚拟显示器识别和安装架构检测。使用详细 GPU 监控时，请使用支持小数温度的 Komari 面板（上游 `1.6.2` 或更新版本），以免旧面板拒绝含小数温度的监控上报。

## 配置方式

agent 参数可以通过命令行参数、环境变量或 JSON 配置文件传入。

最小启动示例：

```bash
./komari-agent --endpoint "https://example.com" --token "your-token"
```

使用环境变量：

```bash
export AGENT_ENDPOINT="https://example.com"
export AGENT_TOKEN="your-token"
./komari-agent
```

使用 JSON 配置文件：

```bash
./komari-agent --config ./config.json
```

`config.json` 示例：

```json
{
  "endpoint": "https://example.com",
  "token": "your-token",
  "interval": 3,
  "disable_auto_update": false,
  "disable_web_ssh": false,
  "ignore_unsafe_cert": false
}
```

配置优先级从低到高为：默认值、命令行参数、环境变量、JSON 配置文件。

常用配置项：

表中支持版本表示该参数本身首次在发布 tag 中出现；环境变量和 JSON 配置文件方式从 `1.1.33` 起支持，早于最早 tag 的参数记为 `0.0.9`。

| JSON 字段 | 环境变量 | 命令行参数 | 说明 | 支持版本 |
| --- | --- | --- | --- | --- |
| `endpoint` | `AGENT_ENDPOINT` | `--endpoint`, `-e` | 面板地址 | `0.0.9` |
| `token` | `AGENT_TOKEN` | `--token`, `-t` | agent token | `0.0.9` |
| `interval` | `AGENT_INTERVAL` | `--interval`, `-i` | 数据采集间隔，单位秒 | `0.0.9` |
| `disable_auto_update` | `AGENT_DISABLE_AUTO_UPDATE` | `--disable-auto-update` | 禁用自动更新 | `0.0.9` |
| `disable_web_ssh` | `AGENT_DISABLE_WEB_SSH` | `--disable-web-ssh` | 兼容字段；本构建始终禁用远程 Shell、命令执行和探测 | `0.0.9` |
| `ignore_unsafe_cert` | `AGENT_IGNORE_UNSAFE_CERT` | `--ignore-unsafe-cert`, `-u` | 忽略不安全证书 | `0.0.9` |
| `include_nics` | `AGENT_INCLUDE_NICS` | `--include-nics` | 仅统计指定网卡，逗号分隔 | `0.0.22` |
| `exclude_nics` | `AGENT_EXCLUDE_NICS` | `--exclude-nics` | 排除指定网卡，逗号分隔 | `0.0.22` |
| `include_mountpoints` | `AGENT_INCLUDE_MOUNTPOINTS` | `--include-mountpoint` | 仅统计指定挂载点，分号分隔 | `0.1.0` |
| `month_rotate` | `AGENT_MONTH_ROTATE` | `--month-rotate` | 流量统计每月重置日期，`0` 为禁用 | `0.1.0` |
| `auto_discovery_key` | `AGENT_AUTO_DISCOVERY_KEY` | `--auto-discovery` | 自动发现密钥 | `1.0.40` |
| `custom_dns` | `AGENT_CUSTOM_DNS` | `--custom-dns` | 自定义 DNS 服务器 | `1.0.80` |
| `enable_gpu` | `AGENT_ENABLE_GPU` | `--gpu` | 启用详细 GPU 监控 | `1.0.80` |
| `disable_compression` | `AGENT_DISABLE_COMPRESSION` | `--disable-compression` | 禁用 v2 传输压缩 | `1.2.10` |
| `prefer_ip_version` | `AGENT_PREFER_IP_VERSION` | `--prefer-ip-version` | 优先使用 IP 版本，可选 `4` 或 `6` | `1.5.10-safe.1` |

完整参数可运行：

```bash
./komari-agent --help
```

详见 `cmd/flags/flags.go` 及 `cmd/root.go`
