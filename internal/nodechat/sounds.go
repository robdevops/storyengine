package nodechat

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/robdevops/storyengine/story"
)

// soundWords are storyengine's own descriptions, in each of spotLangs, of
// sounds without words that a side scene plays, by their ClipKey.
var soundWords = map[string][]string{
	"005ff9f4eda0": {"Muffled engine noise, and the bumps and jostling of a moving vehicle", "Gedämpfte Motorengeräusche und das Rumpeln und Rütteln eines fahrenden Fahrzeugs", "Som abafado de motor e os solavancos de um veículo em movimento", "Приглушённый шум мотора, машину трясёт и подбрасывает на ходу", "Ruido apagado de motor y las sacudidas de un vehículo en marcha", "Rumore attutito di motore e gli scossoni di un veicolo in marcia", "Bruit de moteur étouffé et cahots d'un véhicule qui roule", "먹먹한 엔진 소리와 달리는 차가 덜컹덜컹 흔들리는 소리", "Stłumiony warkot silnika i wstrząsy jadącego pojazdu", "こもったエンジン音と、走る車がガタガタと揺れる音"},
	"741be07cb7f3": {"An engine idles, then stops. Rustling. A vehicle door opens to the sounds of an owl and crickets, then gravel crunches under heavy footsteps", "Ein Motor läuft im Leerlauf und geht aus. Rascheln. Eine Fahrzeugtür geht auf, man hört eine Eule und Grillen, dann knirscht Kies unter schweren Schritten", "Um motor em marcha lenta é desligado. Algo farfalha. A porta de um veículo se abre, ouvem-se uma coruja e grilos, depois passos pesados no cascalho", "Мотор работает вхолостую и глохнет. Шорох. Открывается дверь машины, слышны сова и сверчки, затем гравий хрустит под тяжёлыми шагами", "Un motor al ralentí se apaga. Se oyen roces. Abren un vehículo, suenan un búho y grillos, y luego la grava cruje bajo unos pasos pesados", "Un motore al minimo si spegne. Fruscii. Si apre la portiera di un veicolo, si sentono un gufo e dei grilli, poi la ghiaia scricchiola sotto passi pesanti", "Un moteur tourne au ralenti, puis s'arrête. Des froissements. Une portière s'ouvre, on entend une chouette et des grillons, puis le gravier crisse sous des pas lourds", "공회전하던 엔진이 꺼진다. 바스락거리는 소리. 차 문이 열리자 부엉이와 귀뚜라미 소리가 들리고, 무거운 발걸음에 자갈이 밟힌다", "Silnik pracuje na jałowym biegu, potem gaśnie. Szelest. Otwierają się drzwi pojazdu, słychać sowę i świerszcze, potem żwir chrzęści pod ciężkimi krokami", "アイドリングしていたエンジンが止まる。ごそごそという音。車のドアが開いてフクロウとコオロギの声が聞こえ、重い足音が砂利を踏んでいく"},
	"b57a93986cd3": {"Footsteps in the undergrowth. A heavy chain comes off a gate, which scrapes and rattles loudly, then more footsteps on gravel", "Schritte im Unterholz. Eine schwere Kette wird von einem Tor gelöst, das laut schabt und scheppert, dann weitere Schritte auf Kies", "Passos no mato. Uma corrente pesada é tirada de um portão, que raspa e chacoalha com força, depois mais passos no cascalho", "Шаги в подлеске. С ворот снимают тяжёлую цепь, они громко скребут и дребезжат, затем снова шаги, уже по гравию", "Pasos entre la maleza. Quitan una cadena pesada de un portón, que roza el suelo y traquetea con fuerza, y luego más pasos sobre la grava", "Passi nel sottobosco. Una pesante catena viene tolta da un cancello, che stride e sferraglia forte, poi altri passi sulla ghiaia", "Des pas dans les broussailles. On retire une lourde chaîne d'un portail, qui racle et cliquette bruyamment, puis d'autres pas sur le gravier", "덤불을 헤치는 발소리. 문에서 무거운 쇠사슬이 풀리고 문이 요란하게 긁히며 덜컹거린다. 이어서 자갈 밟는 발소리가 난다", "Kroki w zaroślach. Ktoś zdejmuje ciężki łańcuch z bramy, która głośno szoruje i brzęczy, potem znowu kroki, tym razem na żwirze", "茂みを歩く足音。門から重い鎖が外され、門がこすれてガシャガシャと大きな音を立てる。続いて砂利を踏む足音"},
	"4af6b1b58d93": {"Footsteps in the undergrowth again. A vehicle door opens, something heavy is moved inside, the door shuts, then more footsteps", "Wieder Schritte im Unterholz. Eine Fahrzeugtür geht auf, etwas Schweres wird hineingelegt, die Tür fällt zu, dann weitere Schritte", "Passos no mato outra vez. A porta de um veículo se abre, algo pesado é colocado dentro, a porta se fecha, depois mais passos", "Снова шаги в подлеске. Открывается дверь машины, внутрь кладут что-то тяжёлое, дверь захлопывается, затем опять шаги", "Otra vez pasos entre la maleza. Abren un vehículo, meten algo pesado, cierran la puerta y se oyen más pasos", "Di nuovo passi nel sottobosco. Si apre la portiera di un veicolo, viene caricato qualcosa di pesante, la portiera si chiude, poi altri passi", "Encore des pas dans les broussailles. Une portière s'ouvre, on charge un objet lourd, la portière claque, puis d'autres pas", "다시 덤불을 헤치는 발소리. 차 문이 열리고 무거운 것을 안에 싣는 소리가 난 뒤 문이 닫히고, 발소리가 이어진다", "Znowu kroki w zaroślach. Otwierają się drzwi pojazdu, ktoś wkłada do środka coś ciężkiego, drzwi się zamykają, potem kolejne kroki", "また茂みを歩く足音。車のドアが開き、何か重いものが積み込まれ、ドアが閉まる。そしてまた足音"},
	"39c0cfcf129a": {"Loud radio static and electronic beeping, fading to a light drone", "Lautes Funkrauschen und elektronisches Piepen, das in ein leises Brummen übergeht", "Chiado alto de rádio e bipes eletrônicos, que diminuem até um leve zumbido", "Громкие радиопомехи и электронный писк, стихающие до лёгкого гула", "Fuerte estática de radio y pitidos electrónicos, que se apagan hasta quedar en un leve zumbido", "Forte fruscio radio e bip elettronici, che sfumano in un leggero ronzio", "De forts parasites radio et des bips électroniques, qui s'estompent en un léger bourdonnement", "요란한 무전기 잡음과 전자음이 잦아들며 낮은 울림만 남는다", "Głośny szum radiowy i elektroniczne piski, cichnące do lekkiego buczenia", "激しい無線の雑音と電子音が、次第にかすかな低い音へと静まっていく"},
	"5d9f39e3e60a": {"Heavy latches are undone and a heavy door creaks open. A loud, ominous drone, the sound distorting and cutting in and out", "Schwere Riegel werden geöffnet, eine schwere Tür geht knarrend auf. Ein lautes, unheilvolles Dröhnen, der Ton verzerrt und setzt immer wieder aus", "Trincos pesados são abertos e uma porta pesada range. Um zumbido alto e sinistro, com o som distorcendo e falhando", "Отодвигают тяжёлые засовы, со скрипом открывается тяжёлая дверь. Громкий зловещий гул, звук искажается и то и дело пропадает", "Se abren unos cerrojos pesados y una puerta pesada chirría. Un zumbido fuerte y siniestro, con el sonido que se distorsiona y se entrecorta", "Si aprono pesanti chiavistelli e una porta pesante cigola. Un ronzio forte e sinistro, con l'audio che si distorce e va e viene", "On tire de lourds verrous et une lourde porte s'ouvre en grinçant. Un bourdonnement fort et sinistre, le son sature et se coupe par moments", "묵직한 빗장이 풀리고 무거운 문이 삐걱거리며 열린다. 크고 불길한 울림이 들리고, 소리가 일그러지며 끊겼다 이어졌다 한다", "Ktoś odsuwa ciężkie rygle i ciężkie drzwi otwierają się ze skrzypieniem. Głośny, złowieszczy pomruk, a dźwięk trzeszczy i się rwie", "重い掛け金が外され、重い扉がきしみながら開く。不気味な低い音が大きく響き、音声が割れて途切れ途切れになる"},
}

