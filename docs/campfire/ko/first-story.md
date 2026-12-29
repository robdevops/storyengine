# 10분 만에 쓰는 첫 이야기

[English](../first-story.md) · [中文](../zh/first-story.md) · [Français](../fr/first-story.md) · [Deutsch](../de/first-story.md) · [Español](../es/first-story.md) · [日本語](../ja/first-story.md) · **한국어** · [Русский](../ru/first-story.md)

채팅 이야기는 대본처럼 쓴 메시지 목록이에요: `Alice: 집에 있어?` 웹 브라우저만 있으면 되고, 설치할
것은 없어요. 모든 문서는 [목차](README.md)에서 볼 수 있어요.

가장 빠른 방법은 [편집기](https://campfires.ink/ko/write/)예요. 다운로드할 것이 없고, 이야기 지도와
쓰는 대로 재생되는 휴대폰 화면, 모든 줄을 넣어 주는 버튼이 있어요. 처음 열면 바로 고쳐 볼 수 있는
샘플 이야기가 나와요. 다 썼으면 [게시하기](publishing.md)로 넘어가거나 계속 읽으세요. 줄을 쓰는 법은
어디서나 같아요. 편집기의 다른 기능은 [편집기](editor.md)에 있어요.

모든 문법과 설정은 [채팅 형식](chat-format.md)에 있어요. 더 길고 완성된 예시도 저장소에 있어요.
사진과 소리, 스킨, 독일어 번역까지 든 [Twee 예시](../../../testdata/between-floors)와
[ink 예시](../../../testdata/between-floors-ink)예요.

## 1. 샘플 이야기 받기

[샘플 이야기](https://campfires.ink/starter/story.zip)를 다운로드하고 압축을 푸세요. `starter` 폴더에
짧은 이야기가 들어 있어요. 사진, 선택지, 조건, 대기가 있고 엔딩은 세 개예요.

[플레이어](https://campfires.ink/play/)를 열고 `starter` 폴더를 끌어다 놓으세요. 이야기가 재생돼요.
이야기는 내 컴퓨터에만 있고, 플레이어는 아무것도 업로드하지 않아요. (둘 다 이 저장소에도 있어요:
`starter`와 `web/player.html`.)

## 2. 고치기

하나를 고르세요.

- **Twine**: 이야기를 지도로 보여 줘요. [twinery.org](https://twinery.org)를 열고 *Use in your
  browser*를 누른 다음, *라이브러리 → 가져오기*에서 `base-camp_en.twee`를 고르세요. 상자를 두 번
  클릭하면 고칠 수 있어요. 아래처럼 campfire 스토리 형식도 추가하세요.
- **텍스트 편집기**: 메모장이면 충분해요. `base-camp_en.twee`를 여세요.
- **[Inky](https://www.inklestudios.com/ink/)**: ink를 쓸 줄 알 때 쓰세요. `base-camp.ink`를 열고
  [ink에서](#in-ink)를 보세요.

**campfire의 Twine 형식**은 이야기의 줄을 색으로 구분하고, 줄을 써 주는 버튼을 더하고, Twine의
*재생* 버튼으로 이야기를 재생해 줘요. 한 번만 추가하면 돼요. *Twine → 스토리 형식 → 추가*에서 이
주소를 넣고 *기본 스토리 형식으로 사용*을 누르세요.

```
https://campfires.ink/campfire.js
```

가져온 이야기나 이미 쓰던 이야기라면 *스토리 → 세부 사항*에서도 이 형식을 고르세요. 그 전에는 구절
위에 다른 형식의 버튼이 나와요. 이제 *재생*을 누르면 이야기가 새 탭에서 열려요. Twine에는 이야기의
사진과 소리가 없으니 `media` 폴더를 그 탭에 한 번 끌어다 놓으세요. [자세히 보기](twine.md).

지도의 상자 하나가 구절이고, 이런 줄이 들어 있어요.

```
[chat Alice]
Alice: Hey, are you awake?
Alice: [picture base-camp.png: Uh... count the tents.]
[[There are four]]
[[I'll find my torch|Torch]]
```

- `Alice: …`는 Alice가 보낸 메시지예요. 독자의 메시지는 독자가 누르는 선택지예요.
- 대괄호 **하나**로 된 줄은 동작이에요. 채팅을 열고, 사진을 보여 주고, 기다리고, 이야기를 끝내요.
- 대괄호 **두 개**로 된 줄은 선택지예요. `[[There are four]]`는 같은 이름의 구절로 이어지고,
  `[[I'll find my torch|Torch]]`는 `Torch`로 이어져요. Twine에서는 새 선택지를 쓰면 구절도 저절로
  생겨요. 버튼에 쓸 말을 따로 적은 선택지는 하나뿐이어도 버튼으로 나오고, `[[Torch]]`만 혼자 있으면
  바로 `Torch`로 넘어가요.

이야기의 첫 줄은 `[chat Alice]`이고, 그룹이면 `[group 이웃들: Alice, Bob]`이에요.

## 3. 기억하게 하기: 조건

샘플 이야기에서 네 번째 텐트로 가는 길은 독자가 앞에서 한 일에 따라 달라져요.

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

`[set has_torch]`가 기억해 줘요. 이름은 영문자로 띄어쓰기 없이 마음대로 지으세요. 이런 줄은 한 줄에 하나씩 쓰고,
`[if …]`마다 `[end if]`로 끝내요. 안에 메시지를 넣어도 돼요. 수를 세려면 `[set trust + 1]`과
`[if trust > 2]`를 쓰세요. 나머지는
[조건: 맞을 때만 나오는 줄](chat-format.md#if-lines-shown-only-sometimes)에 있어요.

## 4. 재생하기

Twine에서 쓰는 동안에는 *재생*이면 충분해요. 이야기를 꺼내려면 *빌드 → Twee로 내보내기*를 누르고,
`starter` 폴더의 `base-camp_en.twee` 자리에 그 파일을 넣으세요. 텍스트 편집기에서는 저장만 하면 돼요.

폴더를 [플레이어](https://campfires.ink/play/)에 다시 끌어다 놓으세요. 잘못 쓴 듯한 줄이 있으면 “혹시
[picture …]인가요?”처럼 알려 줘요. 기다리지 않고 시험하려면 설정에서 *대기 시간*을 끄세요.

이게 전부예요. 아래 내용은 더 해 보고 싶을 때 읽으세요.

## 다른 줄

| 줄 | 쓰임 |
|---|---|
| `[group 이웃들: Alice, Bob]` | 그룹 채팅 |
| `[chat Alice]` | 일대일 채팅으로 돌아가기 |
| `[wait 25m]` | 대기: `10s`, `25m`, `3h` |
| `[Alice is asleep 8h]` | 원하는 말로 쓴 상태를 보여 주며 대기 |
| `[Bob is offline]` | 대기 없는 상태 |
| `[신호 끊김]` | 시스템 메시지: 대괄호 안에 아무 말이나 쓰세요 |
| `**굵게**`, `*기울임*` 또는 `_기울임_`, `~~취소선~~` | 메시지 어디서나 쓰는 글자 모양(Markdown). ink의 줄은 `*`나 `~`로 시작할 수 없으니 앞에 `Alice:`처럼 이름을 쓰세요 |
| `// 이제 Alice도 안다` | 나만 보는 메모. 독자에게 나오지 않아요 |
| `[voice hum.mp3]`, `[video cat.mp4]`, `[location 대문]` | 다른 종류의 메시지 |
| `[ask name 이름이 뭐예요?]` | 독자가 입력하는 답. Twine에서는 `$name`, ink에서는 `{name}`으로 나중에 보여 줘요(ink에서는 먼저 `VAR name = ""`로 선언하세요) |
| `[[picture gate.png: 이쪽 문\|home]]`, ink에서는 `* [picture gate.png: 이쪽 문] -> home` | 사진으로 된 선택지 |
| `[day 둘째 날]` | 새 날 |
| `[profile Alice alice.png: 정원을 돌봐요.]` | 그때부터 보이는 Alice의 사진과 프로필 소개(브라우저에서). Alice가 메시지를 보낸 뒤라면 채팅에 “Alice 님이 프로필을 업데이트했어요”라고도 나와요. 그룹에도 프로필을 줄 수 있어요 |
| `[checkpoint 대문 앞]` | 엔딩에서 돌아갈 수 있는 지점 |

- **바쁨.** 일대일 채팅에서 30초 이상인 `[wait …]`은 `[Alice is busy]` 상태를 저절로 보여 줘요. 대기 없이
  상태만 보여 줄 때나, 그룹에서 길이와 함께 쓸 때(`[Alice is busy 25m]`)만 직접 쓰세요.
- **날마다 돌아갈 지점이 생겨요.** 엔딩이 나오면 독자는 첫날을 뺀 모든 날로 돌아갈 수 있어요. 마지막
  결정 직전처럼 다른 곳도 필요하면 `[checkpoint …]`를 추가하세요.
- **다시 알림.** 질문에 답이 없으면 1시간 뒤와 24시간 뒤에 `[Alice 님이 답장을 기다리고 있어요]`가
  나와요. 설정의 `reminders: 25m, 6h`로 시간을 바꾸고, `reminders: off`로 끌 수 있어요.

설정은 `StorySettings`라는 구절에 한 줄에 하나씩 써요. ink에서는 맨 위에 `# reminders: off`처럼 태그로
써요.

<a id="in-ink"></a>

## ink에서

샘플 이야기를 조금 줄여 Inky에서 쓴 모습이에요.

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

조건은 ink의 문법을 그대로 써요. *File → Export to JSON*을 누르고, `.ink` 파일이 아니라 `.json` 파일을
끌어다 놓으세요.

## 사진과 소리 넣기

이야기는 Twee나 ink 파일 하나와 미디어로 이루어져요. 파일 이름 끝에는 `gate_ko.twee`,
`gate_ko.json`처럼 이야기의 언어를 붙이세요. 폴더를 하나 만들고 사진, 소리, 음악, 동영상, 글꼴, 스타일
시트는 그 안의 `media` 폴더에 넣으세요.

```
gate/
  gate_ko.twee
  media/
    gate.png
    hum.mp3
```

- 사진은 PNG나 JPEG, 음성 메시지는 MP3이고 각각 2MB까지예요. 동영상은 MP4예요.
- **음악**은 브라우저에서만 재생돼요. 설정에 `music: rain.mp3`를 쓰면 이야기 내내 반복돼요.
  `[music chase.mp3]`는 그 줄부터 음악을 바꾸고, `[music chase.mp3 once]`는 한 번만 재생하고,
  `[music off]`는 음악을 꺼요. MP3이고 각각 20MB까지예요.
- **효과음**도 브라우저에서만 나와요. `[sound door.mp3]`는 음악 위로 한 번 재생되고, 화면에는 아무것도
  나오지 않아요. MP3이고 각각 2MB까지예요.
- 직접 만들었거나 써도 되는 것만 쓰세요.

## 모양 고르기

브라우저에서는 이야기를 플레이어의 [스킨](looks.md#a-skin) 중 하나로 시작하고 색, 모양, 글꼴, 소리를
따로 정할 수 있어요. 이것도 설정에 써요.

```
skin: whazzup
skin name: 해 질 녘
light background: f3e9f0
dark background: 1a1118
dark mine: 8d4a7e
```

`mode: time`은 이야기 속 시각(`[time 23:40]`)에 따라 낮에는 밝게, 밤에는 어둡게 해요. `mode: dark`는 항상
어둡게 해요. `lock skin: on`이면 독자가 스킨을 바꿀 수 없고, 이야기로 만든 앱에도 다른 스킨이 들어가지
않아요.

메신저처럼 보이지 않게 하려면 `layout: log`와 직접 만든 스타일 시트를 쓰세요. 파일 이름을 `skin.css`로
하고 `media` 안이나 이야기 파일 옆에 두면 적용돼요. campfires.ink에 올린 이야기를 감싸는 휴대폰도 꾸밀 수
있어요. [이 예시](../../../testdata/field-notes)는 공책처럼 생겼어요. 자세한 내용은 [꾸미기](looks.md)에
있어요.

## 검사하기

- **검사:** 잘못 쓴 듯한 줄은 플레이어가 알려 줘요. `storyengine check -v gate`는 없는 파일과 아무도 갈 수
  없는 구절도 알려 줘요. [`storyengine` 프로그램](../../../README.md#the-storyengine-program)에 들어
  있어요.
- **기다리지 않기:** 플레이어 설정에서 *대기 시간*을 끄세요. 이야기 설정에 `skip delays: on`을 쓰면
  모두에게 적용되니, 다 끝나면 빼세요.

## 다음

- [번역하기](translations.md)
- [게시하기](publishing.md): 웹사이트나 계정 없이 campfires.ink에, 내 웹사이트에, 또는 Android 앱으로
- Signal, Telegram, Discord, Slack의 채팅 봇에서도 재생돼요. 방법은
  [메인 README](../../../README.md)에 있어요.
