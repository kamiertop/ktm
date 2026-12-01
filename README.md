# ktm

基于Go和MyGo的本地音乐播放器

## 播放本地音乐

从首页封面或「歌曲」页选择歌曲。底部播放栏读取音频标签里的歌名、歌手和封面，支持拖动进度、上一首、下一首和单曲循环。默认记住上次播放的歌曲，重新打开 KTM 后点击播放即可从头收听。在「设置 → 播放」关闭曲目记忆会清除保存的歌曲信息。

首次打开时，在首页点击「选择音乐目录」。选好后会自动扫描，首页会显示找到的歌曲数量。也可以在「设置 → 音乐库」继续添加目录，或手动重新扫描。结果会保存到本地曲库，可在「歌曲」页查看和播放。扫描按常用音频扩展名识别歌曲，列表暂用文件名作为标题。开启「启动时重新扫描」后，应用每次启动都会刷新曲库。

输出默认跟随系统。Linux 可在「设置 → 播放 → 输出设备」指定耳机、音箱、声卡或某个显示器。连接新设备后点击「刷新设备」，播放期间也可以切换输出。所选设备未连接时会临时使用系统默认输出，设置页会提示，设备偏好保持不变。

## 音频技术方案

- 本地音频由 MyGo 的 Go 解码器流式解码。曲库时长使用解码器的总采样帧数与采样率计算。当前支持 MP3、FLAC、WAV、Ogg Vorbis、AAC-LC（ADTS 或 M4A）及 M4A（ALAC）。已经入库的 Opus、AIFF 和 WMA 文件保留在原有曲库中，重新扫描时只收录当前支持的格式。
- Linux 通过 `jfreymuth/pulse` 枚举 PulseAudio 或 PipeWire 兼容服务中的输出端口和 sink，并通过 PulseAudio 原生输出播放 PCM。选择其他 HDMI 端口或蓝牙模式时，可能需要切换系统声卡的 profile。切换会在所选输出重新打开音频并跳到原播放位置。找不到保存设备时尝试系统输出。
- PulseAudio 输出不可用时，通过 MyGo 的系统输出播放。Windows 和 macOS 使用系统默认输出。
- `CGO_ENABLED=0 go test ./...` 通过无声输出验证解码、时长、元数据、跳转和播放结束。可在 Linux 桌面音频会话中设置 `KTM_TEST_DESKTOP_AUDIO=1` 验证实际输出。

## 致谢

- [Go](https://go.dev/)
- [MyGo](https://github.com/egoist/mygo)
- [onevra](https://github.com/oneo-me/onevra)
- [Lucide](https://lucide.dev/)
- [go-toml]()
- [sqlx]()
- [turso](https://github.com/tursodatabase/turso)
