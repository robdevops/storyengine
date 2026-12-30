# El formato de chat

[English](../chat-format.md) · [中文](../zh/chat-format.md) · [Français](../fr/chat-format.md) · [Deutsch](../de/chat-format.md) · **Español** · [日本語](../ja/chat-format.md) · [한국어](../ko/chat-format.md) · [Русский](../ru/chat-format.md)

Una historia contada como un chat: cada línea es un mensaje, `Alice: texto`, o una línea
entre corchetes para lo demás, una imagen, una espera, un final. Las líneas son las mismas
en Twee, es decir, en Twine, y en [ink](https://www.inklestudios.com/ink/), es decir, en
Inky. Para una primera historia, [esta guía](first-story.md) es más corta.

Todas las páginas están en el [índice](README.md). Cómo se ve una historia está en
[Aspecto](looks.md), y los demás idiomas, en [Traducciones](translations.md).

Una historia Twee es de chat si alguna línea abre un chat: `[chat Alice]` o `[group Vecinos:
Alice, Bob]`. También lo dice el campo estándar para el formato de una historia, `"format":
"campfire"` en su `StoryData`: Twine lo escribe solo en una historia hecha con [nuestro
formato](twine.md), y sin él la historia funciona igual.

```
:: StoryTitle
Paseo nocturno

:: Start
[chat Alice]
[day Día 1, noche]
Alice: ¿Duermes?
[picture gate.png: ¡Mira esto!]
[[Seguro es un erizo]]
[[Ve a ver|Ir]]

:: Seguro es un erizo
Alice: Pero su linterna está encendida.
[Alice está durmiendo 8h]
[ending Una noche tranquila: No pasó nada.]

:: Ir
Alice: No cuelgues.
[[Sigo aquí|Portón]]

:: Portón
[wait 25m]
[group Guardianes del jardín: Alice, Bob]
Bob: ¿Quién dejó abierto el portón?
[ending Tres guardianes]
```

En ink, los ajustes son etiquetas al principio del archivo, y `title` es su título. También
es una historia de chat si una línea abre un chat:

```
# title: Paseo nocturno

[chat Alice]
Alice: ¿Duermes?
* [Seguro es un erizo] -> quiet
* [Ve a ver] -> go

== quiet
Alice: Pero su linterna está encendida.
[ending Una noche tranquila: No pasó nada.]
-> END

== go
Alice: No cuelgues.
* [Sigo aquí] -> gate

== gate
[ending Tres guardianes]
-> END
```

<a id="messages-and-bracket-lines"></a>

## Mensajes y líneas entre corchetes

| Línea | Qué hace |
|---|---|
| `Alice: ¿Duermes?` | Un mensaje. Un nombre es de alguien que habla solo si está en una línea `chat`, `group` o `joined` de la historia, esté donde esté; con cualquier otro, la línea es texto. El espacio después de los dos puntos se puede omitir, y una línea sin nada después, como cuando su variable está vacía, no se envía |
| `You: Tengo la linterna.` | Un mensaje propio del lector: un solo botón con esas palabras. Cuando lo toca, la historia sigue con la próxima línea. `You: Sí^Sí, la llevo aquí.` muestra lo que está antes del `^` y envía lo que está después. También sirve una imagen, `You: [picture me.png]`, o una ubicación, pero no un mensaje de voz ni un video. Si una línea `chat`, `group` o `joined` nombra a alguien llamado You, el mensaje es suyo |
| `[picture gate.png]`, `[picture gate.png: ¡Mira!]` | Una imagen y su texto. La envía quien habló por última vez o, después de un nombre (`Bob: [picture gate.png]`), esa persona; igual en las tres siguientes. |
| `[voice steps.mp3]`, `[voice steps.mp3: Oigo pasos]` | Un mensaje de voz y sus palabras. El reproductor las muestra debajo |
| `[video fox.mp4]` | Un video; puede llevar texto, como una imagen |
| `[location Portón norte]` | Un lugar en el mapa |
| `[chat Alice]` | Lo que sigue va al chat privado con Alice |
| `[group Guardianes del jardín: Alice, Bob]` | Pasa a ese grupo, con esas personas. Luego, `[group Guardianes del jardín]` vuelve a él |
| `[Bob joined]`, `[Bob left]` | Alguien entra al grupo o sale. En un chat privado, esa línea se omite y la revisión lo avisa |
| `[wait 8s]` | Una espera. Desde 30 segundos, en un chat privado, muestra `[Alice no puede responder ahora]`: consulta *El aviso de una espera* |
| `[Alice está durmiendo 8h]` | Un estado tuyo, que se muestra durante la espera: cualquier texto que termine en una duración. En un chat privado, un `[wait …]` ya muestra su aviso automáticamente; en un grupo, escribe `[Alice está ocupada 25m]` |
| `[Alice está desconectada]`, `[Alice está ocupada]` | Un estado sin duración: se muestra, sin espera, en un chat privado o en un grupo |
| `[day Día 2, noche]` | Un nuevo día, que se muestra, y un punto de regreso con ese nombre |
| `[time 21:14]`, `[skip 3h]` | Ajusta el reloj de la historia o lo adelanta, sin espera. Las esperas también lo mueven |
| `[ask pet Ponle nombre al erizo]` | Pide una respuesta escrita, que se guarda en `$pet` (en ink, `pet`) |
| `[music chase.mp3]`, `[music chase.mp3 once]` | Desde aquí suena esta música, una y otra vez; o una sola vez, y luego vuelve la anterior |
| `[music off]` | Sin música desde aquí |
| `[sound door.mp3]` | Un efecto de sonido, que se oye una vez cuando la historia llega aquí, sobre la música, que continúa. No se muestra nada |
| `[profile Alice alice.png: Cuida el jardín.]` | Lo que muestra desde aquí el perfil de una persona o un grupo, en un reproductor con perfiles: la imagen, el texto después de los dos puntos o ambos. Lo que la línea no menciona queda como estaba, así que `[profile Alice night.png]` cambia solo la imagen; `[profile Alice:]` quita el texto. Si Alice ya escribió en la historia, cada una de estas líneas también muestra *[Alice actualizó su perfil]*; antes de eso no dice nada, porque así empieza. En un grupo nunca lo muestra. Un nombre que no es de un grupo y no puede hablar en la historia no tiene perfil: la línea se muestra entonces como un estado |
| `[checkpoint El portón]` | Otro punto al que se puede volver desde un final |
| `[ending En marcha: Nadie se enteró.]` | Un final: su título y, si las hay, su texto de cierre |

- **Las duraciones** son `5s`, `20m`, `3h`, `1h30m`, `1d`, hasta 30 días.
- **El aviso de una espera** nombra a la persona del chat privado; un grupo no muestra
  ninguno, salvo que escribas ahí un estado. Está en el mismo idioma que la historia, según
  el final del nombre de su archivo (`_es`), o en inglés si no lo indica. Un estado que ya
  se mostró desde que esa persona habló por última vez, como `[Alice está desconectada]`,
  ocupa su lugar. En `StorySettings`, `busy: own only` no muestra ninguno, y `busy: every
  delay` muestra uno también en esperas más cortas.
- **La negrita, la cursiva y el tachado** son los de Markdown: `**negrita**` o
  `__negrita__`, `*cursiva*` o `_cursiva_`, `~~tachado~~`. Funcionan en mensajes, textos de
  imágenes, líneas del sistema y el texto de cierre de un final; un botón muestra su texto
  sin las marcas. Las marcas van pegadas a las palabras, al principio de una y al final de
  otra, así que `2*3*4` y `snake_case` quedan como están. Las etiquetas `<b>`, `<i>` y
  `<s>`, todas con su cierre, hacen lo mismo. En ink, una línea no puede empezar con `*` ni
  `~` (consulta [Caracteres que requieren cuidado](#characters-to-take-care-with)): basta
  con poner antes el nombre de quien habla.
- **¿Efecto de sonido o mensaje de voz?** `[sound …]` es una puerta o un trueno que oye el
  lector; una grabación enviada en el chat es `[voice …]`. Los lectores nunca oyen un efecto
  tarde: ni después de una ausencia ni al volver atrás. Un efecto no ocupa tiempo en la
  historia, así que agrega un `[wait 3s]` donde deba terminar antes de seguir. Pueden sonar
  hasta tres a la vez.
- **Las palabras que empiezan una línea** (`picture`, `chat`, `ending`) van en inglés en
  todos los idiomas, en minúsculas. Un estado puede estar en cualquiera: `[se perdió la
  señal 5m]`.
- **Las opciones** son las del formato: los enlaces de Twee, los `*` y `+` de ink. La
  que se elige aparece como mensaje del lector. En Twee, `[[Ir a casa^Ya es tarde, mejor
  me voy.|Casa]]` muestra lo que está antes del `^` y envía lo que está después. Los
  corchetes de una respuesta escrita se convierten en paréntesis.
- **Una sola respuesta también es un botón.** `[[Sigo aquí|Portón]]`, el único enlace
  del pasaje, espera a que el lector lo toque, igual que un solo `* [Sigo aquí] -> gate`
  en ink. Un enlace sin texto propio, `[[Portón]]`, continúa directamente cuando es el
  único, como `-> gate`. Para seguir en el mismo pasaje, con la próxima línea, escribe
  `You: Sigo aquí`.
- **Una opción puede ser una imagen:** `[[picture gate.png|Portón]]` en Twee, `* [picture
  gate.png] -> gate` en ink, o `picture gate.png: Nuestro portón` con texto.
- **Una historia que se acaba sin línea `[ending]`** tiene ahí un final propio solo si no
  hay ninguna línea `[ending]` en toda la historia.
- **Cada día es un punto de regreso**, sin escribir ninguna línea, así que un final de una
  historia de tres días ofrece cada día posterior al primero. El primero no crea ninguno:
  siempre se puede empezar de nuevo. `[checkpoint …]` agrega otros, como antes de la última
  decisión. Justo antes o después de una línea `[day …]`, solo le da otro nombre al punto de
  ese día.
- **Un recuerdo o un viaje en el tiempo:** `[day …]` acepta cualquier texto y `[time …]`
  cualquier hora, incluso una anterior: `[day Hace diez años]` y luego `[time 09:30]`. La
  lista de mensajes del lector sigue el orden en que se cuentan, y lo que guarda `[set …]`
  queda igual.
- **Los recordatorios** siguen a una pregunta sin responder, después de 1 hora y de 24,
  también en un grupo. Nombran a quien habló por última vez, en el mismo idioma que la
  historia: `[Alice espera tu respuesta]`. `reminders` ([Ajustes](#settings)) cambia los
  tiempos o los quita.
- **En Twee, las variables, los enlaces que esperan y más** también funcionan en una
  historia de chat, y una parte de Twee se ignora: consulta [Más sobre Twee](twee.md).

<a id="if-lines-shown-only-sometimes"></a>

## Condiciones: líneas que solo aparecen a veces

En Twee, una historia recuerda con `[set …]`, e `[if …]` muestra líneas, u ofrece opciones,
solo si algo se cumple. Cada una va en su propia línea:

```
:: Piedra
[set has_key]
Alice: Hay una llave debajo.
[[Probar el portón|Portón]]

:: Portón
[if has_key]
Alice: ¡Se abre!
[[Entrar|Jardín]]
[else]
Alice: Está cerrado.
[end if]
[[Ir a casa|Casa]]
```

| Línea | Qué hace |
|---|---|
| `[set has_key]` | Anota que es así |
| `[set trust to 3]`, `[set pet to "Rosa"]` | Guarda un número o un texto; el texto va entre comillas dobles |
| `[set trust + 1]`, `[set trust - 1]` | Le suma a un número o le resta. Un número sin definir empieza en 0 |
| `[if has_key]`, `[if not has_key]` | Lo que sigue se muestra solo si se definió, o solo si no |
| `[if trust > 2]`, `[if pet is "Rosa"]` | Una comparación: `is`, `is not`, `>`, `<`, `>=`, `<=`. Se combinan con `and`, `or` y `not` |
| `[else if trust > 0]` | Qué mostrar si no se cumplió nada de lo anterior y esto sí |
| `[else]` | Qué mostrar si no se cumplió nada de lo anterior |
| `[end if]` | El fin de la condición. Cada `[if …]` necesita uno, en el mismo pasaje |

- **Un nombre** tiene letras, dígitos y `_`, no empieza con un dígito y no lleva espacios:
  `has_key`. La respuesta a `[ask pet …]` se guarda en uno, así que `[if pet is "Rosa"]`
  funciona. Para mostrarlo en un mensaje, pon `$` delante: `Alice: ¡Ven aquí, $pet!`
- **Un `[if …]` puede ir dentro de otro**, con su propio `[end if]`.
- Son los `<<if $has_key>>`, `<<elseif>>`, `<<else>>`, `<<endif>>` y `<<set $has_key to 1>>`
  de SugarCube, que también se pueden usar, incluso dentro de una línea. Los de Harlowe,
  `(if: $has_key)[…]`, no funcionan.
- En ink, usa los propios de ink: `VAR has_key = false` al principio, `~ has_key = true` y
  `{has_key: … - else: … }`.

<a id="settings"></a>

## Ajustes

Son líneas de `StorySettings` o etiquetas al principio de un archivo ink. Aquí también se
define cómo se ve la historia ([Aspecto](looks.md)). Otros, como `kept`, están en [Más sobre
Twee](twee.md). Los últimos tres están desactivados si no dicen `on`:

- `reminders: 1h, 24h`: cuándo llega cada recordatorio de una pregunta que sigue sin
  respuesta: hasta 10 duraciones de un minuto o más, separadas por comas. `reminders: off`
  no envía ninguno. Estos dos tiempos son los de una historia sin esta línea.
- `music: rain.mp3`: música que suena una y otra vez durante toda la historia, hasta que la
  cambie una línea `[music …]`.
- `skip delays: on`: ninguna espera pasa de 5 segundos. El reloj de la historia avanza igual
  toda la duración.
- `show countdown: on`, `show time away: on`: para un reproductor que muestra cuánto falta
  de una espera o cuánto duró la ausencia del lector.

<a id="files"></a>

## Archivos

Una historia es un archivo Twee o ink, que la define completa, también su aspecto, y una
carpeta `media` con sus imágenes, mensajes de voz, música, videos y fuentes. Otro idioma
puede ser un archivo aparte:

```
stories/night-walk/
  night-walk_es.twee      o night-walk_es.json, exportado desde Inky
  night-walk_de.twee
  media/
    gate.png
    gate_de.png           se muestra en la historia en alemán en lugar de gate.png
    steps.mp3
```

- **Las imágenes**, también las de perfil, son archivos PNG o JPEG de hasta 2 MB; **los
  mensajes de voz**, MP3 de hasta 2 MB, igual que **los efectos de sonido**; **la música**,
  MP3 de hasta 20 MB, y **los videos**, MP4. Un archivo que falta, pesa demasiado o es de otro
  tipo se omite: su texto se envía solo, o `[picture]` si no tiene, y una nota, o
  `storyengine check`, dice por qué. Solo se leen los archivos de `media`.
- **Desde Twine**, usa *Build → Export As Twee* (Twine 2.6 o posterior). El archivo empieza
  en el pasaje que Twine marca como inicio, o en `Start` si no hay ninguno marcado. El
  formato de historia elegido en Twine no influye, porque el reproductor muestra la historia
  por sí mismo. Los *Play*, *Test* y *Publish* de Twine entienden las líneas entre corchetes
  cuando le agregas [nuestro formato](twine.md); con cualquier otro, las muestran como
  texto.
- **Desde Inky**, usa *File → Export to JSON*, porque un archivo `.ink` no se puede leer. Un
  archivo `.json` que no es una historia ink exportada se ignora. Funcionan los nudos, las
  puntadas, las opciones, las uniones, las variables, las condiciones, las secuencias, los
  ciclos, las mezclas al azar, `RANDOM` y `SEED_RANDOM`; no funcionan las funciones, los
  túneles, los hilos, las listas ni las funciones externas, y `storyengine check` lo avisa.
  El azar sigue las reglas de ink: una mezcla muestra una vez cada una de sus partes antes
  de repetir alguna, y si se vuelve a cargar una lectura, sigue el mismo camino. Las
  etiquetas de negrita, cursiva y tachado (`<b>`, `<i>`, `<s>`) y los códigos de caracteres
  como `&amp;` en una línea, una opción o una pregunta se muestran como en Twee. Si hay un
  archivo Twee y uno ink con el mismo nombre, se lee el de Twee.

<a id="characters-to-take-care-with"></a>

## Caracteres que requieren cuidado

Los corchetes, los dos puntos y las letras con acento funcionan sin problemas en los dos
editores. En Twine, una línea no puede empezar con `::`, y lo que parece una macro (`<<`) o
un enlace (`[[`) lo es. En ink, algunos caracteres tienen un significado propio; escribe `\`
antes de cada uno para mostrarlo:

| En una línea | Cómo lo lee ink | Escribe |
|---|---|---|
| `#` | el comienzo de una etiqueta, que no se muestra | `\#` |
| `//` | un comentario: corta una dirección web | `\/\/` |
| `\|` | un error, salvo dentro de `{ }` | `\\|` |
| `{`, `}` | código | `\{`, `\}` |
| `->` | un salto a un nudo | `\->` |
| `*`, `+`, `-`, `~` como primer carácter | una opción, una unión, código | `\*`, `\+`, `\-`, `\~` |

Una línea no puede empezar con `==`, `TODO:`, `INCLUDE` ni `VAR`, ni siquiera con `\`; si
antes va el nombre de quien habla, sí puede.

- **Los corchetes de una opción** son los de ink: `* [Ve a ver]` muestra las palabras en el
  botón. `* Ve a ver` también, y no se envía dos veces.
- **La variable de una respuesta** se tiene que declarar: `VAR pet = ""` para `[ask pet
  Ponle nombre al erizo]`.

Un `[ask …]` cuya variable empieza como número, `<<set $age = 0>>` en `StoryInit` o `VAR age
= 0` en ink, guarda como número una respuesta que lo es, así que `$age + 1` suma. En Twee,
cualquier otra respuesta se guarda como texto; en ink, la variable queda como estaba. La
respuesta de un `<<textinput>>` siempre es texto, como en Twine.

## Lo que ven los lectores

El [reproductor](player.md) muestra una lista de chats y los mensajes en globos, con el
reloj de la historia al lado; las imágenes, los videos y los mensajes de voz en el chat; los
perfiles, la música, los efectos de sonido y el aspecto propio de la historia; y, si la
historia lo activa, cuánto falta de una espera y cuánto duró la ausencia del lector.

Durante una lectura, las opciones ya elegidas quedan cerradas. Un final ofrece los puntos de
regreso por los que pasó el lector, y empezar de nuevo.

El mismo archivo funciona en un bot de chat, que omite una parte: el [README
principal](../../../README.md) dice dónde se explica.

## Revisar una historia de chat

El reproductor y el editor marcan las líneas que parecen mal escritas. `storyengine check`
encuentra más. Es parte de [el programa
`storyengine`](../../../README.md#the-storyengine-program):

```
storyengine check -v night-walk
```

Informa lo que no se puede reproducir, los pasajes a los que nada lleva y, con la línea o el
nudo:

- una palabra clave que quizá esté mal escrita (`[pictrue gate.png]`), con una sugerencia, y
  una palabra clave incompleta;
- un `[if …]` sin `[end if]`, y al revés;
- el `(if: …)` de Harlowe, y una historia de mensajes sin ninguna línea que abra un chat;
- una página web de Twine o un archivo `.ink`, y qué exportar en su lugar;
- el nombre de alguien que habla sin nada después de los dos puntos;
- `[Bob joined]` o `[Bob left]` en un chat privado, si aparece en 40 lecturas de la
  historia;
- en Twee, una línea después de un `[ending]`, a la que nunca se llega, o una opción justo
  antes de uno, que nunca se ofrece;
- una duración que no lo es, como en `[wait 20 min]` o en `reminders`;
- un nombre antes de dos puntos que no está en ninguna línea `chat`, `group` o `joined`, si
  se repite, se parece a uno que sí está o lleva después una imagen o algo similar:
  cualquier otro se toma como texto simple;
- una imagen, un mensaje de voz, un video, una música, un efecto de sonido, una fuente o un
  sonido del tema que falta, pesa demasiado o no corresponde a su tipo;
- un valor incorrecto en un ajuste del tema;
- en ink, un `[ask]` cuya variable no está declarada;
- una historia sin ninguna línea `[ending]`, o donde nadie puede hablar;
- un archivo de traducción que ignoró, y por qué, y cuántas líneas de una traducción quedan
  en el primer idioma.
