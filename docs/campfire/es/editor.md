# El editor

[English](../editor.md) · [中文](../zh/editor.md) · [Français](../fr/editor.md) · [Deutsch](../de/editor.md) · **Español** · [日本語](../ja/editor.md) · [한국어](../ko/editor.md) · [Русский](../ru/editor.md)

En [campfires.ink/es/write](https://campfires.ink/es/write/) escribes una historia de chat
en el navegador: un mapa de la historia, un teléfono al lado que muestra lo que escribes al
momento y botones para cada tipo de línea. Se abre con la historia inicial, lista para
cambiarla. Las líneas se explican en [Tu primera historia en diez minutos](first-story.md).
Todas las páginas están en el [índice](README.md).

En tu primera visita, un tutorial interactivo de nueve pasos breves te enseña a abrir un
pasaje, dónde van su nombre y su texto, qué hacen los botones bajo el texto, y luego
*Conectar*, *Vista previa* y *Publicar*. Para verlo de nuevo, elige *Mostrar tutorial
interactivo* en *Ayuda*, en el menú del engranaje. La historia empieza en el pasaje que
lleva la casa: el primero, hasta que elijas otro con *Empezar la historia aquí*.

El tirador de la parte superior de la pantalla del teléfono baja una barra con botones
para hacer pruebas: tira de él hacia abajo o haz clic en él, y empújalo hacia arriba o
haz clic otra vez para cerrarla; en pantallas pequeñas los botones y las variables están
siempre debajo del teléfono. En el primer grupo, el primer botón reinicia el pasaje en
marcha, con las variables como estaban al entrar en él, el segundo reinicia toda la
historia y el marcador muestra el pasaje en el árbol de la historia. En el segundo
grupo, el primero salta las esperas y el siguiente conserva las variables al reiniciar.
Si tiras del tirador más abajo que la barra, aparecen también las variables de la
historia, una por línea, para cambiarlas a mano; si la lista es larga, se desplaza. Si
lo empujas hasta la barra, se ocultan solo ellas; si lo empujas hasta arriba o haces
clic en él, se cierra todo, y el siguiente clic lo abre como estaba. El botón `{x}`
(*Variables*), también muestra y oculta las variables.

El botón de la pantalla, *Modo de escritorio*, llena la página con el fondo y el
teléfono del tema, como se ve una historia publicada en un ordenador, y la historia
sigue en marcha. Se cierra con la × de la esquina, o con Esc tras hacer clic en el
fondo. En pantallas pequeñas no aparece.

En el mapa, los íconos de un pasaje muestran lo que contiene: imágenes, videos, mensajes
de voz, ubicaciones, sonidos, música, esperas y puntos de regreso, las variables que
define (`{x}`) o usa (una bifurcación) y qué personajes hablan. Deja el puntero sobre
uno para leer qué es.

Haz clic en una línea para ver junto al puntero qué dos pasajes une; un clic en un
nombre resalta ese pasaje en el mapa. Con doble clic en la línea, o con Enter, se abren los dos. La papelera junto a los nombres,
o la tecla Supr, elimina la línea y la opción que la crea. El
botón de reproducir de la barra superior muestra la historia desde el inicio; si
lo pulsas otra vez, cierra la vista previa. Un cambio en el pasaje que se reproduce aparece ahí enseguida; un cambio en otro no mueve la vista previa, y se aplica cuando la historia llega a él, o con tu próximo clic en la vista previa si ese pasaje ya se reprodujo.

Una etiqueta roja en un pasaje es una advertencia. *Bucle infinito* señala pasajes que
llevan de uno a otro sin parar, sin opción, pregunta, final ni `[if]` que permita salir.
La vista previa y *Publicar* esperan hasta que se corrija. *Publicar* necesita además un
final al que se llegue desde el inicio.

Los pasajes abiertos se pueden minimizar en una barra debajo del mapa. El botón de su
extremo derecho, *Minimizar todo*, los manda todos ahí; con otro clic vuelven a su
lugar. Cuando hay muchos, la barra solo muestra sus colores: deja el puntero sobre uno
para leer su nombre.

En una historia larga, las dos flechas con círculo de la barra superior recorren su
línea principal: llevan al pasaje siguiente o anterior por el que pasan todos los
caminos hacia el punto más lejano y donde se unen dos o más, o a un punto de regreso.
Parten del pasaje seleccionado o, si no hay ninguno, del centro del mapa.

Las teclas de flecha del teclado llevan al siguiente pasaje en esa dirección, y la barra
espaciadora, al pasaje al que lleva la primera opción. Escape cierra el pasaje en el que
estás. Con la tecla Shift o Control presionada, las flechas mueven el mapa; si no hay
ningún pasaje seleccionado, lo mueven incluso sin ella. Arrastra con el ratón en un espacio vacío del mapa para dibujar un recuadro que selecciona los pasajes que toca, y con Ctrl (⌘) los añade a los ya seleccionados; arrastra con Shift o con el botón central para mover el mapa. En una pantalla táctil, lo mueve el dedo. Un doble clic en un espacio
vacío del mapa lo acerca, y con Shift lo aleja.

Haz doble clic en un pasaje del mapa y se abre en su propia ventana. También funciona con los nombres junto a una línea seleccionada, que son los dos pasajes que une. Con Ctrl
presionada (⌘ en una Mac), se abre en lugar del actual; *Volver*, encima del texto,
regresa entonces al anterior. *Abrir pasajes en ventanas nuevas*, en el menú del
engranaje de arriba a la derecha, lo invierte. En el texto, haz clic con Ctrl
o ⌘ presionada en el nombre al que lleva un enlace, y ese pasaje se abre donde indica
este ajuste; con Alt (⌥) además, al revés. Un clic solo con Alt (⌥) copia el nombre. *Copiar el título*, en el campo del título y en la
barra del mapa, copia el título del pasaje. En ese menú están también
el control *Opacidad* de ventanas y paneles y la ayuda. El idioma está al lado, en el menú de la cuenta. Arrastra el
borde de una ventana junto al mapa para cambiar su ancho; un doble clic le da el máximo, y otro le devuelve el último.
El mapa no se mueve. *Mostrar en el árbol de la historia*, encima del texto, lleva el
mapa hasta el pasaje. *Qué lleva aquí* muestra los pasajes que enlazan con este: haz
clic en uno para ir a él, o en la papelera de al lado para eliminar
su enlace. El marcador de al lado lo muestra en el mapa. En la lista, Intro abre un pasaje y la barra espaciadora lo muestra en el mapa. La barra del mapa tiene ese mismo botón; en su lista, el lápiz abre el pasaje. Su +
crea cerca un pasaje nuevo ya conectado. Con el menú *Punto de regreso*
la historia empieza o termina en el pasaje, o se le añade un punto de regreso. *Conectar* crea un enlace a otro pasaje o cambia el enlace
donde está el cursor: escribe unas letras de un nombre y presiona Tab para completar la
primera coincidencia. O pasa el ratón sobre un pasaje del
mapa y arrastra el punto que aparece debajo hasta el pasaje al que lleva, o haz clic en el punto y luego en ese pasaje. Debajo del texto, *Opción* → *Una respuesta y sigue la próxima
línea* escribe una línea `You:`: un solo botón que no necesita otro pasaje.

El corrector ortográfico del navegador subraya las palabras que no conoce, en el idioma
del relato. También marca nombres y comandos.

| Atajo | En una Mac | Qué hace |
|---|---|---|
| **General** | | |
| Ctrl+O | ⌘O | Abre *Mis historias* |
| Ctrl+C | ⌃C | Abre los personajes; si hay texto seleccionado, lo copia |
| Ctrl+V | ⌘V | Abre las variables |
| Ctrl+M | ⌃M | Abre las imágenes, los sonidos y los videos |
| Ctrl+F | ⌘F | Abre la búsqueda |
| Ctrl+P o Shift+P | ⌘P o ⇧P | Muestra u oculta la vista previa |
| Ctrl+E | ⌘E | Exporta la página web |
| Ctrl | ⌘ | Mantén presionada para invertir la preferencia de “ventanas nuevas” al abrir un pasaje |
| **Mapa** | | |
| Alt+N | ⌃N | Crea un pasaje nuevo |
| Enter | Enter | Abrir el pasaje seleccionado, o los dos pasajes de una línea |
| Alt+↑ o Inicio | ⌘↑ o Inicio | Va al inicio de la historia |
| Alt+↓ o Fin | ⌘↓ o Fin | Va al final más lejano al que se llega desde el pasaje |
| Alt+←, Alt+→ o RePág, AvPág | ⌘←, ⌘→ o RePág, AvPág | Va al punto común o de regreso anterior o siguiente |
| Shift o Ctrl con las flechas | ⇧ o ⌃ con las flechas | Desplazar el lienzo |
| Arrastrar | Arrastrar | Seleccionar los pasajes dentro de un recuadro |
| Shift+arrastrar o arrastrar con el botón central | ⇧ arrastrar o arrastrar con el botón central | Desplazar el lienzo |
| Ctrl+Z | ⌘Z | Deshacer |
| Ctrl+Y o Ctrl+Shift+Z | ⇧⌘Z | Rehacer |
| Ctrl++, Ctrl+- | ⌘+, ⌘- | Acerca o aleja el mapa |
| Ctrl+0 | ⌘0 | Ajusta a la ventana |
| Ctrl+desplazar | ⌘ desplazar | Acercar o alejar |
| Shift+doble clic | ⇧ doble clic | Alejar, en el mapa vacío |
| Ctrl+clic | ⌘ clic | Seleccionar varios pasajes |
| **Pasaje** | | |
| Ctrl+S | ⌘S | Reproduce desde el pasaje |
| Ctrl+L | ⌘L | Une el pasaje con otro |
| Ctrl+R o Ctrl+E | ⌃R o ⌘E | Cambiar entre editar el título y el texto; Enter o Tab en el título lleva al texto |
| Alt+T | ⌃T | Cambiar entre el pasaje y el mapa |
| Ctrl+B, I | ⌘B, I | Pone en negrita o en cursiva las palabras seleccionadas, o la palabra donde está el cursor |
| Ctrl+Shift+X | ⇧⌘X | Las tacha |
| Inicio, Fin | Inicio, Fin | Van al inicio o al fin de la línea, aunque ocupe varias filas |
| Esc | Esc | Cierra el pasaje |
| Tab, Shift+Tab | Tab, ⇧Tab | Va al siguiente pasaje abierto o al anterior |
| Ctrl+arrastrar | ⌘ arrastrar | Mover el pasaje, el panel o la vista previa |
| Ctrl+clic | ⌘ clic | Abrir el pasaje de destino |
| Alt+clic | ⌥ clic | Copiar el destino del enlace |
| Ctrl+Alt+clic | ⌥⌘ clic | Abrir el destino del enlace, con “Abrir pasajes en ventanas nuevas” al revés |

Cada pasaje nuevo toma el siguiente color de la paleta. *Tamaño y color* le da otro. Los
finales siempre son negros, y el negro es solo para ellos.

## Guardar una historia y llevarla a otro lugar

- Tus historias se guardan en tu navegador mientras escribes, y, si iniciaste sesión,
  también en tu cuenta. *Exportar proyecto (zip)*, en el menú, guarda una como archivo,
  con sus imágenes y sonidos; *Importar* la abre en otra computadora.
- *Mis historias* muestra las historias de este navegador y, si iniciaste sesión, las
  demás que publicaste, para seguir en otra computadora o si se borraron los datos del
  navegador. Si publicas otra vez una historia, conserva su enlace. Si publicaste una
  versión más nueva desde otra computadora, se abre esa. Si además este navegador tiene
  cambios sin publicar, tú eliges, y no se pierde nada: la versión de la biblioteca se
  abre junto a la tuya, que queda en *Mis historias*.
- Mientras tengas la sesión iniciada, cada historia de *Mis historias* se guarda también
  en tu cuenta, poco después de cada cambio. Antes, tu navegador la cifra con una clave
  que solo abren tus llaves de acceso: solo tú la lees. La nube junto a una historia
  muestra si tu cuenta la tiene igual que aquí; presiónala para dejar de sincronizar esa
  historia o para volver a hacerlo. En tus otros dispositivos la historia también
  aparece en *Mis historias*. Si la cambiaste en dos dispositivos antes de que se
  sincronizaran, el editor pregunta qué versión conservar, o si las dos. El ícono junto
  al engranaje, arriba a la derecha, muestra dónde está guardada la historia abierta: un
  disquete, solo en este navegador; una nube con una marca, también en tu cuenta.
- Una historia eliminada en un dispositivo se borra de todos, y se puede recuperar
  durante 30 días, en *Eliminadas*, dentro de *Mis historias*. Una cuenta guarda hasta
  100 MB, y cada historia puede tener hasta 25 MB. Al cerrar sesión, el editor pregunta
  si quieres quitar tus historias de ese navegador, y nombra las que faltan en tu
  cuenta.
- Por si hay un accidente, el editor guarda versiones anteriores de cada historia: cuando
  algo cambia, como mucho una vez por hora, aparta la historia como estaba, con sus imágenes
  y sonidos. En *Mis historias*, el reloj con una flecha junto a una historia las muestra.
  Abrir una deja la historia como está ahora; si cambias la anterior, pasa a ser una historia
  aparte. *Recuperar esta versión* la convierte de nuevo en la historia, y la que sustituye
  queda entre las anteriores. Cada una se conserva una semana; después, la última de cada
  día, hasta 200. Están solo en el navegador donde escribiste, y se van al borrar allí la
  historia o al elegir *Eliminar las copias locales* cuando cierras sesión.
- *Importar* abre todo lo que el editor produce: el zip del proyecto, un archivo `.twee`
  (también de Twine o de un editor de texto), una página web exportada (`.html`) y la app de
  Android (`.apk`) de una historia. *Exportar Twee* crea un archivo para Twine, que muestra
  los pasajes donde los dejaste.
- *Exportar página web* crea un solo archivo `.html` con el reproductor, la historia y sus
  imágenes y sonidos. Se abre con doble clic, sin conexión, y funciona en cualquier hosting
  o sitio de juegos. El menú muestra su tamaño. Si hay mucho video, mejor publica la
  historia: una página tiene que cargarse completa antes de que la historia empiece.
- Las imágenes, los sonidos y los videos que la historia no usa solo van en el zip del
  proyecto, con un aviso de su tamaño. La página web, la app y la historia publicada no
  los incluyen. *Eliminar multimedia sin usar*, en el panel de imágenes y sonidos, los
  borra.

## Notas de los lectores de prueba

En *Notas de prueba*, en el menú, invitas a tus lectores de prueba y ves lo que
escribieron. Publica la historia, como *No listada* si quieres, e inicia sesión. Escribe
qué lector o grupo lo usará, presiona *Crear un enlace de prueba* y envíalo: cada lector o
grupo puede tener su propio enlace, hasta 50 por historia.

El enlace abre la historia en el navegador con el *Modo de prueba* activado. Tu lector
toca un mensaje para escribir una nota y no necesita cuenta. La nota te llega con el
nombre del enlace, su pasaje, el mensaje y las variables tal como estaban en ese
momento. Si la escribe sin conexión, se envía después. Tus lectores pueden cambiar o
eliminar sus notas, en la historia o en *Notas*, en los ajustes del reproductor.

Los pasajes con notas se ven marcados en el mapa. *Listo* quita una nota de la lista, y
*Recuperar la última marcada como lista* la trae de vuelta; a los 30 días se elimina.
*Desactivar* termina un enlace y conserva sus notas. Nadie más lee las notas, y
nunca forman parte de la historia publicada.

## Historias Twee simples

También se puede importar una historia Twee sin chats, solo con líneas y enlaces. La
vista previa la muestra igual que el reproductor: sus líneas a la izquierda y tus
respuestas a la derecha. Para publicarla, agrega primero una línea `[chat Alice]`: las
historias publicadas se cuentan en chats.

## Uno al lado del otro

En una ventana ancha puedes tener varios pasajes abiertos a la vez. Se colocan a la
izquierda y a la derecha para que se siga viendo el centro del mapa mientras haya
espacio, y a partir del tercero se hacen más angostos. Arrastra uno hacia los lados por
su nombre o su barra de herramientas: al soltarlo, se acomoda en el sitio más próximo.
Si ahí hay otro pasaje, los dos cambian de lugar. Con Ctrl (⌘) puedes arrastrar un pasaje o un
panel desde cualquier parte, incluso desde el texto. Un contorno muestra dónde va a quedar.

El primero se abre a la izquierda, el siguiente a la derecha y así hacia el centro. La
vista previa en vivo también es una ventana, a la derecha hasta que la muevas.
Arrástrala por el borde superior o inferior del teléfono, o con Ctrl (⌘) desde cualquier parte,
hacia uno u otro borde lateral del mapa; este navegador recuerda cuál.

Arrastra el borde de la vista previa que da al mapa para cambiar su ancho, justo debajo de ella para
cambiar su alto o la esquina para cambiar ambos. El teléfono toma esa forma, y con doble
clic en un borde vuelve el tamaño habitual. Al pellizcarlo con dos dedos cambia de tamaño
y conserva su forma.

Cada ventana es tan alta como su texto, con algo de espacio libre debajo. Si así caben
dos, se ponen una debajo de otra; cuando se acaba el espacio libre, una pasa a un lado.

Un pasaje también cabe debajo de la vista previa: se abre ahí si hay sitio, o
arrástralo hasta ahí y la vista previa se hace más pequeña.

## Paneles

Los cinco botones agrupados aparte en la barra superior abren y cierran *Buscar*,
*Personajes*, *Imágenes y sonidos*, *Variables* y la vista previa. Pueden estar todos
abiertos a la vez: cada uno es tan alto como su contenido, y se acomodan solos a la
derecha, uno debajo de otro y en columnas. Si no caben todos, se cierra el que se abrió
primero. En un teléfono solo hay uno abierto a la vez.

Arrastra un panel por su título, o por el espacio de encima, para ponerlo en otro sitio: debajo de otro, en el lugar
de otro o a cualquiera de los dos lados del mapa. Ahí vuelve a abrirse hasta que cierres
la historia.

En *Personajes* y *Variables*, el botón de la flecha inserta ese elemento en el pasaje
abierto: un personaje en una línea nueva, lista para lo que dice, y una variable como
`$name` donde está el cursor. El botón de al lado copia el nombre.

Los demás paneles, como *Tema*, también aparecen ahí. Cada uno se cierra con su ×. Un
clic en un espacio vacío del mapa también cierra un panel de estos, pero deja como están
los cinco y los pasajes abiertos.

El resultado que señalas con el ratón o las flechas se ilumina en el mapa.
Haz clic en un pasaje que encuentre la búsqueda y el mapa lo muestra, igual que el botón
de al lado; con doble clic se abre. Con el teclado, la barra espaciadora lo muestra e Intro lo abre.

## En un teléfono o una tablet

Toca un pasaje para seleccionarlo y luego arrástralo para moverlo; con doble toque se abre.
También puedes mantener presionado cualquiera y arrastrarlo de una vez; si levantas el dedo
sin arrastrar, se suma a la selección. Un dedo
mueve el mapa y dos lo acercan o alejan. Con el teclado abierto, el pasaje se reduce al
espacio que queda arriba, así que los botones debajo del texto siguen a la vista.
Mientras tanto, la barra inferior del mapa se oculta.

## Tema

*Tema* define los colores, las fuentes y los sonidos, que [un archivo de
tema](looks.md#a-theme-file) lleva a otra historia.

*Información*, en el menú, tiene el título de la historia, su miniatura, sus etiquetas, su idioma y sus
[ajustes](chat-format.md#settings): recordatorios, el estado ocupado y más. Una imagen
llamada `icon`, agregada en *Imágenes y sonidos*, pasa a ser la miniatura.
