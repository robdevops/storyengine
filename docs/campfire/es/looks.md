# Aspecto

[English](../looks.md) · [中文](../zh/looks.md) · [Français](../fr/looks.md) · [Deutsch](../de/looks.md) · **Español** · [日本語](../ja/looks.md) · [한국어](../ko/looks.md) · [Русский](../ru/looks.md)

Cómo se puede ver una historia en el [reproductor](player.md), en la web y en la app de
Android: [un tema](#a-skin) para empezar, colores y sonidos propios y, para ir más lejos,
[una hoja de estilos](#a-style-sheet). Todas las páginas están en el [índice](README.md).

<a id="a-skin"></a>

## Un tema

Estos ajustes, en `StorySettings` o como etiquetas al principio de un archivo ink, definen
un aspecto propio para la historia en el [reproductor](player.md). Todos son opcionales:

```
skin: default
skin name: Invernadero
light background: e6ecd9
light mine: 3c6b2f
dark background: 12190f
dark mine: 477d38
bubbles: soft
text font: hand.woff2
message sound: tap.mp3
```

| Ajuste | Qué es |
|---|---|
| `skin` | El tema con el que empieza la historia: `default`, `bubblegum`, `paper`, `wildflower`, `nightgarden`, `neon`, `terminal`, `riot`, `brick`, `orbit`, `walnut`, `umessage`, `whazzup`, `bookface`, `instasham`, `wegossip`, `crapchat`, `telegrim` o `xitter`. Cualquier otro nombre es el predeterminado |
| `lock skin` | `off`: el lector puede elegir otro tema, y una app o página hecha con la historia los incluye todos; sin esto, el tema es siempre el de la historia ([Bloquear el tema](#lock-the-skin)) |
| `mode` | Cómo se ve la historia mientras el *Modo noche* del lector está en *automático*, como al principio. `light` o `dark`: siempre clara u oscura. Sin este ajuste, sigue al dispositivo del lector |
| `skin name` | Lo convierte en el tema propio de la historia, que aparece con este nombre en la lista de temas. Los ajustes de abajo también lo hacen, con el título de la historia si falta este nombre. Es el `skin` con esos cambios |
| `light NOMBRE`, `dark NOMBRE` | Uno de los colores de abajo, para el modo claro u oscuro: `rgb` o `rrggbb`, sin `#`, que empieza una etiqueta en ink |
| `bubbles`, `pictures` | Las esquinas de los mensajes y de las fotos de perfil: `round`, `soft` o `square` |
| `text font`, `title font` | WOFF2, WOFF, TTF u OTF, de hasta 2 MB |
| `message sound`, `sent sound`, `choice sound` | Para un mensaje que llega, uno que se envía y opciones que aparecen: MP3, de hasta 2 MB. Con un `message sound`, el ajuste *Sonidos de mensajes* del lector empieza activado: los mensajes y las notificaciones se oyen. Sin él, ese ajuste no aparece y no suenan |
| `layout` | `log`: una columna de texto en lugar de una lista de chats, sin encabezado y con las opciones debajo. Incluye los mensajes de todos los chats, en orden, así que va bien para una historia con un solo chat |

Los colores: `background` (fondo), `panel`, `text` (texto), `muted` (texto pequeño), `line`
(líneas), `button` (botones), `bubble` y `bubble text` (los mensajes de los demás), `mine` y
`mine text` (los del lector), `accent` y `accent text` (botones, marcas para llamar la
atención), `active` (enlaces, quién está en línea), `wait` y `wait text` (la tarjeta de una
espera).

Las fuentes y los sonidos solo se leen de `media`. Un ajuste que no se puede leer se omite,
con una nota al abrir la historia, y `storyengine check` lo avisa. El lector ve la
historia con este tema, a menos que ella le deje [elegir otro](#lock-the-skin). Las
fotos de las personas están en las [líneas `[profile
…]`](chat-format.md#messages-and-bracket-lines).

<a id="lock-the-skin"></a>

## Bloquear el tema

Una historia mantiene el tema con el que empieza: los ajustes del reproductor no tienen
*Tema*, y no se usa uno que el lector haya elegido antes. Lo mismo vale para los colores
propios de la historia y `skin.css`, porque van encima de `skin`, y para el `mode`, si lo
hay: los ajustes tampoco tienen entonces *Modo noche*. `lock skin: off` deja elegir al
lector. En el editor es *Los lectores pueden elegir el tema (archivos más grandes)*, en *Tema*.

```
skin: neon
lock skin: off
```

Un enlace que termina en `?look=neon` abre igualmente una historia en la web con ese
tema; `lock skin: on` también lo impide.

Una app de Android de una historia, hecha en el sitio o con
[`mobile/build.sh`](../../../mobile/README.md), una página web exportada desde el editor
y una página hecha con
`node scripts/storyonly.js web/player.html CARPETA_DE_LA_HISTORIA` contienen solo el tema
de la historia, lo que reduce la página del reproductor en cerca de una cuarta parte; con
`lock skin: off`, los contienen todos. Si hay varios idiomas, cada archivo debe tener el
mismo `skin`; si no, se quedan todos. Una página publicada con Twine y una de la
biblioteca de historias conservan siempre todos los temas, pero solo muestran el de la
historia.

<a id="a-style-sheet"></a>

## Una hoja de estilos

Un archivo llamado `skin.css`, de hasta 256 KB, en `media` o junto a la historia, le da a la
historia un tema propio con esa hoja de estilos, para que pueda no parecerse en nada a una
app de mensajería. Ningún ajuste lo menciona: si está ahí, se usa (el de `media`, si están
los dos) en todas las historias de la carpeta. [Un ejemplo](../../../testdata/field-notes)
es la hoja de un cuaderno. Va encima de `skin`; si el lector elige otro tema, se muestra sin
ella. Las imágenes y fuentes que usa están en `media`. Sin un `skin.css`, se usa un pasaje
de Twee con la etiqueta `stylesheet`, donde Twine guarda la suya. Sus reglas dentro de
`@media (prefers-color-scheme: dark)` siguen el *Modo noche* del lector y el `mode` de la
historia.

Estas clases son las partes que puede cambiar, y se mantendrán. Las etiquetas y los
atributos también funcionan, pero solo los que aparecen aquí se mantendrán con seguridad:

| Clase | Qué es |
|---|---|
| `.story` | Toda la pantalla |
| `.chats`, `.chat-row` | La lista de chats y uno de ellos |
| `.title`, `.search`, `.buttons` | Sobre la lista: el título de la historia, el campo para buscar y los botones de los chats, la búsqueda y los ajustes |
| `.filters` | Los botones para todos los chats, los no leídos y los grupos, con cuatro chats o más |
| `.people` | Una fila de fotos que abren su chat, con cinco chats o más |
| `.chat`, `.header` | El chat abierto y su línea superior con el nombre |
| `.scroll`, `.messages` | Lo que se desplaza en el chat y la columna de mensajes que contiene |
| `.turn`, `.turn-body` | Mensajes seguidos de una persona, con la foto; y sin ella |
| `.message` | Un mensaje o una línea de la historia: `data-from` es `me`, `other` o `notice`; `data-name`, quién lo envió, y `data-kind`, uno de `say`, `picture`, `video`, `voice`, `location`, `typing`, `status`, `gap` |
| `.name`, `.photo` | El nombre de quien envía y una imagen o un video, en un mensaje. El nombre está en todos los chats, también sobre los mensajes del lector, pero solo se muestra en los grupos, y nunca el del lector |
| `.sent` | Una palabra debajo del último mensaje del lector |
| `.intro` | Una tarjeta que abre un chat: la foto, el nombre y la descripción |
| `.face` | Una foto de perfil, en cualquier parte |
| `.typing` | Los puntos de alguien que está escribiendo |
| `.choices`, `.question` | Lo que está debajo de los mensajes y el encabezado del final |
| `.choice` | Una opción |
| `.answer` | El campo para una respuesta escrita. Si una historia tiene `[ask …]`, déjalo a la vista |
| `.wait` | La tarjeta de una espera |
| `.ending` | Los botones después de un final |
| `.profile`, `.profile-photo`, `.bio` | La página de un perfil, su foto y su texto |

No todos los temas muestran `.search`, `.filters`, `.people`, `.name`, `.sent` e
`.intro`: `display: block` o `flex` muestra uno y `none` lo oculta. Los temas mismos son
hojas de estilos de este tipo, un bloque cada uno en [el
reproductor](../../../web/player.html), y ejemplos para empezar; usan los nombres
propios de la página para las partes.

En una computadora o una tablet, una historia alojada en campfires.ink, como las de su
biblioteca de historias, se muestra en un teléfono. Estas clases son partes de él, para
reglas aparte, y nada más las usa en el reproductor:

| Clase | Qué es |
|---|---|
| `.phone` | El teléfono. `--pt`, `--pr`, `--pb` y `--pl` son cuánto sobresale la carcasa de la pantalla arriba, a la derecha, abajo y a la izquierda; `--case` y `--glass`, las esquinas de la carcasa y de la pantalla, y `--wide` y `--tall`, el tamaño máximo de la pantalla (de 320 a 440 píxeles de ancho) |
| `.phone-case` | Lo que se dibuja de la carcasa, debajo de la pantalla. `::before` y `::after` pueden agregarle algo |
| `.phone-screen` | El borde de la pantalla |
| `.phone-room` | Lo que está detrás del teléfono |

No pueden ocultar ni cubrir la pantalla. En un teléfono solo está la pantalla. El teléfono
empieza como el del `skin` sobre el que va la hoja. Estos temas tienen uno propio:

| Tema | Su teléfono |
|---|---|
| `bubblegum` | Un teléfono rosa con tapa, teclas de gelatina y un dije |
| `paper` | Una hoja de cerámica blanca: el más sencillo |
| `wildflower` | Porcelana pintada con amapolas, acianos y margaritas |
| `nightgarden` | Laca negra con peonías doradas, bajo una luna enorme |
| `neon` | Un reproductor de los ochenta con agarres y correa; de noche, palmeras y una cuadrícula |
| `terminal` | Una terminal de computadora beige: ámbar de día, verde de noche |
| `riot` | Punk: pintura descascarada, cinta, tachas y carteles rotos |
| `brick` | Un teléfono de los noventa con antena, teclas y pantalla de un solo color |
| `orbit` | Una lámina de vidrio sobre una columna de titanio, encima de un planeta |
| `walnut` | Un equipo de sonido de los setenta en nogal, con un dial y dos medidores |

Los otros nueve tienen un teléfono delgado con sus colores delante de una escena
desenfocada. Con uno de estos nueve, una historia con colores u hoja de estilos propios
tiene en su lugar un teléfono oscuro y sencillo:

| Tema | Detrás de su teléfono |
|---|---|
| `default` | Un campamento junto a un lago; de noche arde la fogata |
| `umessage` | Un escritorio ordenado junto a la ventana, con un café helado y una planta grande |
| `whazzup` | Una cocina familiar con té, fruta y dibujos en el refrigerador |
| `bookface` | Una sala con un gato dormido en el sillón |
| `instasham` | Un rincón preparado para las fotos y el desorden de al lado |
| `wegossip` | Una mesa de té con vista a una ciudad china, con sandía |
| `crapchat` | El cuarto de un adolescente, con el logo del tema en peluche |
| `telegrim` | Un escritorio en un ático sobre techos nevados, con aviones de papel |
| `xitter` | Un escritorio de redacción, con el pájaro del tema en peluche |

Los colores están disponibles como `var(--background)`, `var(--bubble-text)` y así, con un
`-` por cada espacio. Sobre un tema que no sea `default`, algunas reglas necesitan
`!important`. Una regla puede ser para las clases de arriba, dentro de `@media` o
`@supports` o fuera de ellos, y `@keyframes` y `@font-face` funcionan; una regla dentro de
otra, no. Un archivo se indica como en `url(stars.png)`: una imagen, o una fuente para
`@font-face`.

Lo demás se omite, con una nota al abrir la historia: `@import`, las direcciones web,
`data:`, `image-set()` y las clases y los id que no están arriba. Cualquiera puede escribir
un archivo de historia, así que su hoja de estilos no puede contactar a otra computadora,
que así sabría del lector, ni cambiar o cubrir lo que no es de la historia: los ajustes siempre
quedan al alcance, en la esquina superior derecha.

<a id="a-theme-file"></a>

## Un archivo de tema

*Exportar tema* en [el editor](https://campfires.ink/es/write/) crea un zip que le da a otra
historia el mismo aspecto, e *Importar tema* lo lee:

- `theme.txt`: los ajustes de [un tema](#a-skin) que tiene la historia, uno por línea,
  `nombre: valor`.
- `skin.css`: su hoja de estilos, si tiene una.
- Las fuentes, los sonidos y las imágenes que mencionan.

Solo el editor lo lee. En una historia hecha sin el editor, copia las líneas de `theme.txt`
en `StorySettings` y los demás archivos en `media`.
