# Twine

[English](../twine.md) · [中文](../zh/twine.md) · [Français](../fr/twine.md) · [Deutsch](../de/twine.md) · **Español** · [日本語](../ja/twine.md) · [한국어](../ko/twine.md) · [Русский](../ru/twine.md)

[Twine](https://twinery.org) muestra una historia como un mapa de cuadros. Nuestro formato
de historia hace que muestre una historia de chat y coloree sus líneas. Cómo escribir una
está en [Tu primera historia en diez minutos](first-story.md). Todas las páginas están en el
[índice](README.md).

## Agrega nuestro formato

**Nuestro formato para Twine** colorea las líneas de la historia, tiene botones que las
escriben y hace que el botón *Play* de Twine las reproduzca. Agrégalo una sola vez: *Twine →
Story Formats → Add*, con esta dirección, y luego elige *Use As Default Story Format*:

```
https://campfires.ink/campfire.js
```

Si importaste la historia o ya la habías empezado, elígelo también en *Story → Details*.
Mientras tanto, los botones sobre el pasaje son los de otro formato. Después, *Play* abre la
historia en una pestaña nueva. Twine no tiene sus imágenes ni sus sonidos: suelta la carpeta
`media` de la historia en esa pestaña, una sola vez.

Con cualquier otro formato, las líneas entre corchetes se muestran como texto.

## Qué hace

- **Edición**: colorea las líneas entre corchetes, los nombres de quienes hablan y los
  enlaces, y los botones y menús sobre el pasaje escriben todos los tipos de línea que
  existen: mensajes, opciones, imágenes, sonidos, esperas, condiciones, chats, finales,
  negritas y más. La línea es de quien habló por última vez, y queda seleccionada la parte
  que debes reemplazar.
- **Errores**: una línea que parece mal escrita, un `[if …]` sin `[end if]` y `Me:` en
  lugar de `You:` se ponen en rojo mientras escribes. Cualquier otro texto entre corchetes
  es un mensaje del sistema.
- ***Play* y *Test*** empiezan la historia de cero cada vez, y primero muestran las líneas
  que quizá estén mal escritas. *Test* también desactiva *Esperas*, y *Test From Here*
  empieza en el pasaje abierto. Twine no tiene imágenes ni sonidos de la historia: suelta su
  carpeta `media` en la página o usa *Add pictures and sounds*. El navegador los guarda
  para la próxima prueba.
- **La barra bajo la historia**, en *Play* y *Test*, muestra el nombre del pasaje en
  curso, para que sepas cuál corregir. Sus botones reinician ese pasaje, reinician la
  historia, saltan las esperas y muestran las variables, que ahí mismo se cambian.
- ***Publish to File*** crea una sola página web con la historia, que conserva el progreso
  del lector. Sus imágenes y sonidos se buscan en una carpeta llamada `media` junto a la
  página.
- **Estilo**: la *Stylesheet* de Twine es el `skin.css` de la historia, si no hay un archivo
  con ese nombre. Su *JavaScript* no se ejecuta.

## Saca una historia de Twine

- *Build → Export As Twee* (Twine 2.6 o posterior) crea el archivo `.twee` que aceptan el
  reproductor, el editor, la página para publicar y el creador de apps, junto con la carpeta
  `media` de la historia.
- El archivo empieza en el pasaje que Twine marca como inicio, o en `Start` si no hay
  ninguno marcado.
- Para ese archivo el formato de historia elegido en Twine no influye: el reproductor
  muestra la historia por sí mismo.
- *Build → Publish to File* crea [la página web única](publishing.md#put-it-online).
