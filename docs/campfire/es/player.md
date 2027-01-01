# El reproductor

[English](../player.md) · [中文](../zh/player.md) · [Français](../fr/player.md) · [Deutsch](../de/player.md) · **Español** · [日本語](../ja/player.md) · [한국어](../ko/player.md) · [Русский](../ru/player.md)

[campfires.ink/play](https://campfires.ink/play/) muestra una historia de chat en el
navegador, sin subir los archivos que sueltas ahí. La app de Android es el mismo
reproductor. Esta página explica qué puede hacer un lector en él. Todas las páginas están en
el [índice](README.md).

También abre [algunos juegos de chat comerciales](../games/README.md), desde tu propia
copia.

## Leer una historia de chat

- **Archivos:** una historia es un archivo Twee o ink y su carpeta `media` (imágenes,
  mensajes de voz, música, videos, fuentes). Suelta la carpeta, un `.zip` de ella o los
  archivos mismos. De una carpeta, la multimedia se lee de su carpeta `media` y de las que
  contiene (`Media` también sirve), y `skin.css`, de cualquiera de las dos. Si hay varias
  historias, el reproductor pregunta cuál, y si hay varios idiomas, qué idioma, una vez; una
  página o app hecha con su propia historia usa el del lector, si existe. *Idioma*, en los
  ajustes, lo cambia en cualquier momento, tanto en la historia como en los textos del
  reproductor, y el lector conserva su progreso. Los archivos de traducción y la multimedia
  también se pueden soltar después, sobre la historia abierta.
- **Errores al escribir.** Al soltar una historia, una nota muestra las líneas que quizá
  estén mal escritas, con una sugerencia para cada una, un `[if …]` sin `[end if]` y una
  historia sin ninguna línea que abra un chat. Una página web de Twine o un archivo `.ink`
  no se leen, y la nota dice qué exportar en su lugar. Una página o app hecha con su propia
  historia no les muestra nada de esto a sus lectores.
- **El tiempo es real.** Las esperas siguen con la página cerrada, y al volver a cargarla
  todo continúa en el mismo lugar. No se pueden saltar. Con *Esperas*
  desactivado en los ajustes, ninguna pasa de 5 segundos. `show countdown: on` en la
  historia muestra cuánto falta de una espera, y `show time away: on`, cuánto duró la
  ausencia del lector.
- **Respuestas:** una opción se puede tocar o escribir con palabras propias. En un teclado,
  la tecla A elige la primera, la B la segunda y así, aunque no se muestren letras. Un texto
  que no corresponde a una sola opción no se envía: una línea que solo ve el lector vuelve a
  preguntar.
- **Perfiles:** un toque en una foto, en el encabezado de un chat o junto a un mensaje, abre
  el perfil de esa persona: la foto, el nombre y la descripción que la historia le ha dado
  hasta ahora (`[profile Alice alice.png: …]`); el de un grupo muestra sus miembros. Un
  toque en el nombre del encabezado sigue mostrando las personas y las imágenes del chat.
  Una imagen, de un perfil o enviada, se abre en pantalla completa y se puede ver más de
  cerca: dos dedos, doble toque, la rueda, o `+`, `-` y las flechas. El botón de arriba a la
  izquierda, Escape y el botón Atrás del dispositivo retroceden un paso a la vez.
- **Volver atrás** a un punto de regreso por el que pasó el lector solo se ofrece en un
  final. *Reiniciar la historia*, debajo de la lista de chats, lleva al inicio en cualquier
  momento.
- **Los errores** de una historia, como un enlace a un pasaje que falta, se avisan y no son
  un final. Después de una respuesta, se puede responder otra vez a la pregunta; después de
  una espera, la lectura se detiene ahí, ofrece volver atrás como en un final y lo intenta
  otra vez al cargar la página de nuevo.
- **Los recordatorios** de una pregunta pendiente llegan a los tiempos de la historia, 1 y
  24 horas si no indica otros, como una línea en el chat y como notificación si están
  activadas.
- **La música** pasa con suavidad de una pieza a la siguiente, se pausa mientras la página
  está oculta y empieza con el primer toque si el navegador lo exige. Al volver a cargar la
  página, una pieza que suena una sola vez empieza de nuevo si no había terminado.
- **Los efectos de sonido** (`[sound door.mp3]`) suenan una vez sobre la música, hasta tres
  a la vez, cuando la historia llega a ellos: ninguno suena tarde, al volver a cargar la
  página o después de una ausencia. El que está sonando se pausa mientras la página está
  oculta. *Sonido*, en los ajustes, los desactiva. Un navegador no reproduce ninguno antes
  del primer toque en la página.
- **Los ajustes** se abren con el engranaje que está sobre la lista de chats, o debajo en
  algunos temas: *Sonido* y *Música* (cada uno solo en una historia que los tenga), *Notificaciones*,
  *Sonidos de mensajes*, *Pantalla completa* (solo en la app para teléfonos), *Esperas*,
  *Modo noche*, *Idioma* (solo en una historia con varios) y *Tema* (solo en una historia
  que deje elegirlo).
- **Modo noche** empieza en *automático*: oscuro o claro según el `mode` de la historia
  o, si no, según el dispositivo. *activado* y *desactivado* mantienen todas las historias
  oscuras o claras. Una historia que define un `mode` y no deja elegir el tema no lo ofrece.
- **Un mensaje suena** cuando llega, igual que su notificación, solo en una historia con su
  propio `message sound`, hasta que el lector desactiva *Sonidos de mensajes*. Está
  desactivado mientras lo esté *Sonido*; al activarlo se activa también *Sonido*.
- **Temas:** *Predeterminado*, diez temas nuestros (*Bubblegum*, *Paper*, *Wildflower*,
  *Night garden*, *Neon*, *Terminal*, *Riot*, *Brick*, *Orbit* y *Walnut*), ocho inspirados
  en apps de chat conocidas (*uMessage*, *Whazzup*, *Bookface*, *InstaSham*, *WeGossip*,
  *Crapchat*, *Telegrim* y *Xitter*), cada uno con su propio diseño y su propio dibujo de
  fondo, y el de la historia, si lo crean sus ajustes o un `skin.css` en su carpeta o en
  `media` ([Un tema](looks.md#a-skin)); una historia empieza con el suyo. Una historia
  puede [dejar elegir otro](looks.md#lock-the-skin): entonces *Tema* está en los ajustes, y
  lo que elige el lector se conserva. La [hoja de estilos](looks.md#a-style-sheet) solo
  afecta a los chats y no carga nada de otro sitio; si hay una, el engranaje queda fuera de
  ellos, arriba a la derecha.
- **Si el archivo de la historia cambia** durante la lectura, esta sigue desde el último
  punto que el archivo nuevo aún tiene.
- **No funcionan:** `StoryExtras` y `StoryAfterEnd`, y de ink, [lo que no es
  compatible](chat-format.md#files).

**Los textos del reproductor** usan el mismo idioma que la historia: inglés, alemán,
francés, español (uno para las dos variantes), italiano, portugués, neerlandés, polaco,
sueco, turco, ruso, ucraniano, japonés, coreano y chino; con cualquier otro se usa el
inglés. La pantalla de inicio, los errores al cargar una historia y las notas para su autor
quedan en inglés. También las palabras cortas de las respuestas escritas ("not", "the"): el
reproductor solo conoce las inglesas.

## Notificaciones

Mientras la página está abierta pero oculta (en otra pestaña o con la ventana minimizada),
una línea que la historia envía después de una espera aparece en las notificaciones del
navegador, igual que el recordatorio de una pregunta pendiente. No aparecen las líneas del
lector ni los botones de un final. Con la página a la vista o cerrada tampoco aparece nada,
salvo en los casos de abajo.

- **En la app para teléfonos** ([mobile/README.md](../../../mobile/README.md)) también
  llegan con la app cerrada, en todo tipo de historias y juegos, y están activadas hasta que
  las desactives.
- **Una a la vez.** Después de mostrar una notificación no se muestra ninguna otra, llegue
  lo que llegue, hasta que la página vuelva a estar a la vista. Los recordatorios son la
  excepción: los de una pregunta pendiente, o los que siguen a un final, se muestran a su
  hora, cada uno en lugar del anterior.
- **Con la página a la vista**, una historia de chat notifica un mensaje en un chat que no
  es el abierto, si su globo desaparece sin un clic. La notificación queda hasta que se abre
  ese chat.
- **Un toque** trae la página al frente y, en una historia de chat, abre el chat del
  mensaje.
- El título es quien habla o, si no, el título de la historia; en un grupo es el nombre del
  grupo, y quien habla va antes del texto. El texto es la línea sin sus marcas. No suena en una historia
  de chat sin `message sound`, ni donde *Sonidos de mensajes* esté desactivado en los
  ajustes, como lo está al principio en las historias que no son un chat.
- **Activadas desde el principio**, y se guardan para cada historia. Con el primer toque
  en una historia, el navegador pide permiso. Si se rechaza, o el navegador no tiene
  notificaciones, los ajustes lo dicen y la historia continúa. Se desactivan con
  *Notificaciones* en los ajustes.
- Con el permiso dado, al activarlas se muestra una enseguida, para probar. Si el navegador
  se niega a mostrar una, un aviso da su motivo.
- Un teléfono pausa una página poco después de abrir otra app (Android 14 y posteriores
  pueden hacerlo a los 10 segundos), y una página pausada no notifica nada. En una historia
  de chat, un aviso lo dice cuando el lector vuelve. A la app para teléfonos no le afecta:
  le entrega sus notificaciones al teléfono con anticipación.
- **Con la página cerrada**, en campfires.ink llegan igual, en Chrome para Android y en
  casi todos los navegadores de computadora: el sitio despierta al navegador a la hora
  justa, y no sabe ni qué historia es ni qué dice. Una página alojada en otro lugar no
  muestra ninguna: las esperas siguen corriendo, y las líneas están ahí al abrirla de
  nuevo. El navegador hace más lentos los temporizadores de una pestaña oculta, así que
  alguna puede llegar tarde. No hay botones para responder desde una notificación.
- **Chrome en Android** solo muestra las notificaciones de una página por medio de un
  service worker: en tu propio sitio, pon
  [`sw.js`](../../../web/README.md#notifications-and-no-connection) junto al
  reproductor.

## Como app web

Una app web tiene su propio ícono, se abre sin las barras del navegador y funciona sin
conexión cuando la historia ya está ahí. Se obtiene con *Instalar la app web* en la página
de una historia (no en Firefox para computadora).

- **En Android y en computadoras** es Campfires, una sola app para todas las historias.
  En Android, los enlaces a historias de campfires.ink se abren entonces en ella.
- Los enlaces los puede abrir la app web y también la app Campfires para Android. En la
  app para Android, *Abrir enlaces de campfires.ink*, en la configuración de una
  historia, lo activa o desactiva (desde Android 12).
- **En un iPhone o iPad**, y en Safari en una Mac, cada historia es una app web aparte,
  con su imagen como ícono. En Safari ninguna página puede instalarla: toca *Compartir*
  y luego *Agregar a Inicio* (en una Mac, *Archivo* y luego *Agregar al Dock*). En un
  iPhone o iPad las notificaciones llegan solo ahí, desde iOS 16.4; una página en Safari
  no tiene. Los enlaces se abren siempre en el navegador.
- **Tu avance no se traslada.** Lo que jugaste en el navegador se queda allí, y en la
  app web la historia empieza desde el principio.

## Mi biblioteca

La pantalla de inicio tiene cuatro pestañas:

- *Tú* muestra todas las historias que abriste, la última primero.
- *Top* muestra las historias de campfires.ink a cuyos finales se llega con más
  frecuencia. Los finales tempranos no cuentan. Para eso, el reproductor le dice a la
  biblioteca qué historia era y cuántas decisiones se tomaron, y nada más.
- *Nuevo* muestra las últimas. Sin conexión, las dos lo dicen y ofrecen *Reintentar*;
  tira de la lista hacia abajo para cargarla de nuevo.
- *Importar* abre tus propios archivos, o una historia desde su enlace.

*Mi biblioteca*, debajo de la lista de chats y en el menú de un juego, muestra todas las
historias que abriste, la última primero. Toca una para seguir donde la dejaste. *Abrir…*, en *Importar*,
elige los archivos de otra; también puedes soltarlos en la pantalla.

- Los archivos de cada historia quedan en este navegador, o en la app, hasta que la eliminas
  con la papelera que tiene al lado. Aun así, tu progreso se conserva.
- Un punto naranja marca una historia con mensajes que llegaron mientras otra estaba
  abierta. En la app, solo envía notificaciones la última historia que viste. Las demás no
  envían ninguna y muestran lo nuevo cuando las abres.
- Una historia que lees desde su enlace en campfires.ink también aparece, tanto en el
  navegador como en la app. En el navegador se abre en su enlace y no tiene punto naranja, y
  la papelera solo la quita de la lista.
- Una página o app hecha para una sola historia no tiene biblioteca.

## Límites

- El progreso vive solo en este navegador. Con `file://`, algunos navegadores comparten el
  almacenamiento entre todos los archivos locales, y Safari puede negarse a guardar los
  archivos que sueltas: en ese caso, suéltalos otra vez en cada visita.
- El audio empieza después del primer toque o la primera tecla si el navegador bloquea la
  reproducción automática.
- Con una historia abierta en dos pestañas, la que se abrió última conserva el progreso.
