# ktm

基于Go和MyGo的本地音乐播放器

## 播放本地音乐

点击底部播放栏的文件夹选择歌曲。默认记住上次播放的文件，重新打开 KTM 后点击播放即可从头收听。在「设置 → 播放」关闭曲目记忆会清除保存的路径。

输出默认跟随系统。在「设置 → 播放 → 输出设备」可以指定耳机、音箱、声卡或某个显示器。连接新设备后点击「刷新设备」，播放期间也可以切换输出。所选设备未连接时会临时使用系统默认输出，设置页会提示，设备偏好保持不变。

## 音频技术方案

Linux 的设备列表和选路通过 `jfreymuth/pulse` 直接与 PulseAudio 或 PipeWire 的 PulseAudio 兼容服务交互，不经过 GStreamer。解码和播放仍通过 PureGo 加载 GStreamer 1.0，因此播放需要 GStreamer 运行库、解码插件和 `pulsesink`。后续迁移继续使用 `CGO_ENABLED=0`，目标是让本地播放无需安装 mpv 或 GStreamer。

默认的 `go test ./...` 无需安装 GStreamer。安装 GStreamer 和 WAV、MP3 解码插件后，可运行 `KTM_TEST_GSTREAMER=1 go test ./internal/sound`，用假输出验证两种格式的解码、跳转和播放结束事件。测试用的 MP3 是本地生成的短音调。

### 设备列表与选路

- Linux 使用 `GetSinkInfoList` 和 `GetCardInfoList` 列出**卡片的输出端口**，而不是当前存在的 sink，与桌面声音设置的做法一致。每块 HDMI 声卡同一时间只能激活一个 profile、只有一个 sink，但接在上面的每个显示器都是一个端口，因此三台显示器都会出现在下拉框里。端口 ID 记为 `port/<卡名>/<端口名>`，不随 profile 切换变化；没有端口信息的 sink（软件 sink 等）按 sink 名列出。
- 下拉框首项是「跟随系统」，其余项按名称排序。端口带 `device.product.name` 时显示为「声卡 [型号]」（如 `AD104 High Definition Audio Controller [H27T22]`）；端口独占一个 sink 且该 sink 的描述比声卡更具体时（UCM 声卡）沿用服务端给该 sink 的描述；否则显示为「声卡 端口」，蓝牙耳机即以此区分高保真与免提两种输出，且不随当前激活的模式变化。所有端口均明确不可用的端点会隐藏（如插着耳机时的扬声器口），端口状态未知或未提供端口信息的输出仍可选择（如没有插入检测的 S/PDIF）。
- 打开 `port/` 设备时分三步：端口已有 sink 落在上面则直接用（蓝牙耳机的 A2DP 口可由 AAC、SBC 等多种编码 profile 驱动，此时沿用当前编码，不重新协商）；profile 已激活但 sink 停在同一 profile 的另一个端口上（模拟声卡的 Line Out 与 Headphones 共用一个 sink），则通过 `SetSinkPort` 切换活跃端口，sink 名不变、流不断；profile 未激活（HDMI 的其他显示器、蓝牙的免提模式），先通过 `SetCardProfile` 切到该端口优先级最高的 profile（蓝牙选优先级最高的编码和宽带免提），再轮询等待其 sink 出现。最后以 `pulsesink` 的 `device` 属性指向该 sink。切换 profile 是系统级变更，其他应用在该卡上的流会被服务端移走，与 GNOME 切换 HDMI 输出或蓝牙模式时的行为相同。保存的裸 sink 名在打开前用 `LookupSink` 校验，因为 `pulsesink` 对任何名字都会成功创建并悄悄回退到默认 sink。
- 播放中切换时在新端点重新打开流并跳回原进度，保留播放／暂停状态；显式切换落不到所选端点时提示失败并保留当前流。已选设备离线时该流使用系统默认输出，设置页提示「未连接」，并保留原设备偏好。
- Windows 和 macOS 的应用内设备枚举及选路按平台单独接入和验证。

### 解码与播放

- 参考 mygo-cloudmusic 对 MyGo 音频包的复用，使用 `mygo/audio.NewDecoder` 将本地文件流式解码为 PCM。优先覆盖 MP3、FLAC、WAV、Ogg Vorbis 和 M4A，并核对 AAC、Opus、AIFF、WMA 的支持范围。文件选择器与实际可播放的格式保持一致。
- 参考 MiniMuse 将解码与输出分开的做法。Linux 有 PulseAudio 兼容服务时，由 `jfreymuth/pulse` 输出 PCM，用 `PlaybackSink` 指定端点，切换时通过 `MoveSinkInput` 移动 KTM 自己的流而不打断播放。Linux 连不上该服务时，由 [Oto](https://github.com/ebitengine/oto) 走 ALSA 默认输出。Windows 和 macOS 的默认输出也由 Oto 提供。
- 先在 Fedora 验证设备列表、播放中切换、设备断开后的默认输出回退，以及现有设备偏好的迁移，再按平台替换现有后端并核对格式兼容性。

## 致谢

- [Go](https://go.dev/)
- [MyGo](https://github.com/egoist/mygo)
- [onevra](https://github.com/oneo-me/onevra)
- [Lucide](https://lucide.dev/)
- [go-toml]()
- [sqlx]()
- [turso](https://github.com/tursodatabase/turso)
