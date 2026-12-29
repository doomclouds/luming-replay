# Luming Replay

A local-first screen recorder and editor built with Go and MyGo. Record a window, trim a clip, add focus points and send selected frames to Codex. English and Simplified Chinese are available in the title bar.

Luming Replay 在本机录屏、剪辑和标注。打开应用后选择录制范围，或拖入本地视频。录制前默认关闭音频输入。停止后直接进入编辑器，原片与剪辑信息分别保存。

## 从录制到导出

1. 选择「整个屏幕」「应用窗口」或「自选区域」。确认录制对象后选择完整录制或仅保留最近 30 秒。回溯从主动开始录制时算起。
2. 选好音频输入和帧率。录制中使用控制条或已注册的快捷键。Ctrl + Shift + F9 暂停或继续，Ctrl + Shift + F10 停止。录制完整显示器时按提示使用快捷键，注意排除私人窗口。
3. 在时间轴拖动播放头或两侧的裁剪手柄。空格控制播放，左右键逐帧移动，I、O 设置入点、出点，M 打开标注。在「画面」中点击预览增加聚焦点。在「标注」中点选具体位置，保存后用标注右侧的箭头把相对坐标、时间和问题带入 Codex。关联后可独立浏览其他帧。标注保存在资料库，导出应用选区、背景和运镜。
4. 「保存」保留可编辑版本。「导出」写入新的 MP4 或 GIF。输出目录需要支持硬链接以避免覆盖已有文件。移除资料库条目会保留原文件。

资料库存于系统用户配置目录中的 `org.luming.replay`。录制默认存放在其 `Recordings` 子目录。导入只引用本地文件，移动原文件会影响回看。

## Codex

在「Codex」中填写问题并生成本地交接包。检查 `question.txt`、`evidence.json` 与最多五张原始 JPEG。截图可能包含敏感信息。交接包从剪辑范围取原始画面，未叠加背景和缩放。仅在确认内容后将「复制给 Codex」得到的说明粘贴到有权读取该目录的会话。

也可用 Model Context Protocol（MCP）标准输入输出模式，将只读工具限制在一个交接包。将两个变量设为本机程序和交接包的绝对路径，再运行以下命令。添加配置后需在 Codex 中确认连接。发送给模型的数据受所用客户端的设置约束。

```sh
codex mcp add luming-replay -- "$REPLAY_EXE" --mcp "$BUNDLE_DIR"
```

工具 `replay_summary` 提供问题和取帧时间，`replay_frame` 读取指定序号的图片。应用不会自行连接 Codex、修改其配置或发起模型调用。

## 环境

