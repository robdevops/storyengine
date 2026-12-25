package nodechat

import (
	"slices"
	"strings"
)

// spotLangs are the languages of spotWords, in its order.
var spotLangs = []string{"en", "de", "pt", "ru", "es", "it", "fr", "ko", "pl", "ja"}

// spotWords are storyengine's own names, in each of spotLangs, for the
// things to look at on a picture that a graph calls by these words. A
// name says what is seen there, not what looking at it tells.
var spotWords = map[string][]string{
	"schatten":   {"Dark doorway", "Dunkle Türöffnung", "Entrada escura", "Тёмный проём", "Entrada oscura", "Ingresso buio", "Entrée sombre", "어두운 문간", "Ciemne wejście", "暗い入り口"},
	"markierung": {"Mark on the map", "Markierung auf der Karte", "Marca no mapa", "Отметка на карте", "Marca en el mapa", "Segno sulla mappa", "Marque sur la carte", "지도의 표시", "Znak na mapie", "地図の印"},
	"namen":      {"Names", "Namen", "Nomes", "Имена", "Nombres", "Nomi", "Noms", "이름", "Nazwiska", "名前"},
	"bunker":     {"Bunker", "Bunker", "Bunker", "Бункер", "Búnker", "Bunker", "Bunker", "벙커", "Bunkier", "地下壕"},
	"username":   {"Sheet of paper", "Blatt Papier", "Folha de papel", "Лист бумаги", "Hoja de papel", "Foglio di carta", "Feuille de papier", "종이", "Kartka papieru", "紙"},
	"weg":        {"Path", "Weg", "Caminho", "Дорога", "Camino", "Strada", "Chemin", "길", "Droga", "道"},
	"wald":       {"Forest", "Wald", "Floresta", "Лес", "Bosque", "Bosco", "Forêt", "숲", "Las", "森"},
	"haus":       {"House", "Haus", "Casa", "Дом", "Casa", "Casa", "Maison", "집", "Dom", "家"},
	"feder":      {"Feather", "Feder", "Pena", "Перо", "Pluma", "Piuma", "Plume", "깃털", "Pióro", "羽根"},
	"map":        {"Map", "Karte", "Mapa", "Карта", "Mapa", "Mappa", "Carte", "지도", "Mapa", "地図"},
	"kalender":   {"Calendar", "Kalender", "Calendário", "Календарь", "Calendario", "Calendario", "Calendrier", "달력", "Kalendarz", "カレンダー"},
	"reven":      {"Big letters", "Große Buchstaben", "Letras grandes", "Большие буквы", "Letras grandes", "Grandi lettere", "Grandes lettres", "큰 글자", "Duże litery", "大きな文字"},
	"seil":       {"Rope", "Seil", "Corda", "Верёвка", "Cuerda", "Corda", "Corde", "밧줄", "Lina", "ロープ"},
	"klebeband":  {"Duct tape", "Klebeband", "Fita adesiva", "Скотч", "Cinta adhesiva", "Nastro adesivo", "Ruban adhésif", "테이프", "Taśma klejąca", "粘着テープ"},
	"dosen":      {"Cans", "Dosen", "Latas", "Банки", "Latas", "Lattine", "Boîtes de conserve", "깡통", "Puszki", "空き缶"},
	"kerzen":     {"Candle", "Kerze", "Vela", "Свеча", "Vela", "Candela", "Bougie", "양초", "Świeca", "ろうそく"},
	"barrel":     {"Barrel", "Fass", "Barril", "Бочка", "Barril", "Barile", "Baril", "드럼통", "Beczka", "ドラム缶"},
	"sticker":    {"Warning label", "Warnaufkleber", "Adesivo de alerta", "Предупреждающий знак", "Etiqueta de advertencia", "Etichetta di pericolo", "Étiquette de danger", "경고 스티커", "Naklejka ostrzegawcza", "警告シール"},
	"text":       {"Faded writing", "Verblasste Schrift", "Texto apagado", "Стёртая надпись", "Texto borroso", "Scritta sbiadita", "Inscription effacée", "희미한 글씨", "Wyblakły napis", "かすれた文字"},
	"revenge":    {"Sign", "Schild", "Cartaz", "Плакат", "Cartel", "Cartello", "Pancarte", "팻말", "Napis", "張り紙"},
	"bill":       {"Invoice", "Rechnung", "Fatura", "Счёт", "Factura", "Fattura", "Facture", "청구서", "Faktura", "請求書"},
	"decke":      {"Blanket", "Decke", "Cobertor", "Одеяло", "Manta", "Coperta", "Couverture", "담요", "Koc", "毛布"},
	"news":       {"News", "Nachrichten", "Notícia", "Новости", "Noticia", "Notizia", "Actualités", "뉴스", "Wiadomości", "ニュース"},
	"stable":     {"Barn", "Scheune", "Celeiro", "Сарай", "Granero", "Fienile", "Grange", "헛간", "Stodoła", "納屋"},
	"room":       {"Wall of photos", "Fotowand", "Parede com fotos", "Стена с фото", "Pared con fotos", "Parete con le foto", "Mur de photos", "사진이 붙은 벽", "Ściana ze zdjęciami", "写真だらけの壁"},
	"foto":       {"Photo", "Foto", "Foto", "Фото", "Foto", "Foto", "Photo", "사진", "Zdjęcie", "写真"},
	"rabe":       {"Raven", "Rabe", "Corvo", "Ворон", "Cuervo", "Corvo", "Corbeau", "까마귀", "Kruk", "カラス"},
}

// spotName is what a thing to look at is called that the graph calls word:
// a character of that name as the story calls them now, else what
// spotWords has for it; "" for neither.
func (m *machine) spotName(word string) string {
	if word == "" {
		return ""
	}
	for i, p := range m.e.g.People {
		if strings.EqualFold(p.Ref, word) {
			return m.name(i)
		}
	}
	l, at := spotWords[strings.ToLower(word)], slices.Index(spotLangs, m.e.o.Lang)
	if at < 0 || at >= len(l) {
		return ""
	}
	return l[at]
}

// locationHeads are storyengine's own heading over a place's name, in
// each of spotLangs, with the language's own colon.
var locationHeads = []string{"Location:", "Ort:", "Local:", "Место:", "Lugar:", "Luogo:", "Lieu\u00a0:", "장소:", "Miejsce:", "場所："}

// locationHead is the heading in lang, in bold; in English for any other.
func locationHead(lang string) string {
	return "**" + locationHeads[max(slices.Index(spotLangs, lang), 0)] + "**"
}
