# 翻译

[English](../translations.md) · **中文** · [Français](../fr/translations.md) · [Deutsch](../de/translations.md) · [Español](../es/translations.md) · [日本語](../ja/translations.md) · [한국어](../ko/translations.md) · [Русский](../ru/translations.md)

一个故事可以有多种语言。只要有读者的语言，就会自动选用；读者也可以在设置的*语言*里更改，进度不会丢失。所有页面都在[目录](README.md)里。

有两种方式，Twee 和 ink 都适用：

- **每种语言一个故事文件**：在同一个文件夹里，把整个故事另写一份，如 `gate_de.twee`。
- **翻译文件**，放在故事文件旁边，只包含译文。

带文字的图片可以为某种语言另备一份，如 `gate_de.png`，会代替 `gate.png` 显示。语音消息、视频和音乐也可以：`steps_de.mp3`。

如果故事已经作为网页发布，新语言的文件要用和第一个文件相同的标题：读者的进度靠标题来识别。应用制作页面会自动处理好。

## 每种语言一个故事文件

文件名带上语言代码：`night-walk_en.twee` 和 `night-walk_de.twee`，或 `night-walk.de.twee`，代码放在最后一个 `_` 或 `.` 之后。各文件的标题要相同。可用的代码有 `en`、`de`、`fr`、`es`、`it`、`pt`、`nl`、`pl`、`sv`、`tr`、`ru`、`uk`、`ja`、`ko`、`zh`（或 `cn`），以及表示拉丁美洲西班牙语的 `es-419`。故事在列表里只出现一次。

<a id="a-translation-file"></a>

## 翻译文件

它的名称以故事的完整文件名开头：`night-walk_en.twee.fix.zh.json`。

```json
{"lang": "zh", "kind": "translation", "fixes": [
  {"id": "T:Start#2", "en": "…", "text": "Alice: 你醒着吗？"},
  {"id": "T:Start#4", "en": "…", "text": "[[肯定是只刺猬|Some hedgehog, surely]]"}
]}
```

- **`lang`** 是译文的语言，**`kind`** 始终是 `translation`：要改正原文，请直接改故事。
- **`id`** 指明是哪一行。`T:Start#2` 是片段 `Start` 的第三行：从 0 开始数，空行和 `//` 注释不算。在 ink 里，它是那个节点（knot）的第三段文字，选项和标签里的文字也算在内；`T:#N` 是第一个节点之前的文字。
- **`en`** 是故事文件里那一行的指纹，不管故事是什么语言。这样你以后改了某一行，就不会再显示旧的译文。一开始可以留空（`""`），[`storyengine` 程序](../../../README.md#the-storyengine-program)会全部填好：

  ```
  storyengine fixstamp night-walk_en.twee night-walk_en.twee.fix.zh.json
  ```

- **`text`** 是译文。选项通向的片段不变：`[[肯定是只刺猬|Some hedgehog, surely]]`。
- **`base`** 写在 `lang` 旁边，用于故事已有语言的变体：写了 `"lang": "es-419", "base": "es"`，文件里没有的内容会取自西班牙语版，而不是第一个文件。各个 id 和 `en` 仍以第一个文件为准。

注意事项：

- 没有译文的行，或之后改过的行，会显示故事文件里的原文；`storyengine check` 会告诉你有多少行。
- 方括号行要保留第一个词、文件名、变量和时长；`[if …]` 和 `[set …]` 整行都要保留。其余的都可以改：说明文字、标题、聊天或群聊的名称、问题、地点、返回点、状态或个人资料的文字。
- 故事文件的名称必须写明语言（`_en`）。
- 某种语言如果有完整的故事文件，就优先用它，而不用翻译文件。