需要在 PATH 中提供 [FFmpeg 和 FFprobe](https://ffmpeg.org/download.html)，包含 libx264、AAC、图像处理和各平台的采集模块。Windows 原生端到端测试还使用 FFplay 展示隔离的动态图案。本仓库不分发 FFmpeg。

| 平台 | 录制方式 | 限制 |
|---|---|---|
| Windows x64 | gfxcapture 屏幕、窗口、区域，DirectShow 输入 | 点击聚焦可关闭。Intel Quick Sync 需要支持的显卡、驱动和编码器。 |
| macOS arm64 / amd64 | AVFoundation 屏幕或区域 | 需要系统屏幕录制权限，使用音频时需相应权限。 |
| Linux amd64 | 本地 X11 屏幕或区域，PulseAudio 输入 | 需要 libX11。未接入 Wayland 屏幕共享门户。 |

录制时选择系统提供的输入源。没有回环输入时不采集系统声音。导入支持本地 MP4、MOV、MKV、WebM。预览以最多 30 fps 解码，导出使用独立处理流程。

## 翻译与语言

程序默认跟随系统语言。主窗口标题栏的地球图标可切换简体中文和英语。译文位于 [简体中文](internal/locales/zh-Hans.json) 和 [English](internal/locales/en.json)。文件名使用 BCP 47 语言标签，文件内的 `@@locale` 与文件名一致。

只改译文时，保留消息键与 `{name}` 之类的参数名，参数在句中的顺序可以调整。构建会直接嵌入词典。增删消息键、更改参数时，先从根目录执行 `go run ./tools/localize`。用 `go run ./tools/localize -check` 与 `go test ./tools/localize` 检查词典和 Go 绑定。运行时读取嵌入资源，发布程序不需要额外的翻译文件。

[MyGo 国际化](https://github.com/egoist/mygo/blob/v0.7.4/docs/i18n.md) 负责语言匹配、ICU 消息和区域日期格式。项目的强类型绑定覆盖当前所需的字符串与选择参数。新增语言时也要接入 MyGo 控件自身的翻译包，实测系统对话框、长文本和快捷键。

## 性能对照

在下方的开发环境中加载 `. ./scripts/environment.sh` 后执行。把 CPU_MODEL 设为本机处理器型号。在空闲机器上固定电源状态、录制尺寸和采样条件。为每个基线使用单独目录。第一份报告作为对比基准。

```sh
go test ./tests/benchmarks -run '^$' -bench . -benchmem -benchtime=1x
go run ./tests/benchmarks -label baseline -cpu "$CPU_MODEL" -samples 5 -out artifacts/benchmarks/base
go run ./tests/benchmarks -label candidate -cpu "$CPU_MODEL" -samples 5 -out artifacts/benchmarks/next
go run ./tests/benchmarks -out artifacts/benchmarks/diff -compare artifacts/benchmarks/base/report.json artifacts/benchmarks/next/report.json
```

## 代码导航

| 想改的行为 | 从这里开始 |
|---|---|
| 选择录制对象、控制条、暂停与停止 | [录制页](internal/desktop/recording) 和 [系统采集](internal/infrastructure/capture) |
| 导入、本地资料库、封面 | [资料库页面](internal/desktop/library)、[入库流程](internal/application/ingest.go) 和 [存储](internal/infrastructure/storage) |
| 裁剪、标记、撤销、前后对比 | [编辑会话](internal/desktop/editor)、[播放与缓冲](internal/desktop/editor/playback)、[画布与时间轴](internal/desktop/editor/timeline) |
| 真实帧时间、声音和导出 | [媒体适配器](internal/infrastructure/media) 和 [领域规则](internal/domain) |
| Codex 交接包、MCP 服务 | [交接界面](internal/desktop/editor/handoff.go) 和 [只读服务](internal/infrastructure/handoff) |
| 多语言、翻译检查 | [语言词典](internal/locales) 和 [绑定生成与核验](tools/localize) |

## 构建与验收

通过 Git Bash 或 POSIX sh 工作。安装 scripts/tools.json 中匹配平台的 Go SDK、golangci-lint、gitleaks、govulncheck 及编译器。使用 `MYGO_TOOLS` 指向工具根目录，可用环境变量或用户配置文件 `~/.config/go-mygo-development/tools.path` 保存一行绝对路径。默认使用用户数据目录下的 GoMyGoTools。Windows 使用清单中的 LLVM-MinGW，Linux 使用 /usr/bin/cc，macOS 使用 xcrun 选择的 clang。

首次登记前独立核对生成清单、引导脚本及其来源。未信任的工程不要直接执行仓库中的脚本。仅由有权维护基准的人执行以下操作。不得从当前工作树自动生成可信摘要。

```sh
sh scripts/setup.sh --trust "$APPROVED_MANIFEST_SHA256"
sh scripts/setup.sh
sh scripts/lint.sh
sh scripts/build.sh
sh scripts/verify.sh
```

macOS 需先核对本机编译器签名，再使用 `sh scripts/setup.sh --clang "$APPROVED_CLANG_SHA256"` 独立登记。首登记只把经清单核准的检查入口复制到 `~/.config/go-mygo-development/gates/`，运行时在执行项目内工具之前先由独立副本检查审批和受保护路径。摘要记录保存在用户配置 `~/.config/go-mygo-development/trust/`，项目键为 `046cafa5fa272461373a0ea8`。工具或策略发生变化时，先审核差异再单独批准新基准。setup 拒绝覆盖旧信任。

## 运行和检查

程序输出到 `artifacts/bin/<系统>-<架构>/`，桌面程序名为 `luming-replay`，Windows 追加 .exe。项目使用 JSON 保存本地资料库。


项目设置见 `tools/internal/project/profile.go`，分层策略见 `tools/internal/project/layers.go`。四平台静态检查同时核对导入、源码覆盖、golangci-lint 和 vet。普通用例、原生 E2E 与交付在当前主机执行。完整验证需要官方 Go 漏洞库、C 编译器和可用的图形会话。查看 `artifacts/coverage/` 与 `artifacts/reports/`。窗口测试覆盖自动化事件和重启，系统输入法及实际显示缩放仍需平台抽验。
