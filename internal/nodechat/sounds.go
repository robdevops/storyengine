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
	"005ff9f4eda0": {"The muffled sound of a car driving", "Gedämpfte Fahrgeräusche", "Som abafado de um carro andando", "Приглушённый шум едущей машины", "Sonido amortiguado de un auto en marcha", "Rumore attutito di un'auto in marcia", "Bruit étouffé d'une voiture qui roule", "달리는 차의 먹먹한 소리", "Stłumiony odgłos jadącego samochodu", "走る車のこもった音"},
	"741be07cb7f3": {"The car stops and a door opens", "Das Auto hält, eine Tür geht auf", "O carro para e uma porta se abre", "Машина останавливается, открывается дверь", "El auto se detiene y se abre una puerta", "L'auto si ferma e si apre una portiera", "La voiture s'arrête et une portière s'ouvre", "차가 멈추고 문이 열린다", "Samochód zatrzymuje się i otwierają się drzwi", "車が止まり、ドアが開く"},
	"b57a93986cd3": {"A fence rattles", "Ein Zaun klappert", "Cerca chacoalhando", "Дребезжит забор", "Traqueteo de una valla", "Una recinzione sferraglia", "Cliquetis d'une clôture", "울타리가 덜컹거린다", "Ogrodzenie brzęczy", "フェンスがガシャガシャ鳴る"},
	"4af6b1b58d93": {"Something is taken out of the car", "Etwas wird aus dem Auto geholt", "Algo é tirado do carro", "Что-то достают из машины", "Sacan algo del auto", "Qualcosa viene preso dall'auto", "On sort un objet de la voiture", "차에서 무언가를 꺼낸다", "Ktoś wyjmuje coś z samochodu", "車から何かを取り出す音"},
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
