# 번역

[English](../translations.md) · [中文](../zh/translations.md) · [Français](../fr/translations.md) · [Deutsch](../de/translations.md) · [Español](../es/translations.md) · [日本語](../ja/translations.md) · **한국어** · [Русский](../ru/translations.md)

이야기 하나를 여러 언어로 만들 수 있어요. 독자의 언어가 있으면 그 언어로 나오고, 설정의
*언어*에서 바꿔도 읽던 위치는 그대로예요. 모든 문서는 [목차](README.md)에서 볼 수 있어요.

방법은 두 가지이고, Twee와 ink 모두 같아요.

- **언어마다 이야기 파일 하나:** 같은 폴더에 이야기 전체를 `gate_de.twee`로 다시 써요.
- **번역 파일:** 번역한 줄만 담아 이야기 파일 옆에 둬요.

글자가 있는 사진은 언어별 사본을 둘 수 있어요. `gate_de.png`가 있으면 `gate.png` 대신 나와요.
음성 메시지, 동영상, 음악도 `steps_de.mp3`처럼 하면 돼요.

이야기를 이미 웹페이지로 내놓았다면 새 언어 파일에도 처음과 같은 제목을 쓰세요. 독자가 읽던 위치를
제목으로 찾기 때문이에요. 앱 만들기에서는 알아서 맞춰 줘요.

## 언어마다 이야기 파일 하나

파일 이름에 언어를 붙이세요. `night-walk_en.twee`와 `night-walk_de.twee`, 또는
`night-walk.de.twee`처럼 마지막 `_`나 `.` 뒤에 코드를 써요. 제목은 모두 같아야 해요. 코드는 `en`,
`de`, `fr`, `es`, `it`, `pt`, `nl`, `pl`, `sv`, `tr`, `ru`, `uk`, `ja`, `ko`, `zh`(또는 `cn`),
그리고 중남미 스페인어 `es-419`예요. 목록에는 이야기가 하나로 나와요.

<a id="a-translation-file"></a>

## 번역 파일

이야기 파일의 전체 이름 뒤에 붙여 이름을 지어요: `night-walk_en.twee.fix.fr.json`.

```json
{"lang": "fr", "kind": "translation", "fixes": [
  {"id": "T:Start#2", "en": "…", "text": "Alice: Tu dors ?"},
  {"id": "T:Start#4", "en": "…", "text": "[[Un hérisson, sûrement|Some hedgehog, surely]]"}
]}
```

- **`lang`**: 번역한 언어예요. **`kind`**: 항상 `translation`이에요. 원문을 바로잡으려면 이야기
  자체를 고치세요.
- **`id`**: 어느 줄인지 가리켜요. `T:Start#2`는 `Start` 구절의 세 번째 줄이에요. 빈 줄과 `//` 주석은
  빼고 0부터 세요. ink에서는 그 knot의 세 번째 텍스트이고, 선택지와 태그의 텍스트도 함께 세요. `T:#N`은 첫 knot
  앞에 있는 텍스트예요.
- **`en`**: 이야기 파일에 있는 줄의 지문이에요. 원문이 어떤 언어든 이름은 `en`이에요. 나중에 줄을
  고쳤을 때 예전 번역이 나오지 않게 해 줘요. 처음에는 비워 둬도(`""`) 되고,
  [`storyengine` 프로그램](../../../README.md#the-storyengine-program)이 모두 채워 줘요.

  ```
  storyengine fixstamp night-walk_en.twee night-walk_en.twee.fix.fr.json
  ```

- **`text`**: 번역한 줄이에요. 선택지는 이어지는 구절을 그대로 둬요:
  `[[Un hérisson, sûrement|Some hedgehog, surely]]`.
- **`base`**: `lang` 옆에 쓰고, 이야기에 이미 있는 언어의 변형일 때 필요해요.
  `"lang": "es-419", "base": "es"`라고 쓰면 파일에 없는 줄은 원문이 아니라 스페인어 이야기에서
  가져와요. id와 `en`은 그대로 원문의 것이에요.

알아 두세요:

- 번역이 없거나 그 뒤로 원문이 바뀐 줄은 이야기 파일에 있는 대로 나와요. 몇 줄인지는
  `storyengine check`가 알려 줘요.
- 대괄호 줄에서는 첫 단어, 파일, 변수, 길이를 그대로 두고, `[if …]`와 `[set …]` 줄은 전부 그대로
  둬요. 나머지는 바꿀 수 있어요. 사진 설명, 제목, 채팅이나 그룹 이름, 질문, 장소, 돌아갈 지점, 상태,
  프로필 소개예요.
- 이야기 파일 이름에 언어가 있어야 해요(`_en`).
- 같은 언어의 이야기 파일과 번역 파일이 모두 있으면 이야기 파일을 써요.
