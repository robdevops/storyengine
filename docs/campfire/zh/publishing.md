# 发布、放到网上，或做成应用

[English](../publishing.md) · **中文** · [Français](../fr/publishing.md) · [Deutsch](../de/publishing.md) · [Español](../es/publishing.md) · [日本語](../ja/publishing.md) · [한국어](../ko/publishing.md) · [Русский](../ru/publishing.md)

写完的故事有三种方式交给读者。所有页面都在[目录](README.md)里。

- [发布到 campfires.ink](#publish-it-on-campfiresink)：得到一个可以分享的链接，不需要网站或账号
- [放到自己的网站](#put-it-online)
- [做成 Android 应用](#make-it-an-android-app)

[编辑器](editor.md)还能把故事存成一个 `.html` 文件，双击就能打开。

<a id="publish-it-on-campfiresink"></a>

## 发布到 campfires.ink

在[编辑器](editor.md)里点*发布*，故事会一起带过去。或者打开 [campfires.ink/publish](https://campfires.ink/zh/publish/)，拖入故事文件夹，也可以是 `.zip`、`.twee` 文件、导出的网页，或用它做成的 [Android 应用](#make-it-an-android-app)。*信息*里，已知的内容会自动填好。选一个类型，创建通行密钥或密钥文件，然后发布。可以分享的链接马上就有，地址取自故事标题：`campfires.ink/stories/the-gate`。如果别的故事已经用了这个地址，会在后面加几个字母。不需要账号。

打开链接的人可以直接读，也可以下载 `.zip`，用 Android 上的 campfire engine 应用或聊天机器人来读。如果你还把它做成 [Android 应用](#make-it-an-android-app)并一起发布，他们也能在那里获取应用。

页面靠你的密钥认出故事是你的：更新或删除都需要它。有了通行密钥，用指纹、面容或屏幕锁就能打开你的密钥，所有同步了通行密钥的设备都可以（比如通过 iCloud 或 Google 账号）。故事库保存的是上锁的密钥，无法打开它。密钥文件是同一个密钥的文件形式：请妥善保管，不要给别人。已经有密钥文件了？选中它，再点*创建通行密钥*，以后就能用通行密钥打开。万一丢了通行密钥，保存的密钥文件仍然有用。更新故事时链接不变，改了标题也一样。故事还会出现在[故事](https://campfires.ink/zh/stories/)列表里，除非你勾选*不公开列出*：那样只有拿到链接的人才能找到。主要类型是*成人*的故事一律不公开列出。

要修改标题、标签、*不公开列出*或其他展示信息，在同一页面点*先打开你的密钥*，打开密钥，再点故事旁边的*编辑详情*。故事的文件和链接都不变。

在*接受打赏*下可以填一个链接（比如你在打赏网站的页面）或钱包地址，再加一句说明。故事页面会把它显示在*支持作者*下。请核对两遍地址：钱转错了就找不回来。点*再添加一个*可以继续填，最多五个。

<a id="put-it-online"></a>

## 放到自己的网站

在 [campfires.ink](https://campfires.ink/zh/#share) 的*分享出去*部分下载播放器 `index.html`。它只播放你自己的故事，不支持商业游戏。也可以用这个仓库的副本和 [Node](https://nodejs.org) 来生成：

```sh
node scripts/storyonly.js web/player.html STORY_FOLDER > index.html
```

把故事文件夹压缩成 `story.zip`，和播放器一起放进网站空间的同一个文件夹。页面打开就是你的故事，不会提供别的故事。没有 `story.zip` 时，它会像完整播放器那样，请你选择故事。

在 Twine 里用[我们的故事格式](twine.md)，*构建 → 发布到文件*会生成这样一个网页。把故事的 `media` 文件夹放在它旁边。

<a id="make-it-an-android-app"></a>

## 做成 Android 应用

打开[应用制作页面](https://campfires.ink/zh/app/)，拖入故事文件夹，给应用起个名字，配个图标，然后下载。全部在你的浏览器里完成：故事不会上传。

应用做好后，页面会问你要不要同时把故事发布到网上。这是可选的。发布后会得到[一个链接](#publish-it-on-campfiresink)，读者可以在那里读故事或获取这个应用。以前发布过故事？在那里使用当时的通行密钥或密钥文件，应用就会加到故事原来的链接上。之后每次更新都要在应用制作页面做：从发布页面更新的版本不带应用，链接也就不再提供它。

新应用会附带一个密钥文件。请妥善保管，不要给别人：制作更新时需要它，而且没有别的备份。也可以点*存到我的通行密钥*：打开发布密钥的那个通行密钥，也就能打开你的应用密钥，最多 100 个。文件也请保存一份，以防丢了通行密钥。图标也要留着，故事的标题和文件名不要改，否则读者更新后得从头开始。

想从代码构建应用，见 [Android 版 campfire engine](../../../mobile/README.md)。