// The same for a sound soundWords doesn't have, for the tape {0} of {1}
// that a scene plays, and for words quoted.
var (
	anySound   = []string{"A sound", "Ein Geräusch", "Um som", "Звук", "Un sonido", "Un suono", "Un bruit", "소리", "Jakiś dźwięk", "物音"}
	tapeWords  = []string{"Playing tape {0} of {1}", "Band {0} von {1} wird abgespielt", "Reproduzindo a fita {0} de {1}", "Воспроизводится кассета {0} из {1}", "Reproduciendo la cinta {0} de {1}", "Riproduzione del nastro {0} di {1}", "Lecture de la cassette {0} sur {1}", "테이프 재생 중 ({0}/{1})", "Odtwarzanie taśmy {0} z {1}", "テープ{0}/{1}を再生中"}
	quoteWords = []string{"“%s”", "„%s“", "“%s”", "«%s»", "“%s”", "“%s”", "« %s »", "“%s”", "„%s”", "「%s」"}
)

// ClipKey is what Media keeps of the name a sound clip has in the build.
func ClipKey(name string) string {
	h := sha256.Sum256([]byte(name))
	return hex.EncodeToString(h[:6])
}

// ours is l, one text for each of spotLangs, in the reader's language, or
// in English for one not among them.
func (m *machine) ours(l []string) string { return l[max(slices.Index(spotLangs, m.e.o.Lang), 0)] }

