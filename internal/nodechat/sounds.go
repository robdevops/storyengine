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
	"005ff9f4eda0": {"Engine noise and muffled clunking, as if from the back of a moving truck", "Motorengeräusche und dumpfes Poltern, wie hinten in einem fahrenden Lastwagen", "Barulho de motor e batidas abafadas, como na traseira de um caminhão em movimento", "Шум мотора и глухой стук, словно из кузова едущего грузовика", "Ruido de motor y golpes sordos, como desde la caja de un camión en marcha", "Rumore di motore e colpi sordi, come dal retro di un camion in marcia", "Bruit de moteur et chocs sourds, comme à l'arrière d'un camion qui roule", "달리는 트럭 짐칸에서 나는 듯한 엔진 소리와 둔탁하게 덜컹거리는 소리", "Warkot silnika i głuche stukanie, jakby z tyłu jadącej ciężarówki", "走るトラックの荷台にいるような、エンジン音とこもった衝撃音"},
	"741be07cb7f3": {"A car engine idles and clothes rustle. A door opens, letting in an owl and crickets, then feet crunch on gravel", "Ein Automotor läuft im Leerlauf, Kleidung raschelt. Eine Tür geht auf, man hört eine Eule und Grillen, dann knirschende Schritte auf Kies", "Um motor de carro em marcha lenta e um roçar de roupas. Uma porta se abre, ouvem-se uma coruja e grilos, depois passos no cascalho", "Мотор машины работает вхолостую, шуршит одежда. Открывается дверь, слышны сова и сверчки, затем шаги по гравию", "Un auto al ralentí y un roce de ropa. Se abre una puerta, se oyen un búho y grillos, y luego pasos sobre la grava", "Il motore di un'auto al minimo e un fruscio di vestiti. Si apre una portiera, si sentono un gufo e dei grilli, poi passi sulla ghiaia", "Un moteur de voiture au ralenti, un froissement de vêtements. Une portière s'ouvre, on entend une chouette et des grillons, puis des pas sur le gravier", "차 엔진이 공회전하고 옷이 바스락거린다. 문이 열리자 부엉이와 귀뚜라미 소리가 커지고, 자갈 밟는 소리가 난다", "Silnik samochodu pracuje na jałowym biegu, szeleści ubranie. Otwierają się drzwi, słychać sowę i świerszcze, potem kroki na żwirze", "車のアイドリング音と衣ずれの音。ドアが開いてフクロウと虫の声が大きくなり、砂利を踏む足音が続く"},
	"b57a93986cd3": {"Footsteps in the undergrowth. A heavy chain comes off a wire gate, which scrapes open loudly, then footsteps on gravel", "Schritte im Unterholz. Eine schwere Kette wird von einem Drahttor gelöst, das laut scheppernd aufgeht, dann Schritte auf Kies", "Passos no mato. Uma corrente pesada é tirada de um portão de arame, que se abre com estrondo, depois passos no cascalho", "Шаги в подлеске. С сетчатых ворот снимают тяжёлую цепь, они с грохотом открываются, затем шаги по гравию", "Pasos entre la maleza. Quitan una cadena pesada de un portón de alambre, que se abre con estruendo, y luego pasos sobre la grava", "Passi nel sottobosco. Una pesante catena viene tolta da un cancello di rete, che si apre con fracasso, poi passi sulla ghiaia", "Des pas dans les broussailles. On retire une lourde chaîne d'un portail grillagé, qui s'ouvre avec fracas, puis des pas sur le gravier", "덤불을 헤치는 발소리. 철망 문에서 무거운 쇠사슬이 풀리고 문이 요란하게 열린 뒤, 자갈 밟는 소리가 난다", "Kroki w zaroślach. Ktoś zdejmuje ciężki łańcuch z bramy z siatki, która otwiera się z hukiem, potem kroki na żwirze", "茂みを歩く足音。金網の門から重い鎖が外され、門が大きな音を立てて開く。続いて砂利を踏む足音"},
	"4af6b1b58d93": {"Footsteps in the undergrowth. A car door opens, something heavy is moved, the door shuts, then more footsteps", "Schritte im Unterholz. Eine Autotür geht auf, etwas Schweres wird bewegt, die Tür fällt zu, dann wieder Schritte", "Passos no mato. A porta de um carro se abre, algo pesado é movido, a porta se fecha, depois mais passos", "Шаги в подлеске. Открывается дверь машины, передвигают что-то тяжёлое, дверь захлопывается, затем снова шаги", "Pasos entre la maleza. Abren un auto, mueven algo pesado, cierran la puerta y se oyen más pasos", "Passi nel sottobosco. Si apre la portiera di un'auto, viene spostato qualcosa di pesante, la portiera si chiude, poi altri passi", "Des pas dans les broussailles. Une portière s'ouvre, on déplace un objet lourd, la portière claque, puis encore des pas", "덤불을 헤치는 발소리. 차 문이 열리고 무거운 것을 옮기는 소리가 난 뒤 문이 닫히고, 다시 발소리가 이어진다", "Kroki w zaroślach. Otwierają się drzwi samochodu, ktoś przesuwa coś ciężkiego, drzwi się zamykają, potem znowu kroki", "茂みを歩く足音。車のドアが開き、何か重いものを動かす音がして、ドアが閉まる。そしてまた足音"},
	"39c0cfcf129a": {"Radio static and a few beeps, then it gets quieter", "Funkrauschen und ein paar Pieptöne, dann wird es leiser", "Chiado de rádio e alguns bipes, depois fica mais baixo", "Радиопомехи и несколько сигналов, затем становится тише", "Estática de radio y unos pitidos; luego se oye más bajo", "Fruscio radio e qualche bip, poi si fa più piano", "Des parasites radio et quelques bips, puis le son baisse", "무전기 잡음과 삐 소리가 몇 번 나더니 조용해진다", "Szum radiowy i kilka pisków, potem robi się ciszej", "無線の雑音と電子音が何度か鳴り、静かになっていく"},
	"5d9f39e3e60a": {"Heavy latches are undone and a door creaks open. Then a loud, ominous drone, and the sound breaks up for a moment", "Schwere Riegel werden geöffnet, eine Tür geht knarrend auf. Dann ein lautes, unheilvolles Dröhnen, und der Ton setzt kurz aus", "Trincos pesados são abertos e uma porta range. Depois, um zumbido alto e sinistro, e o som falha por um momento", "Отодвигают тяжёлые засовы, со скрипом открывается дверь. Затем громкий зловещий гул, и звук ненадолго прерывается", "Se abren unos cerrojos pesados y una puerta chirría. Luego, un zumbido fuerte y siniestro, y el sonido se corta por un momento", "Si aprono pesanti chiavistelli e una porta cigola. Poi un ronzio forte e sinistro, e l'audio salta per un attimo", "On tire de lourds verrous et une porte s'ouvre en grinçant. Puis un bourdonnement fort et sinistre, et le son se coupe un instant", "묵직한 빗장이 하나씩 풀리고 문이 삐걱거리며 열린다. 이어서 크고 불길한 울림이 들리고 소리가 잠시 끊긴다", "Ktoś odsuwa ciężkie rygle i drzwi otwierają się ze skrzypieniem. Potem głośny, złowieszczy pomruk, a dźwięk na chwilę się rwie", "重い掛け金がいくつも外され、扉がきしみながら開く。続いて不気味な低い音が大きく響き、音声が一瞬途切れる"},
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
