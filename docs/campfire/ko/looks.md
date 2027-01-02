# 꾸미기

[English](../looks.md) · [中文](../zh/looks.md) · [Français](../fr/looks.md) · [Deutsch](../de/looks.md) · [Español](../es/looks.md) · [日本語](../ja/looks.md) · **한국어** · [Русский](../ru/looks.md)

[플레이어](player.md)와 웹, Android 앱에서 이야기가 보이는 모양을 정하는 방법이에요.
[스킨](#a-skin)으로 시작해 색과 소리를 바꾸고, 더 바꾸고 싶으면 [스타일 시트](#a-style-sheet)를
쓰세요. 모든 문서는 [목차](README.md)에서 볼 수 있어요.

<a id="a-skin"></a>

## 스킨

`StorySettings`에 쓰거나 ink 파일 맨 위에 태그로 쓰면 [플레이어](player.md)에서 이야기가 자기만의
모양을 가져요. 모두 선택 사항이에요.

```
skin: default
skin name: 온실
light background: e6ecd9
light mine: 3c6b2f
dark background: 12190f
dark mine: 477d38
bubbles: soft
text font: hand.woff2
message sound: tap.mp3
```

| 설정 | 설명 |
|---|---|
| `skin` | 이야기가 시작할 때의 스킨: `default`, `bubblegum`, `paper`, `wildflower`, `nightgarden`, `neon`, `terminal`, `riot`, `brick`, `orbit`, `walnut`, `umessage`, `whazzup`, `bookface`, `instasham`, `wegossip`, `crapchat`, `telegrim`, `xitter`. 다른 이름을 쓰면 기본 스킨이 나와요 |
| `lock skin` | `off`: 독자가 다른 스킨을 고를 수 있고, 이야기로 만든 앱이나 페이지에 모든 스킨이 들어가요. 쓰지 않으면 둘 다 아니에요([스킨 고정](#lock-the-skin)) |
| `mode` | 독자의 *야간 모드*가 처음처럼 *자동*일 때 이야기가 보이는 모습이에요. `light`나 `dark`: 항상 밝게 또는 어둡게. 이 설정이 없으면 독자의 기기를 따라요 |
| `skin name` | 이야기 전용 스킨으로 만들고, 스킨 목록에 이 이름으로 보여 줘요. 아래 설정을 써도 전용 스킨이 되고, 이 이름이 없으면 이야기 제목을 써요. `skin`에 아래에서 바꾼 것을 더한 모양이에요 |
| `light NAME`, `dark NAME` | 아래 색 중 하나를 밝은 모드나 어두운 모드에 맞게 정해요. `rgb`나 `rrggbb`로 쓰고 `#`은 빼세요. ink에서는 태그의 시작이거든요 |
| `bubbles`, `pictures` | 메시지와 프로필 사진의 모서리: `round`(둥글게), `soft`(부드럽게), `square`(각지게) |
| `text font`, `title font` | WOFF2, WOFF, TTF, OTF. 2MB까지 |
| `message sound`, `sent sound`, `choice sound` | 메시지가 올 때, 보낼 때, 선택지가 나올 때 나는 소리: MP3, 2MB까지. `message sound`가 있으면 독자의 *메시지 소리*가 켜진 채로 시작해서 메시지와 알림에서 소리가 나요. 없으면 이 설정이 나오지 않고 소리도 나지 않아요 |
| `layout` | `log`: 채팅 목록 대신 글을 한 단으로 보여 줘요. 머리글이 없고 선택지는 글 아래에 나와요. 모든 채팅의 메시지가 순서대로 나와서 채팅이 하나인 이야기에 어울려요 |

색 이름은 이래요. `background`(배경), `panel`(패널), `text`(텍스트), `muted`(작은 텍스트), `line`(선),
`button`(버튼), `bubble`과 `bubble text`(받은 메시지), `mine`과 `mine text`(독자의 메시지), `accent`와
`accent text`(버튼과 눈에 띄는 표시), `active`(링크, 온라인 표시), `wait`와 `wait text`(대기 카드).

글꼴과 소리는 `media`에서만 읽어요. 읽을 수 없는 설정은 빼고, 이야기를 열 때와 `storyengine check`에서
알려 줘요. 독자에게는 이 스킨으로 보여요. 독자가 [다른 스킨을 고르게](#lock-the-skin) 할 수도
있어요. 인물의 사진은 [`[profile …]` 줄](chat-format.md#messages-and-bracket-lines)로 정해요.

<a id="lock-the-skin"></a>

## 스킨 고정

이야기는 처음 스킨을 그대로 써요. 플레이어 설정에 *테마*가 없고, 독자가 전에 고른 스킨도 쓰지 않아요.
`skin` 위에 더하는 이야기의 색과 `skin.css`도 마찬가지고, `mode`가 있으면 그것도 고정돼서 설정에
*야간 모드*도 없어요. `lock skin: off`를 쓰면 독자가 스킨을 고를 수 있어요. 편집기에서는 *테마*의
*독자가 테마를 선택할 수 있음 (파일이 커짐)*이에요.

```
skin: neon
lock skin: off
```

`?look=neon`으로 끝나는 링크로는 웹에 올린 이야기를 그 스킨으로 열 수 있어요. `lock skin: on`이면
그것도 막아요.

사이트나 [`mobile/build.sh`](../../../mobile/README.md)로 만든 Android 앱, 편집기에서 내보낸 웹 페이지,
`node scripts/storyonly.js web/player.html STORY_FOLDER`로 만든 페이지에는 그 이야기의 스킨만 들어가요.
그러면 플레이어 페이지가 4분의 1쯤 작아져요. `lock skin: off`면 모든 스킨이 들어가요. 언어가 여러 개면
모든 파일의 `skin`이 같아야 하고, 다르면 모든 스킨이 들어가요. Twine에서 출판한 페이지와 이야기 서재의
페이지에는 언제나 모든 스킨이 들어 있지만 이야기의 스킨만 나와요.

<a id="a-style-sheet"></a>

## 스타일 시트

`skin.css` 파일(256KB까지)을 `media` 안이나 이야기 파일 옆에 두면 이야기 전용 스킨이 돼요. 메신저와
전혀 다른 모양으로도 만들 수 있어요. 설정에 이름을 쓸 필요는 없어요. 파일이 있으면 폴더의 모든 이야기에
적용되고, 둘 다 있으면 `media`의 것을 써요. [공책처럼 꾸민 예시](../../../testdata/field-notes)를
보세요. `skin` 위에 더해지고, 독자가 다른 스킨을 고르면 적용되지 않아요. 여기서 쓰는 사진과 글꼴은
`media`에 넣으세요. `skin.css`가 없으면 Twine이 스타일 시트를 넣어 두는 `stylesheet` 태그의 Twee 구절을
써요. `@media (prefers-color-scheme: dark)` 안의 규칙은 독자의 *야간 모드*와 이야기의 `mode`를 따라요.

아래 클래스는 꾸밀 수 있는 부분이고 앞으로도 바뀌지 않아요. 태그나 속성도 쓸 수 있지만, 여기 있는 것만
그대로 남는다고 보장해요.

| 클래스 | 설명 |
|---|---|
| `.story` | 화면 전체 |
| `.chats`, `.chat-row` | 채팅 목록과 그 안의 채팅 하나 |
| `.title`, `.search`, `.buttons` | 목록 위의 이야기 제목, 검색란, 그리고 채팅·검색·설정 버튼 |
| `.filters` | 전체, 안 읽음, 그룹 버튼. 채팅이 네 개 이상일 때 나와요 |
| `.people` | 누르면 그 사람의 채팅이 열리는 얼굴 줄. 채팅이 다섯 개 이상일 때 나와요 |
| `.chat`, `.header` | 열린 채팅과 이름이 있는 맨 윗줄 |
| `.scroll`, `.messages` | 채팅에서 스크롤되는 부분과 그 안에 메시지가 놓이는 열 |
| `.turn`, `.turn-body` | 한 사람이 이어 보낸 메시지 묶음. 앞은 사진 포함, 뒤는 사진 제외 |
| `.message` | 메시지나 이야기의 줄. `data-from`은 `me`, `other`, `notice` 중 하나이고, `data-name`은 보낸 사람, `data-kind`는 `say`, `picture`, `video`, `voice`, `location`, `typing`, `status`, `gap` 중 하나예요 |
| `.name`, `.photo` | 메시지 안의 보낸 사람 이름, 사진이나 동영상. 이름은 모든 채팅에 있고 독자의 메시지에도 있지만, 그룹에서 다른 사람 것만 보여요 |
| `.sent` | 독자의 마지막 메시지 아래에 붙는 말 |
| `.intro` | 채팅을 시작하는 카드: 얼굴, 이름, 소개 |
| `.face` | 모든 곳의 프로필 사진 |
| `.typing` | 입력 중일 때 나오는 점 |
| `.choices`, `.question` | 메시지 아래 부분과 엔딩의 제목 |
| `.choice` | 선택지 하나 |
| `.answer` | 답을 입력하는 칸. `[ask …]`이 있는 이야기에서는 꼭 보이게 두세요 |
| `.wait` | 대기 카드 |
| `.ending` | 엔딩 뒤의 버튼 |
| `.profile`, `.profile-photo`, `.bio` | 프로필 페이지, 사진, 소개 |

`.search`, `.filters`, `.people`, `.name`, `.sent`,
`.intro`를 보여 주지 않는 스킨도 있어요. `display: block`이나 `flex`로 꺼내고
`none`으로 숨기세요. 기본 제공 스킨도 이런 스타일 시트이고,
[플레이어](../../../web/player.html) 안에 한 덩어리씩 들어 있어서 참고하기 좋아요.
다만 부분의 이름은 페이지 내부의 것을 써요.

컴퓨터나 태블릿에서 campfires.ink의 이야기 서재에 있는 이야기를 열면 휴대폰 안에 나와요. 아래 클래스가
그 휴대폰의 부분이에요. 따로 꾸밀 수 있고, 플레이어의 다른 곳에서는 쓰지 않아요.

| 클래스 | 설명 |
|---|---|
| `.phone` | 휴대폰. `--pt`, `--pr`, `--pb`, `--pl`은 케이스가 화면 밖으로 위, 오른쪽, 아래, 왼쪽에 얼마나 나오는지, `--case`와 `--glass`는 케이스와 화면의 모서리, `--wide`와 `--tall`은 화면의 최대 크기예요(너비 320~440픽셀) |
| `.phone-case` | 화면 아래에 그려지는 케이스. `::before`와 `::after`로 더할 수 있어요 |
| `.phone-screen` | 화면의 가장자리 |
| `.phone-room` | 휴대폰 뒤의 배경 |

이것으로 화면을 숨기거나 가릴 수는 없어요. 실제 휴대폰에서는 화면만 나와요. 휴대폰 모양은 바탕이 되는
`skin`의 것으로 시작해요. 아래 스킨에는 전용 휴대폰이 있어요.

| 스킨 | 휴대폰 |
|---|---|
| `bubblegum` | 젤리 같은 키와 장식이 달린 분홍색 폴더폰 |
| `paper` | 하얀 도자기 한 장. 가장 단순해요 |
| `wildflower` | 양귀비, 수레국화, 데이지를 그린 도자기 |
| `nightgarden` | 커다란 달 아래, 금빛 모란을 그린 검은 옻칠 |
| `neon` | 손잡이와 끈이 달린 80년대 카세트 플레이어. 밤에는 야자수와 격자무늬 |
| `terminal` | 베이지색 컴퓨터 단말기. 낮에는 호박색, 밤에는 초록색 |
| `riot` | 펑크풍: 벗겨진 페인트, 테이프, 징, 찢어진 포스터 |
| `brick` | 안테나와 버튼, 단색 화면이 있는 90년대 휴대폰 |
| `orbit` | 행성 위에 뜬, 티타늄 뼈대의 유리판 |
| `walnut` | 다이얼과 계기판 두 개가 있는 70년대 호두나무 오디오 |

나머지 아홉 가지는 스킨 색의 얇은 휴대폰이고, 뒤에는 흐릿한 풍경이 보여요. 이 아홉 가지에서는 색이나 스타일 시트를 직접
정한 이야기에 대신 평범한 어두운 휴대폰이 나와요.

| 스킨 | 휴대폰 뒤의 풍경 |
|---|---|
| `default` | 호숫가 야영지. 밤에는 모닥불이 타올라요 |
| `umessage` | 창가의 깔끔한 책상, 아이스커피와 커다란 화분 |
| `whazzup` | 차와 과일, 냉장고에 붙은 그림이 있는 가족 주방 |
| `bookface` | 안락의자에서 고양이가 자는 거실 |
| `instasham` | 사진용으로 꾸민 구석과 그 옆의 어질러진 짐 |
| `wegossip` | 중국 도시가 내려다보이는 찻상과 수박 |
| `crapchat` | 스킨 로고 봉제 인형이 있는 십 대의 방 |
| `telegrim` | 눈 덮인 지붕이 보이는 다락방 책상과 종이비행기 |
| `xitter` | 스킨에 나오는 새를 본뜬 봉제 인형이 있는 뉴스룸 책상 |

색은 `var(--background)`, `var(--bubble-text)`처럼 쓰고, 띄어쓰기 대신 `-`를 넣어요. `default`가 아닌
스킨 위에서는 `!important`가 필요한 규칙도 있어요. 규칙은 위 클래스에 쓸 수 있고, `@media`나
`@supports` 안에 넣어도 되고 밖에 써도 돼요. `@keyframes`와 `@font-face`도 돼요. 규칙 안에 규칙을 넣을
수는 없어요. 파일은 `url(stars.png)`처럼 쓰고, 사진이나 `@font-face`의 글꼴이어야 해요.

나머지는 모두 빼고 이야기를 열 때 알려 줘요. `@import`, 웹 주소, `data:`, `image-set()`, 위에 없는
클래스와 id가 그래요. 이야기 파일은 누구나 만들 수 있으니, 스타일 시트가 다른 컴퓨터에 접속해 독자의
정보를 알리거나 이야기 밖의 것을 바꾸고 가리지 못하게 한 거예요. 설정은 항상 오른쪽 위에서 열 수
있어요.

<a id="a-theme-file"></a>

## 테마 파일

[편집기](https://campfires.ink/ko/write/)의 *테마 내보내기*는 다른 이야기를 같은 모양으로 꾸밀 수 있는
zip을 만들고, *테마 가져오기*는 그 파일을 읽어요.

- `theme.txt`: 이야기에 있는 [스킨](#a-skin) 설정. 한 줄에 하나씩 `이름: 값`으로 써요.
- `skin.css`: 스타일 시트가 있으면 들어가요.
- 여기서 쓰는 글꼴, 소리, 사진.

이 파일은 편집기에서만 읽어요. 편집기 없이 만든 이야기라면 `theme.txt`의 줄을 `StorySettings`에 복사하고
나머지 파일은 `media`에 넣으세요.
