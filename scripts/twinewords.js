/* The words of the story format for Twine (scripts/twineformat.js) in the site's
   languages: its buttons and menus, and the bar under a story on trial. Those the
   site has are taken from site/words; OWN has the others, in the order of LANGS. */
"use strict";
const fs = require("fs"), path = require("path"), LANGS = ["de", "es", "fr", "ja", "ko", "ru", "zh"];

const OWN = {
  "Message": ["Nachricht", "Mensaje", "Message", "メッセージ", "메시지", "Сообщение", "消息"],
  "Choice, to a passage of another name": ["Antwort, zu einem Abschnitt mit anderem Namen", "Opción, a un pasaje con otro nombre", "Choix, vers un passage d’un autre nom", "選択肢（別の名前のパッセージへ）", "선택지, 이름이 다른 구절로", "Вариант, к параграфу с другим названием", "选项，通往另一个名称的片段"],
  "Picture": ["Bild", "Imagen", "Image", "画像", "사진", "Картинка", "图片"],
  "Voice message": ["Sprachnachricht", "Mensaje de voz", "Message vocal", "ボイスメッセージ", "음성 메시지", "Голосовое сообщение", "语音消息"],
  "Music, once": ["Musik, einmal", "Música, una vez", "Musique, une seule fois", "音楽（1回だけ）", "음악, 한 번만", "Музыка, один раз", "音乐，只放一次"],
  "Asleep, busy, away for a while": ["Schläft, beschäftigt, eine Weile weg", "Durmiendo, ocupado, ausente un rato", "Dort, pas disponible, absent un moment", "睡眠中、取り込み中、しばらく外出中", "자는 중, 바쁨, 잠시 자리 비움", "Спит, работает, ненадолго не в сети", "睡了、忙碌、离开一会儿"],
  "Offline, with no wait": ["Offline, ohne Wartezeit", "Sin conexión, sin espera", "Hors ligne, sans attente", "オフライン（待ち時間なし）", "오프라인, 대기 없음", "Не в сети, без ожидания", "离线，无需等待"],
  "If, or else": ["Wenn, sonst", "Si, y si no", "Si, sinon", "条件（それ以外も）", "조건, 아니면", "Если, иначе", "如果，否则"],
  "If a number is more than": ["Wenn eine Zahl größer ist als", "Si un número es mayor que", "Si un nombre est supérieur à", "数値が次の値より大きければ", "숫자가 다음 값보다 크면", "Если число больше", "如果数字大于"],
  "If words are": ["Wenn ein Text so lautet", "Si un texto es", "Si un texte est", "文字が次と同じなら", "텍스트가 다음과 같으면", "Если текст равен", "如果文字是"],
  "Remember something": ["Etwas merken", "Recordar algo", "Retenir une information", "何かを覚える", "무언가 기억하기", "Запомнить что-то", "记住一件事"],
  "Remember a number": ["Eine Zahl merken", "Recordar un número", "Retenir un nombre", "数値を覚える", "숫자 기억하기", "Запомнить число", "记住一个数字"],
  "Remember words": ["Einen Text merken", "Recordar un texto", "Retenir un texte", "文字を覚える", "텍스트 기억하기", "Запомнить текст", "记住文字"],
  "Add to a number": ["Zu einer Zahl addieren", "Sumar a un número", "Ajouter à un nombre", "数値に足す", "숫자에 더하기", "Прибавить к числу", "给数字加"],
  "Take from a number": ["Von einer Zahl abziehen", "Restar de un número", "Retirer d’un nombre", "数値から引く", "숫자에서 빼기", "Вычесть из числа", "从数字减"],
  "Chats": ["Chats", "Chats", "Discussions", "トーク", "채팅", "Чаты", "聊天"],
  "Open a private chat": ["Privaten Chat öffnen", "Abrir un chat privado", "Ouvrir une discussion privée", "個別トークを開く", "일대일 채팅 열기", "Открыть личный чат", "打开私聊"],
  "Open a group": ["Gruppe öffnen", "Abrir un grupo", "Ouvrir un groupe", "グループを開く", "그룹 열기", "Открыть группу", "打开群聊"],
  "Someone joins the group": ["Jemand kommt in die Gruppe", "Alguien se une al grupo", "Quelqu’un rejoint le groupe", "誰かがグループに参加", "누군가 그룹에 들어옴", "Кто-то входит в группу", "有人加入群聊"],
  "Someone leaves the group": ["Jemand verlässt die Gruppe", "Alguien sale del grupo", "Quelqu’un quitte le groupe", "誰かがグループを退出", "누군가 그룹에서 나감", "Кто-то выходит из группы", "有人离开群聊"],
  "Someone's profile": ["Profil einer Figur", "Perfil de alguien", "Profil de quelqu’un", "誰かのプロフィール", "누군가의 프로필", "Чей-то профиль", "某人的资料"],
  "Style": ["Stil", "Estilo", "Style", "スタイル", "스타일", "Стиль", "样式"],
  "Bold": ["Fett", "Negrita", "Gras", "太字", "굵게", "Жирный", "粗体"],
  "Italics": ["Kursiv", "Cursiva", "Italique", "斜体", "기울임꼴", "Курсив", "斜体"],
  "Strike": ["Durchgestrichen", "Tachado", "Barré", "取り消し線", "취소선", "Зачёркнутый", "删除线"],
  "More": ["Mehr", "Más", "Plus", "その他", "더 보기", "Ещё", "更多"],
  "Comment, not shown to readers": ["Kommentar, für Leser unsichtbar", "Comentario, invisible para el lector", "Commentaire, invisible à la lecture", "コメント（読者には表示されません）", "메모, 독자에게는 보이지 않음", "Комментарий, читатель его не видит", "注释，读者看不到"],
  "Theme (in a passage named StorySettings)": ["Design (in einem Abschnitt namens StorySettings)", "Tema (en un pasaje llamado StorySettings)", "Thème (dans un passage nommé StorySettings)", "テーマ（StorySettingsという名前のパッセージに）", "테마(이름이 StorySettings인 구절에)", "Тема (в параграфе с названием StorySettings)", "主题（写在名为 StorySettings 的片段里）"],
};

// {de: {a label in English: in German, …}, …}, of the labels given
function wordsOf(labels) {
  return Object.fromEntries(LANGS.map((l, i) => {
    const site = JSON.parse(fs.readFileSync(path.join(__dirname, "../site/words", l + ".json"), "utf8"));
    return [l, Object.fromEntries(labels.map((k) => {
      const w = OWN[k] ? OWN[k][i] : site[k];
      if (!w) throw new Error(`no ${l} words for ${k}`);
      return [k, w];
    }))];
  }));
}
module.exports = { wordsOf, OWN };
