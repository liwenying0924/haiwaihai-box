# Haiwaihai.box

Haiwaihai.box 是一个 HarmonyOS 原生网络代理图形客户端：ArkTS / ArkUI 界面、系统 `VpnExtensionAbility` 管理本地 TUN，使用 Go/cgo 原生内核。本项目不提供节点、订阅或代理服务器，用户需自行准备合法、已获授权的配置。

> 当前是 **1.0.0（versionCode 1010000）公开发布候选的对应源码**。公开包尚未签名、尚未上传 HAP Store，也未在新候选上完成最终真机回归。请以仓库中的 `LICENSE`、`THIRD_PARTY_NOTICES.md` 和第三方声明为准。

## 主要功能

- **双内核**：主内核为 HarmonyOS arm64 构建的 sing-box 1.14.3；可选 Mihomo 兼容内核，原生库为 `libhaiwaihai.so`。
- **订阅导入与自动识别**：支持 URL、剪贴板、文件、二维码导入。新建远程订阅时，Clash YAML/JSON 自动选择 Mihomo；sing-box JSON、节点 URI、Base64 自动选择 sing-box；未知格式保留原选择，已有手动选择不被覆盖。
- **分应用范围**：全部应用、仅指定应用或排除指定应用。
- **国内软件直连**：内置 100 款应用的静态目录与 57 个 URL Scheme，使用系统 `canOpenLink` 只读查询识别部分已安装的国内软件，供系统按应用排除代理；其他条目可由用户手动选择。它不是全量读取安装列表，也不检查应用流量内容。
- **本地配置管理**：远程订阅更新、本地覆写、Wi-Fi/SSID 条件、流量统计、延迟/连通性体检、Always-On 重连等辅助功能。具体能力以设备、系统权限和所选内核为准。
- **本地优先**：没有开发者账号系统、内置广告、统计或分析 SDK；配置、凭据、日志和运行状态保存在应用私有目录。

## 当前版本已知限制

- Mihomo 模式下策略页手动选节点、活动页的某些映射尚未接通；IPv6 体检尚未完整通过。
- 国内软件自动识别只覆盖提供唯一 URL Scheme 且内置目录收录的应用；其余应用需手动选择。
- 需要系统 VPN 授权。应用不提供节点、测试账号或内置订阅。
- 清理后的 release 候选已通过仓库的 HAP ABI/TLS 静态校验，但**没有**在最终构建上完成真机连接回归；仓库原有的 Node 测试也仍有失败项待处理。因此不能把本次源码公开视为已经通过 HAP Store 审核或可作为稳定签名包下载。

## 源码布局

| 路径 | 内容 |
| --- | --- |
| `entry/src/main/ets/` | ArkTS / ArkUI 页面、状态管理、VPN 扩展与 IPC |
| `entry/src/main/cpp/` | N-API 桥接与类型声明 |
| `core/` | sing-box Go 桥接、配置转换、路由/控制/订阅处理及补丁 |
| `mihomo_core/` | Mihomo 可选内核的原创适配层及 vendored OpenHarmony 引擎源码；详见 [mihomo_core/README.md](mihomo_core/README.md) |
| `entry/src/main/resources/rawfile/mihomo-geo/` | 官方 GeoIP.dat、GeoSite.dat |
| `licenses/`、`THIRD_PARTY_NOTICES.md` | 第三方许可文本与来源说明 |
| `tests/`、`scripts/`、`docs/` | 离线校验、构建辅助脚本与开发记录 |

## 构建说明

需要 HarmonyOS 7 / API 26 的 DevEco Studio / SDK，以及项目使用的 arm64 OpenHarmony Go 工具链。为保持源码仓库精简，`.deps/`、`entry/build/`、`.hvigor/`、`.sign/`、`oh_modules/`、编译产物和签名私钥均不入库。

1. 安装 OHPM 依赖。
2. 从 `core/` 与 `mihomo_core/` 构建对应原生库，放到 `entry/libs/arm64-v8a/`。`mihomo_core/README.md` 记录了 Mihomo 适配层的构建方法；sing-box 主内核对应源码在 `core/` 与 `core/generated/` 的生成流程中，需由脚本准备 OHOS Go 工具链及上游代码。
3. 在 DevEco Studio 中打开 `singbox_harmony`，使用**你自己的**调试或发布证书配置签名。公开仓库不包含任何签名证书或密码。
4. 生成 unsigned release HAP 后，用你自己的华为发布证书/Profile 签名并完成真机验证。

## 来源与许可

- 本项目包装层、适配层、界面与原创修改采用 **GPL-3.0-or-later**；根目录 [LICENSE](LICENSE) 是 GNU GPL v3 全文，完整第三方条款见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
- Mihomo 上游为 GPL-3.0。`mihomo_core/third_party/mihomo` 的 OpenHarmony 引擎 fork 保留上游 `LICENSE`；适配层已改为本项目原创实现。`mihomo_core/third_party/ohos-napi` 为 MIT；gVisor 及其他依赖保留各自上游许可证。
- `GeoIP.dat`、`GeoSite.dat` 来自 MetaCubeX/meta-rules-dat 官方 release（GPL-3.0），未经其它 App 打包文件提取。原始下载日期、字节数与 SHA-256 记录在 `THIRD_PARTY_NOTICES.md`。
- 本仓库不包含任何私有订阅 URL、token、节点凭据或签名密钥。

欢迎通过 Issues 提交缺陷或讨论。仅请用于合法、已获授权的网络访问。
