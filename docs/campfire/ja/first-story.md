# 10分で書くはじめての物語

[English](../first-story.md) · [中文](../zh/first-story.md) · [Français](../fr/first-story.md) · [Deutsch](../de/first-story.md) · [Español](../es/first-story.md) · **日本語** · [한국어](../ko/first-story.md) · [Русский](../ru/first-story.md)

チャットで進む物語は、台本のように書いたメッセージの並びです。たとえば`Alice: 家にいる？`と書きます。必要なのはウェブブラウザだけで、インストールするものはありません。すべてのページは[目次](README.md)にあります。

いちばん手軽なのは[エディター](https://campfires.ink/ja/write/)です。ダウンロードは不要で、物語の地図、書くとすぐに再生するスマホ、どの種類の行も書けるボタンがそろっています。最初からサンプルの物語が入っていて、すぐに書き換えられます。書き終えたら[公開](publishing.md)へ飛んでもかまいませんし、このまま読み進めてもかまいません。書き方はどこでも同じです。ほかの機能は[エディター](editor.md)で説明しています。

すべての書き方と設定は[チャットの書式](chat-format.md)にあります。完成した長めの例もリポジトリに入っています。画像、音、スキン、ドイツ語訳の付いた[Twee版](../../../testdata/between-floors)と、[ink版](../../../testdata/between-floors-ink)です。

## 1. サンプルの物語を手に入れる

[サンプルの物語](https://campfires.ink/starter/story.zip)をダウンロードして展開します。`starter`というフォルダに小さな物語が入っています。画像、選択肢、条件、待ち時間と、3つのエンディングがあります。

[プレーヤー](https://campfires.ink/play/)を開き、`starter`フォルダをドロップすると、物語が始まります。物語はパソコンの中だけにあり、プレーヤーは何もアップロードしません。（どちらもこのリポジトリにもあります：`starter`と`web/player.html`。）

## 2. 書き換える

どれか1つを選びます。

- **Twine**：物語を地図で表示します。[twinery.org](https://twinery.org)を開いて「Use in your browser」を選び、「ライブラリ → インポート」で`base-camp_en.twee`を選びます。箱をダブルクリックすると編集できます。下の説明に沿って、専用のストーリー形式も追加してください。
- **テキストエディター**：メモ帳などで`base-camp_en.twee`を開きます。
- **[Inky](https://www.inklestudios.com/ink/)**：inkを知っているなら、`base-camp.ink`を開きます。[inkで書く](#in-ink)をご覧ください。

**Twine用の形式**を使うと、物語の行が色分けされ、行を書き込むボタンが付き、Twineの「プレイ」ボタンで再生できるようになります。追加は一度だけです。「Twine → ストーリー形式 → 追加」で次のアドレスを入力し、「既定のストーリー形式として使用」を選びます。

```
https://campfires.ink/campfire.js
```

インポートした物語やすでに書き始めていた物語では、「ストーリー → 詳細」でもこの形式を選びます。それまでは、パッセージの上のボタンは別の形式のものです。「プレイ」を押すと、物語が新しいタブで開きます。Twineには画像や音が入っていないので、物語の`media`フォルダをそのタブに一度だけドロップしてください。[さらに詳しく](twine.md)。

地図の箱（パッセージ）には、次のような行が入っています。

```
[chat Alice]
Alice: Hey, are you awake?
Alice: [picture base-camp.png: Uh... count the tents.]
[[There are four]]
[[I'll find my torch|Torch]]
```

- `Alice: …`はAliceからのメッセージです。読者自身のメッセージは、タップして選んだ選択肢です。
- **一重**の角括弧の行は、トークを開く、画像を見せる、待つ、物語を終える、といった動作をします。
- **二重**の角括弧の行は選択肢です。`[[There are four]]`は同じ名前のパッセージに、`[[I'll find my torch|Torch]]`は`Torch`に進みます。Twineでは、新しい選択肢を書くとパッセージが自動でできます。行き先とは別の言葉を付けた選択肢は、1つだけでもボタンになります。`[[Torch]]`だけなら、そのまま`Torch`に進みます。

物語の最初の行は`[chat Alice]`です。グループなら`[group ご近所: Alice, Bob]`のように書きます。

## 3. 覚えさせる：条件

サンプルの物語では、4つ目のテントに行く場面が、読者のそれまでの行動で変わります。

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

`[set has_torch]`で覚えます。名前は自由に決められますが、空白は使えません。これらはそれぞれ1行に単独で書き、`[if …]`は必ず`[end if]`で閉じます。間にはメッセージも入れられます。数を数えるなら`[set trust + 1]`と`[if trust > 2]`を使います。詳しくは[条件：あるときだけ表示する行](chat-format.md#if-lines-shown-only-sometimes)をご覧ください。

## 4. 再生する

Twineで書いている間は「プレイ」で十分です。Twineから取り出すには、「ビルド → Tweeとしてエクスポート」で保存したファイルを、`starter`フォルダの`base-camp_en.twee`と入れ替えます。テキストエディターなら保存するだけです。

もう一度フォルダを[プレーヤー](https://campfires.ink/play/)にドロップします。書き間違いらしい行があると、「もしかして：[picture …]」のように教えてくれます。待たずに試したいときは、プレーヤーの設定で「待ち時間」をオフにします。

これで基本は終わりです。ここから先は、もっと使いたくなったときに読んでください。

## そのほかの行

| 書き方 | 用途 |
|---|---|
| `[group ご近所: Alice, Bob]` | グループトーク |
| `[chat Alice]` | 個別トークに戻る |
| `[wait 25m]` | 待ち時間：`10s`、`25m`、`3h` |
| `[Aliceは就寝中 8h]` | 好きな言葉のステータスを出して待つ |
| `[Bobはオフライン]` | 待たずにステータスだけ出す |
| `[電波が途切れた]` | システムメッセージ。括弧の中は好きな言葉で書ける |
| `**太字**`、`*斜体*`または`_斜体_`、`~~取り消し線~~` | 文字の飾り。メッセージのどこでも使える（Markdown）。inkでは行を`*`や`~`で始められないので、前に`Alice:`のように名前を付ける |
| `// Aliceはもう知っている` | 自分用のメモ。表示されない |
| `[voice hum.mp3]`、`[video cat.mp4]`、`[location 門]` | そのほかのメッセージ |
| `[ask name お名前は？]` | 文字で入力する答え。あとでTwineでは`$name`、inkでは`{name}`と書くと表示される（inkでは先に`VAR name = ""`と宣言する） |
| `[[picture gate.png: この門\|home]]`、inkでは`* [picture gate.png: この門] -> home` | 画像の選択肢 |
| `[day 2日目]` | 新しい日 |
| `[profile Alice alice.png: 庭の手入れが好き。]` | ここから先のAliceの画像とプロフィール文（ブラウザの場合）。Aliceがすでに発言していれば、トークに「Aliceがプロフィールを更新しました」とも出る。グループにも付けられる |
| `[checkpoint 門]` | エンディングから戻れる場所 |

- **取り込み中。** 個別トークで30秒以上の`[wait …]`があると、「取り込み中です」というステータスが自動で出ます。自分で`[Aliceは取り込み中]`と書くのは、待たずにステータスだけ出すときと、グループで長さを付けて使うとき（`[Aliceは取り込み中 25m]`）だけです。
- **日はチェックポイントになる。** エンディングのあと、読者は最初の日以外の各日に戻れます。最後の決断の直前など、ほかの場所に戻れるようにするには`[checkpoint …]`を加えます。
- **返事の催促。** 質問に答えないままだと、1時間後と24時間後に「Aliceが返事を待っています」と出ます。設定に`reminders: 25m, 6h`と書くと時間を変えられ、`reminders: off`で出なくなります。

設定は`StorySettings`という名前のパッセージに1行ずつ書きます。inkでは、`# reminders: off`のようなタグとしてファイルの先頭に書きます。

<a id="in-ink"></a>

## inkで書く

サンプルの物語を少し短くして、Inkyで書くとこうなります。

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

条件はink本来の書き方です。「File → Export to JSON」で書き出し、`.ink`ではなく`.json`ファイルをドロップします。

## 画像と音を加える

物語は、1つのTweeまたはinkのファイルとメディアでできています。ファイル名の最後には、`gate_en.twee`や`gate_en.json`のように物語の言語を付けます（日本語なら`_ja`）。物語ごとにフォルダを作り、その中の`media`フォルダに画像、音、音楽、動画、フォント、スタイルシートを入れます。

```
gate/
  gate_en.twee
  media/
    gate.png
    hum.mp3
```

- 画像はPNGかJPEG、ボイスメッセージはMP3で、それぞれ2 MBまでです。動画はMP4です。
- **音楽**はブラウザでだけ流れます。設定に`music: rain.mp3`と書くと、物語の間ずっと繰り返し流れます。`[music chase.mp3]`でその行から曲が変わり、`[music chase.mp3 once]`で1回だけ流れ、`[music off]`で止まります。MP3で、1曲20 MBまでです。
- **効果音**もブラウザだけです。`[sound door.mp3]`は音楽に重ねて1回鳴り、画面には何も出ません。MP3で、それぞれ2 MBまでです。
- 使うのは、自分で作ったものか、使う許可のあるものだけにしてください。

## 見た目を選ぶ

ブラウザでは、プレーヤーの[スキン](looks.md#a-skin)のどれかで物語を始められ、色、形、フォント、音も決められます。これも設定に書きます。

```
skin: whazzup
skin name: 夕暮れ
light background: f3e9f0
dark background: 1a1118
dark mine: 8d4a7e
```

`mode: time`にすると、物語の中の時刻（`[time 23:40]`）に合わせて、昼は明るく夜は暗くなります。`mode: dark`なら常に暗いままです。`lock skin: on`にすると読者はスキンを変えられず、その物語から作ったアプリにはほかのスキンが入りません。

メッセージアプリらしくない見た目にしたい物語には、`layout: log`と自分のスタイルシートがあります。`skin.css`という名前で`media`の中か物語と同じ場所に置けば使われます。公開した物語を囲むスマホの見た目も変えられます。[この例](../../../testdata/field-notes)はノートのような見た目です。詳しくは[見た目](looks.md)をご覧ください。

## 確認する

- **チェックする：** 書き間違いらしい行はプレーヤーが教えてくれます。`storyengine check -v gate`なら、足りないファイルや誰もたどり着けないパッセージも一覧にします。これは[`storyengine`プログラム](../../../README.md#the-storyengine-program)の機能です。
- **待たずに読む：** プレーヤーの設定で「待ち時間」をオフにします。物語の設定に`skip delays: on`と書くと全員に効くので、終わったら消してください。

## 次に読むもの

- [翻訳する](translations.md)
- [公開する](publishing.md)：ウェブサイトもアカウントもなしでcampfires.inkに、自分のウェブサイトに、またはAndroidアプリとして
- Signal、Telegram、Discord、Slackのボットでも動きます。方法は[メインのREADME](../../../README.md)にあります。
