# 翻訳

[English](../translations.md) · [中文](../zh/translations.md) · [Français](../fr/translations.md) · [Deutsch](../de/translations.md) · [Español](../es/translations.md) · **日本語** · [한국어](../ko/translations.md) · [Русский](../ru/translations.md)

物語は複数の言語で用意できます。読者の言語があればそれで表示され、設定の「言語」でいつでも変えられます。読んだ位置は変わりません。すべてのページは[目次](README.md)にあります。

方法は3つあり、Tweeでもinkでも同じです。

- **[エディター](editor.md#translate)で**：メニューの「翻訳」を使います。下で説明するファイルは自動で作られます。
- **言語ごとの物語ファイル**：物語全体を`gate_de.twee`として書き直し、同じフォルダに置きます。
- **翻訳ファイル**：翻訳した行だけを入れて、物語のファイルと同じ場所に置きます。

文字の入った画像には、`gate_de.png`のように言語別のものを用意できます。`gate.png`の代わりに表示されます。

物語をすでにウェブページとして出しているなら、新しい言語のファイルにも最初と同じタイトルを付けてください。読者の読んだ位置はタイトルで見分けます。アプリ作成ページでは自動でそうなります。

## 言語ごとの物語ファイル

ファイル名に言語を付けます。`night-walk_en.twee`と`night-walk_de.twee`、または`night-walk.de.twee`のように、最後の`_`か`.`の後ろに言語コードを書きます。タイトルはどれも同じにします。使えるコードは`en`、`de`、`fr`、`es`、`it`、`pt`、`nl`、`pl`、`sv`、`tr`、`ru`、`uk`、`ja`、`ko`、`zh`（または`cn`）です。一覧には1つの物語として出ます。

<a id="a-translation-file"></a>

## 翻訳ファイル

名前は、物語のファイル名全体のあとに続けます：`night-walk_en.twee.fix.fr.json`。

```json
{"lang": "fr", "kind": "translation", "fixes": [
  {"id": "T:Start#2", "en": "…", "text": "Alice: Tu dors ?"},
  {"id": "T:Start#4", "en": "…", "text": "[[Un hérisson, sûrement|Some hedgehog, surely]]"}
]}
```

- **`lang`** は翻訳の言語です。**`kind`** は常に`translation`です。行を直したいときは、物語そのものを直してください。
- **`id`** はどの行かを示します。`T:Start#2`はパッセージ`Start`の3行目です。行は0から数え、空行は数えません。inkではそのノットの3つ目のテキストで、選択肢とタグのテキストも数えます。`T:#N`は最初のノットより前のテキストです。
- **`en`** は、物語のファイルにあるその行の指紋（ハッシュ）です。物語が何語でも名前は`en`です。あとで行を変えたとき、古い翻訳が表示されないようにするためのものです。最初は空（`""`）でかまいません。[`storyengine`プログラム](../../../README.md#the-storyengine-program)がすべて埋めます。

  ```
  storyengine fixstamp night-walk_en.twee night-walk_en.twee.fix.fr.json
  ```

- **`text`** は翻訳した行です。選択肢の行き先のパッセージはそのままにします：`[[Un hérisson, sûrement|Some hedgehog, surely]]`。
- **`base`** は`lang`と並べて書き、物語にすでにある言語の地域版に使います。`"lang": "es-419", "base": "es"`なら、ファイルにない行は最初の物語ではなくスペイン語の物語から取ります。`id`と`en`は、この場合も最初の物語のものです。

知っておくこと：

- 翻訳のない行や、翻訳後に変わった行は、物語のファイルのまま表示されます。`storyengine check`でその数がわかります。
- 角括弧の行では、最初の単語、ファイル名、変数、長さをそのままにします。`[if …]`と`[set …]`の行はすべてそのままです。変えられるのは、キャプション、タイトル、グループ名、ステータス、プロフィール文だけです。
- 物語のファイル名には言語（`_en`）が必要です。
- 同じ言語の物語ファイルと翻訳があれば、物語ファイルが使われます。
