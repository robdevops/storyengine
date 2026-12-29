# Tu primera historia en diez minutos

[English](../first-story.md) · [中文](../zh/first-story.md) · [Français](../fr/first-story.md) · [Deutsch](../de/first-story.md) · **Español** · [日本語](../ja/first-story.md) · [한국어](../ko/first-story.md) · [Русский](../ru/first-story.md)

Una historia de chat es una lista de mensajes, escrita como un guion: `Alice: ¿Estás en
casa?`. Solo necesitas un navegador web, sin instalar nada. Todas las páginas están en el
[índice](README.md).

Conviene empezar en [el editor](https://campfires.ink/es/write/), sin nada que descargar: un
mapa de la historia, un teléfono al lado que muestra lo que escribes al momento y botones
para cada tipo de línea. Se abre con la historia inicial, lista para cambiarla. Salta a
[Publícala](publishing.md) cuando la tuya esté terminada, o sigue leyendo: las líneas son
iguales en todas partes. Lo demás que hace está en [El editor](editor.md).

Todas las líneas y ajustes están en [El formato de chat](chat-format.md). En el repositorio
hay un ejemplo más largo y terminado: [en Twee](../../../testdata/between-floors), con sus
imágenes, sonidos, tema y una versión en alemán, y [en
ink](../../../testdata/between-floors-ink).

## 1. Obtén la historia inicial

Descarga la [historia inicial](https://campfires.ink/starter/story.zip) y descomprímela. Es
una carpeta, `starter`, con una historia corta en inglés: una imagen, opciones, una
condición, una espera y tres finales.

Abre [el reproductor](https://campfires.ink/play/) y suelta ahí la carpeta `starter`. La
historia empieza. Se queda en tu computadora: el reproductor no sube nada. (Las dos cosas
también están en este repositorio: `starter` y `web/player.html`.)

## 2. Cámbiala

Elige una opción:

- **Twine**, que muestra la historia como un mapa. Abre [twinery.org](https://twinery.org) y
  elige *Use in your browser*, luego *Library → Import* y `base-camp_en.twee`. Haz doble
  clic en un cuadro para editarlo. Agrega también nuestro formato de historia, como se
  explica abajo.
- **Un editor de texto**, como el Bloc de notas: abre `base-camp_en.twee`.
- **[Inky](https://www.inklestudios.com/ink/)**, si conoces ink: abre `base-camp.ink`.
  Consulta [En ink](#in-ink).

**Nuestro formato para Twine** colorea las líneas de la historia, tiene botones que las
escriben y hace que el botón *Play* de Twine las reproduzca. Agrégalo una sola vez: *Twine →
Story Formats → Add*, con esta dirección, y luego elige *Use As Default Story Format*:

```
https://campfires.ink/campfire.js
```

Si importaste la historia o ya la habías empezado, elígelo también en *Story → Details*.
Mientras tanto, los botones sobre el pasaje son los de otro formato. Después, *Play* abre la
historia en una pestaña nueva. Twine no tiene sus imágenes ni sus sonidos: suelta la carpeta
`media` de la historia en esa pestaña, una sola vez. [Más sobre esto](twine.md).

Cada cuadro del mapa, un pasaje, contiene líneas como estas:

```
[chat Alice]
Alice: Hey, are you awake?
Alice: [picture base-camp.png: Uh... count the tents.]
[[There are four]]
[[I'll find my torch|Torch]]
```

- `Alice: …` es un mensaje de Alice. Los mensajes del lector son las opciones que toca.
- Una línea entre corchetes **simples** hace algo: abre un chat, muestra una imagen, espera,
  termina la historia.
- Una línea entre corchetes **dobles** es una opción. `[[There are four]]` lleva al pasaje
  con ese nombre; `[[I'll find my torch|Torch]]` lleva a `Torch`. En Twine, una opción nueva
  crea su pasaje sola. Una opción con texto propio es un botón aunque sea la única; un
  `[[Torch]]` solo pasa directamente a `Torch`.

La primera línea de una historia es `[chat Alice]` o, para un grupo, `[group Vecinos: Alice,
Bob]`.

## 3. Haz que recuerde: condiciones

En la historia inicial, el camino hasta la cuarta carpa cambia según lo que el lector hizo
antes:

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

`[set has_torch]` recuerda; el nombre lo eliges tú, sin espacios. Cada una de estas líneas
va sola, y cada `[if …]` termina con `[end if]`. Adentro también puede haber mensajes. Para
contar, usa `[set trust + 1]` e `[if trust > 2]`. El resto está en [Condiciones: líneas que
solo aparecen a veces](chat-format.md#if-lines-shown-only-sometimes).

## 4. Pruébala

En Twine, basta con *Play* mientras escribes. Para sacar la historia de ahí, usa *Build →
Export As Twee* y pon el archivo en la carpeta `starter` en lugar de `base-camp_en.twee`. En
un editor de texto solo tienes que guardar.

Suelta otra vez la carpeta en [el reproductor](https://campfires.ink/play/). Si una línea
parece mal escrita, te avisa: *¿Quisiste decir [picture …]?* Desactiva *Esperas* en sus
ajustes para probar sin ellas.

Eso es todo. El resto de esta página es para cuando quieras más.

## Más líneas

| Línea | Para qué sirve |
|---|---|
| `[group Vecinos: Alice, Bob]` | Un chat de grupo |
| `[chat Alice]` | De vuelta a uno privado |
| `[wait 25m]` | Una espera: `10s`, `25m`, `3h` |
| `[Alice está durmiendo 8h]` | Una espera con un estado en tus propias palabras |
| `[Bob está desconectado]` | Un estado sin espera |
| `[se perdió la señal]` | Un mensaje del sistema: lo que quieras, entre corchetes |
| `**negrita**`, `*cursiva*` o `_cursiva_`, `~~tachado~~` | Texto con estilo, en cualquier parte de un mensaje (Markdown). En ink, una línea no puede empezar con `*` ni `~`: pon antes un nombre, `Alice:` |
| `// Alice ya lo sabe` | Una nota para ti, que nunca se muestra |
| `[voice hum.mp3]`, `[video cat.mp4]`, `[location El portón]` | Otros mensajes |
| `[ask name ¿Cómo te llamas?]` | Una respuesta escrita, que luego se muestra con `$name` en Twine y `{name}` en ink (ahí, declárala antes: `VAR name = ""`) |
| `[[picture gate.png: Este portón\|casa]]`, en ink `* [picture gate.png: Este portón] -> casa` | Una opción que es una imagen |
| `[day Día 2]` | Un nuevo día |
| `[profile Alice alice.png: Cuida el jardín.]` | La imagen de Alice y lo que dice su perfil, desde ese momento (en el navegador). Si Alice ya escribió, el chat también dice «Alice actualizó su perfil». Un grupo también puede tener perfil |
| `[checkpoint El portón]` | Un punto al que se puede volver desde un final |

- **Ocupado.** En un chat privado, un `[wait …]` de 30 segundos o más muestra
  automáticamente `[Alice no puede responder ahora]`. Escribe `[Alice está ocupada]`
  solo para un estado sin espera o, con una duración (`[Alice está ocupada 25m]`), en un
  grupo.
- **Los días son puntos de regreso.** Después de un final, el lector puede volver a cada día
  menos el primero. Agrega un `[checkpoint …]` para otro lugar, como justo antes de la
  última decisión.
- **Recordatorios.** Si una pregunta queda sin responder, aparece `[Alice espera tu
  respuesta]` después de 1 hora y de 24. `reminders: 25m, 6h` en los ajustes cambia los
  tiempos, y `reminders: off` los quita.

Los ajustes van en un pasaje llamado `StorySettings`, uno por línea; en ink, cada uno es una
etiqueta al principio, como `# reminders: off`.

<a id="in-ink"></a>

## En ink

La historia inicial otra vez, un poco más corta, como la escribirías en Inky.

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

La condición es la propia de ink. Usa *File → Export to JSON* y suelta el archivo `.json`,
no el `.ink`.

## Agrega imágenes y sonidos

Una historia es un archivo Twee o ink y su multimedia. Termina el nombre del archivo con el
idioma de la historia: `gate_es.twee`, `gate_es.json`. Dale una carpeta, con las imágenes,
los sonidos, la música, los videos, las fuentes y la hoja de estilos en otra llamada
`media`:

```
gate/
  gate_es.twee
  media/
    gate.png
    hum.mp3
```

- Las imágenes son PNG o JPEG y los mensajes de voz MP3, de hasta 2 MB cada uno. Los videos
  son MP4.
- **La música** suena solo en el navegador. `music: rain.mp3` en los ajustes se repite
  durante toda la historia. `[music chase.mp3]` la cambia desde esa línea, `[music chase.mp3
  once]` toca una pieza una vez y `[music off]` la detiene. MP3, de hasta 20 MB cada una.
- **Los efectos de sonido**, también solo en el navegador: `[sound door.mp3]` suena una vez,
  sobre la música, y no muestra nada. MP3, de hasta 2 MB cada uno.
- Usa solo lo que hiciste tú o tienes permiso de usar.

## Elige un aspecto

En el navegador, la historia puede empezar con uno de los [temas](looks.md#a-skin) del
reproductor y tener sus propios colores, formas, fuentes y sonidos. Estos también son
ajustes:

```
skin: whazzup
skin name: Atardecer
light background: f3e9f0
dark background: 1a1118
dark mine: 8d4a7e
```

`mode: time` hace que la historia sea clara de día y oscura de noche, según su propio reloj
(`[time 23:40]`); `mode: dark` la deja oscura. Con `lock skin: on`, el lector no puede
cambiar el tema, y una app hecha con la historia no incluye ningún otro.

Para una historia que no debe parecerse en nada a una app de mensajería, están `layout: log`
y una hoja de estilos propia: llámala `skin.css`, ponla en `media` o junto a la historia, y
se usa. También puede vestir el teléfono que rodea a una historia publicada. [Este
ejemplo](../../../testdata/field-notes) es un cuaderno. Todo está en [Aspecto](looks.md).

## Revísala

- **Revísala:** el reproductor dice qué líneas parecen mal escritas. `storyengine check -v
  gate` también muestra los archivos que faltan y los pasajes a los que nadie puede llegar;
  es parte de [el programa `storyengine`](../../../README.md#the-storyengine-program).
- **Sin las esperas:** desactiva *Esperas* en los ajustes del reproductor. `skip delays: on`
  en los ajustes de la historia lo hace para todos: quítalo cuando termines.

## Lo que sigue

- [Tradúcela](translations.md)
- [Publícala](publishing.md): en campfires.ink, sin sitio web ni cuenta, en tu propio sitio
  web o como app de Android
- También funciona en un bot de chat, en Signal, Telegram, Discord o Slack: el [README
  principal](../../../README.md) explica cómo.