// heard posts sound x, which callback n's side scene plays, as the app's
// own message, as nobody in the chat sent it. One with words is a tape,
// posted with its sound: which of the scene's tapes it is, and under
// that the words on it, quoted. Any other is described and not posted, since a
// chat's apps would show it as someone's voice message.
func (m *machine) heard(n *Node, x int) {
	f := m.e.fileOf(&m.e.g.Media[x])
	var rows []string
	for _, s := range f.Said {
		text := strings.Join(strings.Fields(m.text(s.Term)), " ")
		if text == "" {
			continue
		}
		text = fmt.Sprintf(m.ours(quoteWords), text)
		if name := m.text(s.Name); name != "" {
			text = name + ": " + text
		}
		rows = append(rows, "["+text+"]")
	}
	if len(rows) == 0 {
		what, ok := soundWords[m.e.g.Media[x].Clip]
		if !ok {
			what = anySound
		}
		m.own("[" + m.ours(what) + "]")
		return
	}
	at, of := m.tape(n, x)
	head := strings.NewReplacer("{0}", strconv.Itoa(at), "{1}", strconv.Itoa(of)).Replace(m.ours(tapeWords))
	i := m.own("[" + head + "]\n" + strings.Join(rows, "\n"))
	if name := m.e.sound(f.Sound); name != "" {
		if m.r.Audio == nil {
			m.r.Audio, m.r.Clips = map[int]string{}, map[int]story.Clip{}
		}
		m.r.Audio[i] = name
	}
	m.now += ms(clamp(f.Said[len(f.Said)-1].To, 0, 30))
}

// tape is the place of sound x, which callback n plays, among those with
// words that n's scene plays in this chapter, in the order of the states
// they are played in, and how many there are.
func (m *machine) tape(n *Node, x int) (at, of int) {
	first := map[int]string{} // the state each is first played in
	for i := range m.ep.Nodes {
		c := &m.ep.Nodes[i]
		if c.Kind != Callback || c.Flag != n.Flag {
			continue
		}
		for _, j := range c.Shows {
			y := &m.e.g.Media[j]
			if y.Kind != MediaAudio || len(m.e.fileOf(y).Said) == 0 {
				continue
			}
			if s, ok := first[j]; !ok || c.Arg < s {
				first[j] = c.Arg
			}
		}
	}
	at = 1
	for j, s := range first {
		if s < first[x] || s == first[x] && j < x {
			at++
		}
	}
	return at, len(first)
}
