# Publicar, poner en línea o crear una app

[English](../publishing.md) · [中文](../zh/publishing.md) · [Français](../fr/publishing.md) · [Deutsch](../de/publishing.md) · **Español** · [日本語](../ja/publishing.md) · [한국어](../ko/publishing.md) · [Русский](../ru/publishing.md)

Tres formas de llevar una historia terminada a los lectores. Todas las páginas están en el
[índice](README.md).

- [En campfires.ink](#publish-it-on-campfiresink): un enlace para compartir, sin sitio web
  ni cuenta
- [En tu propio sitio web](#put-it-online)
- [Como app de Android](#make-it-an-android-app)

[El editor](editor.md) también puede guardar una historia como un solo archivo `.html` que
se abre con doble clic.

<a id="publish-it-on-campfiresink"></a>

## Publícala en campfires.ink

Presiona *Publicar* en [el editor](editor.md) y tu historia va incluida. O abre
[campfires.ink/es/publish](https://campfires.ink/es/publish/). Primero te identificas:
escribe tu nombre o un alias, que todos verán, y crea una llave de acceso. Desde entonces
basta con *Usar mi llave de acceso*, y tu nombre ya aparece. Hace falta un sistema y un navegador
recientes.

Luego suelta en la página la carpeta de tu historia, o un `.zip`, un archivo `.twee`, una
página web exportada o nuestra [app de Android](#make-it-an-android-app) de ella; desde el
editor ya está ahí. Lo que la historia dice de sí misma aparece completado. Elige un género y
publica. El
enlace para compartir está listo enseguida, con el título de la historia:
`campfires.ink/stories/the-gate`. Si otra historia ya tiene ese nombre, se agregan unas
letras. No hay cuentas.

Quien abra el enlace puede leer la historia ahí mismo, o descargarla como `.zip` para la app
campfire engine de Android o un bot de chat. Si creaste [una app de
Android](#make-it-an-android-app) de ella y también la publicaste, puede obtener la app ahí.

Con tu clave, la página sabe que la historia es tuya: la pide para actualizarla o quitarla.
Con una llave de acceso la abres con tu huella, tu rostro o el bloqueo de pantalla, en todos
los dispositivos que comparten tus llaves de acceso (por iCloud o tu cuenta de Google, por
ejemplo). La biblioteca guarda la clave cifrada y no puede abrirla. Un archivo de clave es
la misma clave como archivo: guárdalo bien y en privado. ¿Ya tienes uno? Elígelo y presiona
*Crear una llave de acceso*: desde entonces la llave abre esa clave. Al crear tu clave, la
página también te pide una forma de volver por si pierdes esa llave de acceso: guarda su
archivo o agrega un segundo dispositivo. Con uno basta; con los dos es más seguro.

¿Tu otro dispositivo no comparte tus llaves de acceso, como un iPad y un teléfono Android?
Abre la clave en el primero y presiona *Agregar otro dispositivo*: aparecen un código QR y
un enlace que funcionan una sola vez, durante 10 minutos. Abre cualquiera de los dos en el
otro dispositivo y este crea su propia llave de acceso. Una
computadora no tiene que escanear nada: presiona ahí *Usar mi llave de acceso* y el navegador
muestra un código para tu teléfono, con el Bluetooth activado en ambos. Después presiona
*Crear una llave de acceso*. O copia el enlace y envíatelo. Quien lo abra obtiene tu clave:
úsalo solo para tus dispositivos. *Tus llaves de acceso* las muestra todas, y ahí puedes
quitar una, como la de un dispositivo perdido. Eso no basta si el dispositivo tiene
un archivo de clave, o si publicaste desde su editor o abriste en él una historia publicada:
su navegador conserva la clave.

¿Alguien más podría tener tu clave? En *Reemplazar mi clave* obtienes una nueva, que se hace
cargo de tus historias con sus enlaces. La clave anterior, sus archivos y todas las llaves
de acceso menos la que uses para esto dejan de funcionar: guarda el archivo nuevo y vuelve a
agregar tus otros dispositivos. Una copia de la clave no basta para reemplazarla ni para
quitar tus llaves de acceso, así que ningún ladrón puede dejarte fuera: tus llaves de acceso
más antiguas siempre están por encima de una que se agregó solo con el archivo de la clave,
por mucho que tardes en darte cuenta. La página te avisa si hay una así. Si fuiste tú,
presiona *Fui yo*. Si no, quítala y luego reemplaza tu clave. Si pierdes todas tus llaves de
acceso, abre tu clave con su archivo y crea una llave de acceso nueva: podrás publicar de
nuevo enseguida, pero no reemplazar la clave ni quitar las llaves de acceso perdidas. Las
claves de tus apps de Android no cambian.

Una actualización conserva el enlace,
incluso con un título nuevo. La historia también aparece en
[Historias](https://campfires.ink/es/stories/), a menos que marques *No listada*: entonces
solo la encuentra quien tiene el enlace. Una historia cuyo género principal es *Para
adultos* nunca aparece en la lista.

Para cambiar el título, las etiquetas, *No listada* o cualquier otro detalle de cómo se
muestra la historia, abre tu clave en la misma página y
presiona *Editar detalles* junto a la historia. Sus archivos y su enlace quedan igual.

*Versiones anteriores*, junto a una historia, la devuelve a como estaba, quizá tras un error
o si alguien la cambió con tu clave robada. La biblioteca guarda una versión por día durante
7 días, una por semana durante cuatro semanas, una por mes durante un año y una por año
durante tres años: siempre la que estuvo más tiempo en línea. Al menos tres se conservan,
por antiguas que sean. Solo si la biblioteca se llena, las versiones anteriores dejan sitio
a historias nuevas, así que guarda también tu propia copia. Una historia eliminada se puede
recuperar durante 90 días. Para recuperar una versión, o para eliminar definitivamente las
anteriores, necesitas tu llave de acceso.

En *Aceptar donaciones* hay lugar para un enlace (tu perfil en un sitio de donaciones, por
ejemplo) o la dirección de tu billetera, y una etiqueta que dice qué es. La página de la
historia lo muestra en *Apoyar al autor*. Revisa la dirección dos veces: el dinero enviado a
una equivocada no se puede recuperar.
Con *Agregar otra opción*
puedes poner hasta cinco.

<a id="put-it-online"></a>

## Ponla en línea

Descarga el reproductor, `index.html`, desde *Compártela* en
[campfires.ink](https://campfires.ink/es/#share). Muestra tus propias historias y no
contiene nada para juegos comerciales. O créalo desde una copia de este repositorio, con
[Node](https://nodejs.org):

```sh
node scripts/storyonly.js web/player.html CARPETA_DE_LA_HISTORIA > index.html
```

Comprime la carpeta de tu historia como `story.zip` y pon los dos archivos en una misma
carpeta de cualquier hosting. La página se abre con tu historia y no ofrece ninguna otra.
Sin un `story.zip`, pide una historia, como el reproductor completo.

Desde Twine, con [nuestro formato de historia](twine.md), *Build → Publish to File* crea esa
única página. Pon la carpeta `media` de la historia al lado.

<a id="make-it-an-android-app"></a>

## Conviértela en una app de Android

Abre el [creador de apps](https://campfires.ink/es/app/) y suelta ahí la carpeta de tu
historia. Dale a la app un nombre y un ícono, y descárgala. Todo ocurre en tu navegador: la
historia no se sube.

Cuando la app está lista, el creador pregunta si también quieres publicar la historia en la
web. Es opcional. Te da [un enlace](#publish-it-on-campfiresink) donde los lectores pueden
leer la historia u obtener esta app. ¿Ya publicaste historias? Usa ahí su llave de acceso o
su archivo de clave, y la app se suma al enlace de la historia. Después, haz cada
actualización en el creador de apps: las que se hacen desde la página para publicar no
llevan app, y el enlace deja de ofrecerla.

Con una app nueva recibes un archivo de clave. Guárdalo bien y en privado: el creador lo
pide para hacer una actualización, y no hay otra copia. O presiona *Guardarla con mi llave
de acceso*: la llave de acceso que abre tu clave para publicar abre entonces también las
claves de tus apps, hasta 100. Guarda también el archivo, por si pierdes la llave de acceso.
Conserva además el ícono, y no cambies el título de la historia ni el nombre del archivo, o
los lectores empezarán de nuevo después de una actualización.

Para compilar la app desde el código, consulta [campfire engine para
Android](../../../mobile/README.md).
