# 十分钟写出第一个故事

[English](../first-story.md) · **中文** · [Français](../fr/first-story.md) · [Deutsch](../de/first-story.md) · [Español](../es/first-story.md) · [日本語](../ja/first-story.md) · [한국어](../ko/first-story.md) · [Русский](../ru/first-story.md)

聊天故事就是一串消息，写起来像剧本：`Alice: 你在家吗？`。只需要一个浏览器，什么都不用安装。所有页面都在[目录](README.md)里。

最快的办法是用[编辑器](https://campfires.ink/zh/write/)，不用下载：有故事地图，旁边的手机边写边播放，每种写法都有按钮。打开时里面是入门故事，可以直接改。写好了就跳到[发布](publishing.md)，想多了解一些就继续往下读：在哪里写，写法都一样。编辑器的其他功能见[编辑器](editor.md)。

全部写法和设置见[聊天格式](chat-format.md)。代码仓库里有一个更长的完整例子：[Twee 版](../../../testdata/between-floors)带图片、声音、主题和德语翻译，另有 [ink 版](../../../testdata/between-floors-ink)。

## 1. 下载入门故事

下载[入门故事](https://campfires.ink/starter/story.zip)并解压。得到的文件夹叫 `starter`，里面是一个小故事：有图片、选项、一个条件、一次等待和三个结局。

打开[播放器](https://campfires.ink/play/)，把 `starter` 文件夹拖上去，故事就开始了。它只留在你的电脑上：播放器什么都不上传。（两者在这个仓库里也有：`starter` 和 `web/player.html`。）

## 2. 改一改

选一种方式：

- **Twine**，把故事显示成一张地图。打开 [twinery.org](https://twinery.org)，选 *Use in your browser*，再点*库 → 导入*，选 `base-camp_en.twee`。双击方框就能编辑。也请按下面的说明添加我们的故事格式。
- **文本编辑器**，比如记事本：打开 `base-camp_en.twee`。
- **[Inky](https://www.inklestudios.com/ink/)**，适合会 ink 的人：打开 `base-camp.ink`。见[用 ink 写](#in-ink)。

**我们的 Twine 格式**会给故事的各行上色，提供快速输入的按钮，还能让 Twine 自己的*运行*按钮播放故事。只需添加一次：在 *Twine → 故事格式 → 添加*里填入这个地址，然后选*设为默认故事格式*：

```
https://campfires.ink/campfire.js
```

导入的故事，或之前已经开始写的故事，还要在*故事 → 细节*里选这个格式。在那之前，片段上方的按钮属于别的格式。之后点*运行*，故事会在新标签页里打开。Twine 里没有故事的图片和声音：把故事的 `media` 文件夹拖到那个标签页上，一次就行。[详细说明](twine.md)。

地图上的每个方框叫一个片段，里面是这样的内容：

```
[chat Alice]
Alice: Hey, are you awake?
Alice: [picture base-camp.png: Uh... count the tents.]
[[There are four]]
[[I'll find my torch|Torch]]
```

- `Alice: …` 是 Alice 发来的消息。读者自己的消息，就是他们点的选项。
- **单**方括号的行用来做事：打开聊天、发图片、等待、结束故事。
- **双**方括号的行是选项。`[[There are four]]` 通向同名的片段；`[[I'll find my torch|Torch]]` 通向 `Torch`。在 Twine 里，写下新选项就会自动新建片段。选项有自己的文字时，哪怕只有它一个，也会显示成按钮；单独一个 `[[Torch]]` 则直接进入 `Torch`。

故事的第一行是 `[chat Alice]`；如果是群聊，就写 `[group 邻居: Alice, Bob]`。

## 3. 让故事记住：条件

入门故事里，走到第四顶帐篷后会发生什么，要看读者之前做了什么：

```
:: Torch
[set has_torch]
Alice: In your left boot, as always.
```

```
:: Fourth tent
[wait 5m]
[if has_torch]
[[Nobody. But the sleeping bag is warm|Empty tent]]
[else]
[[What? It's pitch dark in here|Too dark]]
[end if]
```

`[set has_torch]` 会记住这件事；名称由你定，不能有空格。这几种写法都要单独占一行，每个 `[if …]` 都用 `[end if]` 结束，中间也可以放消息。想计数，就用 `[set trust + 1]` 和 `[if trust > 2]`。其余的见[条件：有时才显示的内容](chat-format.md#if-lines-shown-only-sometimes)。

## 4. 播放

在 Twine 里写的时候，点*运行*就够了。要把故事拿出来，用*构建 → 导出为Twee*，再用导出的文件替换 `starter` 文件夹里的 `base-camp_en.twee`。用文本编辑器的话，保存就行。

再把文件夹拖到[播放器](https://campfires.ink/play/)上。哪一行像是写错了，它会问：*是不是想写 [picture …]？* 测试时不想等，就在设置里关掉*等待时间*。

就这么简单。下面的内容，想写得更丰富时再看。

## 更多写法

| 写法 | 用途 |
|---|---|
| `[group 邻居: Alice, Bob]` | 群聊 |
| `[chat Alice]` | 回到私聊 |
| `[wait 25m]` | 等待：`10s`、`25m`、`3h` |
| `[Alice睡着了 8h]` | 等待，并显示你自己写的状态 |
| `[Bob已离线]` | 只有状态，不等待 |
| `[信号中断]` | 系统消息：方括号里写什么都行 |
| `**粗体**`、`*斜体*` 或 `_斜体_`、`~~删除线~~` | 文字样式，消息里任何地方都能用（Markdown）。ink 里一行不能以 `*` 或 `~` 开头：前面加上名字 `Alice:` 就行 |
| `// 这时 Alice 已经知道了` | 写给自己的注释，不会显示 |
| `[voice hum.mp3]`、`[video cat.mp4]`、`[location 大门口]` | 其他类型的消息 |
| `[ask name 你叫什么名字？]` | 让读者输入回答，之后在 Twine 里用 `$name`、在 ink 里用 `{name}` 显示（ink 里要先声明：`VAR name = ""`） |
| `[[picture gate.png: 这扇门\|home]]`，ink 里写 `* [picture gate.png: 这扇门] -> home` | 图片选项 |
| `[day 第二天]` | 新的一天 |
| `[profile Alice alice.png: 负责照看花园。]` | 从这里起 Alice 的头像和个人资料（浏览器里）。如果 Alice 已经发过消息，聊天里还会显示“Alice更新了个人资料”。群聊也可以有资料 |
| `[checkpoint 大门口]` | 返回点：读完结局后可以回到这里 |

- **忙碌**：私聊里，30 秒以上的 `[wait …]` 会自动显示 `[Alice正在忙]`。只有想显示状态但不等待时才自己写 `[Alice正在忙]`；群聊里则可以加上时长（`[Alice正在忙 25m]`）。
- **每一天都是返回点**：读完结局后，读者可以回到除第一天以外的每一天。想加别的地方，比如最后一次抉择之前，就写 `[checkpoint …]`。
- **提醒**：问题一直没回答，1 小时后和 24 小时后会各显示一次 `[Alice在等你]`。在设置里写 `reminders: 25m, 6h` 可以改时间，写 `reminders: off` 就不提醒。

设置写在名为 `StorySettings` 的片段里，每行一条；在 ink 里，每条设置是文件开头的一个标签，例如 `# reminders: off`。

<a id="in-ink"></a>

## 用 ink 写

还是入门故事，稍微短一点，在 Inky 里这样写。

```
# title: Base camp

VAR has_torch = false

[chat Alice]
Alice: Uh... count the tents.
* [There are four] -> fourth_tent
* [I'll find my torch] -> torch

== torch
~ has_torch = true
Alice: In your left boot, as always.
-> fourth_tent

== fourth_tent
Alice: We brought three. Go and look.
[wait 5m]
{ has_torch:
    * [Nobody. But the sleeping bag is warm] -> empty_tent
- else:
    * [What? It's pitch dark in here] -> too_dark
}

== empty_tent
[ending Still warm]
-> END

== too_dark
[ending In the dark]
-> END
```

条件用的是 ink 自己的写法。点 *File → Export to JSON*，拖入 `.json` 文件，不是 `.ink` 文件。

## 添加图片和声音

一个故事由一个 Twee 或 ink 文件和它的媒体文件组成。文件名以故事的语言代码结尾：`gate_zh.twee`、`gate_zh.json`。给它建一个文件夹，把图片、声音、音乐、视频、字体和样式表放进里面的 `media`：

```
gate/
  gate_zh.twee
  media/
    gate.png
    hum.mp3
```

- 图片用 PNG 或 JPEG，语音消息用 MP3，每个最大 2 MB。视频用 MP4。
- **音乐**只在浏览器里播放。设置里的 `music: rain.mp3` 会在整个故事里循环播放。`[music chase.mp3]` 从这一行起换成它，`[music chase.mp3 once]` 只播一遍，`[music off]` 停止播放。用 MP3，每个最大 20 MB。
- **音效**也只在浏览器里播放：`[sound door.mp3]` 播一次，与音乐同时响，不显示任何内容。用 MP3，每个最大 2 MB。
- 只使用自己制作或有权使用的素材。

## 选择外观

在浏览器里，故事可以从播放器的某个[主题](looks.md#a-skin)开始，再配上自己的颜色、形状、字体和声音。这些也是设置：

```
skin: whazzup
skin name: 暮色
light background: f3e9f0
dark background: 1a1118
dark mine: 8d4a7e
```

`mode: time` 让故事按自己的时钟（`[time 23:40]`）白天变亮、夜里变暗；`mode: dark` 则始终是深色。写上 `lock skin: on`，读者就不能更改主题，用这个故事做成的应用也不会带其他主题。

不想让故事看起来像聊天软件，可以用 `layout: log`，再加上自己的样式表：命名为 `skin.css`，放进 `media` 或故事文件旁边，就会生效。它还能装饰托管故事外面的那部手机。[这个例子](../../../testdata/field-notes)就是一本笔记本。详见[外观](looks.md)。

## 检查

- **检查**：播放器会指出像是写错的行。`storyengine check -v gate` 还会列出缺少的文件和到不了的片段；它是 [`storyengine` 程序](../../../README.md#the-storyengine-program)的一部分。
- **不想等待**：在播放器的设置里关掉*等待时间*。在故事的设置里写 `skip delays: on`，会对所有人生效：测完记得删掉。

## 接下来

- [翻译](translations.md)
- [发布](publishing.md)：发布到 campfires.ink，不需要网站或账号；也可以放到自己的网站，或做成 Android 应用
- 它还能在 Signal、Telegram、Discord 或 Slack 的聊天机器人里播放：方法见[主 README](../../../README.md)。
