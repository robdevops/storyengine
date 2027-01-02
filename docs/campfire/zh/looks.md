# 外观

[English](../looks.md) · **中文** · [Français](../fr/looks.md) · [Deutsch](../de/looks.md) · [Español](../es/looks.md) · [日本語](../ja/looks.md) · [한국어](../ko/looks.md) · [Русский](../ru/looks.md)

故事在[播放器](player.md)里可以是什么样子，网页和 Android 应用都适用：选一个[主题](#a-skin)作为起点，配上自己的颜色和声音；想改得更多，就用[样式表](#a-style-sheet)。所有页面都在[目录](README.md)里。

<a id="a-skin"></a>

## 主题

这些设置写在 `StorySettings` 里，或写成 ink 文件开头的标签，让故事在[播放器](player.md)里有自己的样子。每一项都可以不写：

```
skin: default
skin name: 温室
light background: e6ecd9
light mine: 3c6b2f
dark background: 12190f
dark mine: 477d38
bubbles: soft
text font: hand.woff2
message sound: tap.mp3
```

| 设置 | 含义 |
|---|---|
| `skin` | 故事一开始用的主题：`default`、`bubblegum`、`paper`、`wildflower`、`nightgarden`、`neon`、`terminal`、`riot`、`brick`、`orbit`、`walnut`、`umessage`、`whazzup`、`bookface`、`instasham`、`wegossip`、`crapchat`、`telegrim` 或 `xitter`。写其他名称就用默认主题 |
| `lock skin` | `off`：读者可以换主题，用这个故事做成的应用或网页也带上所有主题；不写就都没有（[锁定主题](#lock-the-skin)） |
| `mode` | 读者的*夜间模式*为*自动*（一开始就是）时，故事显示成什么样。`light` 或 `dark`：始终浅色或深色。不写这一项，就跟随读者的设备 |
| `skin name` | 让它成为故事自己的主题，以这个名称和其他主题列在一起。下面的设置也有同样的作用，没有名称时就用故事标题。它就是在 `skin` 的基础上做了改动 |
| `light 名称`、`dark 名称` | 下面某种颜色在浅色或深色模式下的值：`rgb` 或 `rrggbb`，不加 `#`，因为它在 ink 里表示标签的开头 |
| `bubbles`、`pictures` | 消息和头像的边角：`round`（圆形）、`soft`（圆角）或 `square`（方形） |
| `text font`、`title font` | WOFF2、WOFF、TTF 或 OTF，最大 2 MB |
| `message sound`、`sent sound`、`choice sound` | 收到消息、发出消息、出现选项时的声音：MP3，最大 2 MB。有 `message sound` 时，读者的*消息提示音*一开始就是开的：消息和通知都有声音。没有的话就不显示这项设置，也没有声音 |
| `layout` | `log`：用一栏文字代替聊天列表，没有顶栏，选项在文字下方。所有聊天的消息按顺序排在一起，所以适合只有一个聊天的故事 |

颜色有：`background`（背景）、`panel`（面板）、`text`（文字）、`muted`（小字）、`line`（线条）、`button`（按钮）、`bubble` 和 `bubble text`（别人的消息）、`mine` 和 `mine text`（读者的消息）、`accent` 和 `accent text`（按钮、醒目标记）、`active`（链接、在线的人）、`wait` 和 `wait text`（等待卡片）。

字体和声音只从 `media` 读取。用不了的设置会被忽略，打开故事时会有提示，`storyengine check` 也会指出来。读者看到的就是这个主题，也可以让读者[自己选](#lock-the-skin)。人物的图片写在 [`[profile …]` 行](chat-format.md#messages-and-bracket-lines)里。

<a id="lock-the-skin"></a>

## 锁定主题

故事一直使用开始时的主题：播放器的设置里没有*主题*，读者以前选的主题也不生效。故事自己的颜色和 `skin.css` 加在 `skin` 上面，所以也一样；写了 `mode` 的话，设置里也没有*夜间模式*。写上 `lock skin: off`，读者就可以自己选主题。在编辑器里，就是*主题*下面的*读者可以选择主题（文件会更大）*。

```
skin: neon
lock skin: off
```

以 `?look=neon` 结尾的链接仍会用那个主题打开网上的故事；写上 `lock skin: on` 就连这也不行。

用故事在网站上或通过 [`mobile/build.sh`](../../../mobile/README.md) 做成的 Android 应用、从编辑器导出的网页，以及用 `node scripts/storyonly.js web/player.html STORY_FOLDER` 生成的网页，都只带这个故事的主题，播放器页面会因此小四分之一左右；写了 `lock skin: off`，就会带上所有主题。有多种语言时，每个文件的 `skin` 都要相同，否则会保留所有主题。Twine 发布的网页和故事库里的网页始终包含所有主题，但只显示故事自己的那个。

<a id="a-style-sheet"></a>

## 样式表

把名为 `skin.css` 的文件（最大 256 KB）放在 `media` 里或故事文件旁边，故事就有了使用这份样式表的专属主题，可以完全不像聊天软件。不需要任何设置：文件在就生效，两处都有时用 `media` 里的，对文件夹里的所有故事都有效。[这个例子](../../../testdata/field-notes)是一页笔记本。它加在 `skin` 上面；如果读者换了别的主题，就不再使用它。它用到的图片和字体放在 `media` 里。没有 `skin.css` 时，会使用带 `stylesheet` 标签的 Twee 片段，Twine 自己的样式表就存在那里。`@media (prefers-color-scheme: dark)` 里的规则，跟随读者的*夜间模式*和故事的 `mode`。

下面这些类是可以设置样式的部分，以后也会保留。标签和属性也能用，但只有这里列出的能保证一直有效：

| 类 | 含义 |
|---|---|
| `.story` | 整个屏幕 |
| `.chats`、`.chat-row` | 聊天列表，以及其中一项 |
| `.title`、`.search`、`.buttons` | 列表上方：故事标题、搜索框，以及聊天、搜索和设置按钮 |
| `.filters` | 全部、未读和群聊的筛选按钮，有四个或更多聊天时出现 |
| `.people` | 一排头像，点开就是对应的聊天，有五个或更多聊天时出现 |
| `.chat`、`.header` | 打开的聊天，以及显示名称的顶栏 |
| `.scroll`、`.messages` | 聊天中可以滚动的区域，以及里面的消息栏 |
| `.turn`、`.turn-body` | 同一个人连续发的消息，带头像；以及不带头像的部分 |
| `.message` | 一条消息，或故事的一行：`data-from` 是 `me`、`other` 或 `notice`，`data-name` 是发送者，`data-kind` 是 `say`、`picture`、`video`、`voice`、`location`、`typing`、`status`、`gap` 之一 |
| `.name`、`.photo` | 消息里的发送者名字，以及图片或视频。每个聊天里都有名字，读者自己的消息上方也有，但只在群聊里显示其他人的 |
| `.sent` | 读者最后一条消息下方的文字 |
| `.intro` | 聊天开头的卡片：头像、名字和简介 |
| `.face` | 任何位置的头像 |
| `.typing` | 正在输入时的小圆点 |
| `.choices`、`.question` | 消息下方的区域，以及结局处的标题 |
| `.choice` | 选项 |
| `.answer` | 输入回答的文本框。故事里有 `[ask …]` 时，要让它保持可见 |
| `.wait` | 等待卡片 |
| `.ending` | 结局后的按钮 |
| `.profile`、`.profile-photo`、`.bio` | 资料页、上面的图片和文字 |

不是每个主题都会显示 `.search`、`.filters`、`.people`、`.name`、`.sent` 和 `.intro`：用 `display: block` 或 `flex` 显示，用 `none` 隐藏。各个主题本身也是这样的样式表，在[播放器](../../../web/player.html)里各占一段，可以拿来当起点；它们用的是页面自己的名称。

在电脑或平板上，托管在 campfires.ink 的故事（比如故事库里的）会显示在一部手机里。下面这些类是手机的各个部分，可以单独写规则，播放器的其他地方都不用它们：

| 类 | 含义 |
|---|---|
| `.phone` | 手机。`--pt`、`--pr`、`--pb` 和 `--pl` 是外壳在上、右、下、左超出屏幕的距离，`--case` 和 `--glass` 是外壳和屏幕的圆角，`--wide` 和 `--tall` 是屏幕的最大尺寸（宽 320 到 440 像素） |
| `.phone-case` | 屏幕下面画出的外壳。可以用 `::before` 和 `::after` 添加细节 |
| `.phone-screen` | 屏幕边缘 |
| `.phone-room` | 手机后面的背景 |

它们不能隐藏或遮住屏幕。在手机上只有屏幕。手机的样子以所用的 `skin` 为基础。下面这些主题有自己的手机：

| 主题 | 手机的样子 |
|---|---|
| `bubblegum` | 粉色翻盖手机，果冻按键，挂着小挂饰 |
| `paper` | 一片白瓷：最简洁 |
| `wildflower` | 画着虞美人、矢车菊和雏菊的瓷器 |
| `nightgarden` | 黑漆配金色牡丹，背后是一轮大月亮 |
| `neon` | 八十年代的随身听，有握把和背带；夜里是棕榈树和网格 |
| `terminal` | 米色电脑终端：白天琥珀色，夜里绿色 |
| `riot` | 朋克风：掉漆、胶带、铆钉和撕破的海报 |
| `brick` | 九十年代的手机，有天线、按键和单色屏幕 |
| `orbit` | 钛金属脊架上的一片玻璃，悬在行星上空 |
| `walnut` | 七十年代的胡桃木音响，有旋钮和两个表头 |

另外九个主题用自身配色的纤薄手机，后面是虚化的场景。使用这九个主题时，如果故事有自己的颜色或样式表，则改用一部朴素的深色手机：

| 主题 | 手机后面的场景 |
|---|---|
| `default` | 湖边营地，夜里篝火燃起 |
| `umessage` | 窗边整洁的书桌，有冰咖啡和一大盆绿植 |
| `whazzup` | 一家人的厨房，有茶、水果和冰箱上的儿童画 |
| `bookface` | 客厅，一只猫睡在扶手椅上 |
| `instasham` | 为拍照布置的一角，旁边是一堆杂物 |
| `wegossip` | 俯瞰中国城市的茶桌，摆着西瓜 |
| `crapchat` | 青少年的房间，有主题标志做成的毛绒玩具 |
| `telegrim` | 阁楼书桌，上方挂着纸飞机，窗外是积雪的屋顶 |
| `xitter` | 新闻编辑部的桌子，有主题小鸟做成的毛绒玩具 |

颜色可以写成 `var(--background)`、`var(--bubble-text)` 等，空格换成 `-`。在 `default` 以外的主题上，有些规则需要 `!important`。规则可以针对上面的类，写在 `@media` 或 `@supports` 里面或外面都行，`@keyframes` 和 `@font-face` 也能用；规则里不能再套规则。文件写成 `url(stars.png)` 这样：图片，或用于 `@font-face` 的字体。

其余的都会被忽略，打开故事时会有提示：`@import`、网址、`data:`、`image-set()`，以及上面没有列出的类和 id。故事文件谁都能写，所以样式表不能连接其他电脑（那样会泄露读者的信息），也不能更改或遮住不属于故事的部分：设置始终在右上角，随时可以打开。

<a id="a-theme-file"></a>

## 主题文件

[编辑器](https://campfires.ink/zh/write/)里的*导出主题*会生成一个 zip，可以让别的故事有同样的外观；用*导入主题*来读取：

- `theme.txt`：故事里的[主题](#a-skin)设置，每行一条，写作 `名称: 值`。
- `skin.css`：故事的样式表（如果有）。
- 上面用到的字体、声音和图片。

只有编辑器能读取它。不是用编辑器写的故事，请把 `theme.txt` 里的各行复制到 `StorySettings`，其他文件复制到 `media`。
