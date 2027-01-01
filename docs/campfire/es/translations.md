# Traducciones

[English](../translations.md) · [中文](../zh/translations.md) · [Français](../fr/translations.md) · [Deutsch](../de/translations.md) · **Español** · [日本語](../ja/translations.md) · [한국어](../ko/translations.md) · [Русский](../ru/translations.md)

Una historia puede estar en varios idiomas. Los lectores la reciben en el suyo, si existe, y
pueden cambiarlo en *Idioma*, en los ajustes, sin perder su progreso. Todas las páginas
están en el [índice](README.md).

Hay dos formas, tanto en Twee como en ink:

- **Un archivo de historia por idioma:** escribe toda la historia otra vez como
  `gate_de.twee`, en la misma carpeta.
- **Un archivo de traducción** junto al archivo de la historia, solo con las líneas
  traducidas.

Una imagen con palabras puede tener una copia para un idioma, `gate_de.png`, que se muestra
en lugar de `gate.png`. También un mensaje de voz, un video o una música: `steps_de.mp3`.

Si tu historia ya está publicada como página web, ponle al archivo del idioma nuevo el mismo
título que al primero: de él depende el progreso del lector. El creador de apps se encarga
de esto solo.

## Un archivo de historia por idioma

Nombra cada archivo según su idioma: `night-walk_en.twee` y `night-walk_de.twee`, o
`night-walk.de.twee`, con el código después del último `_` o `.`. Ponles a todos el mismo
título. Los códigos son `en`, `de`, `fr`, `es`, `it`, `pt`, `nl`, `pl`, `sv`, `tr`, `ru`,
`uk`, `ja`, `ko`, `zh` (o `cn`) y `es-419` para el español latinoamericano. La historia
aparece una sola vez en la lista.

<a id="a-translation-file"></a>

## Un archivo de traducción

Su nombre es el nombre completo del archivo de la historia más el idioma:
`night-walk_en.twee.fix.fr.json`. En este ejemplo, una historia en inglés se traduce al
francés:

```json
{"lang": "fr", "kind": "translation", "fixes": [
  {"id": "T:Start#2", "en": "…", "text": "Alice: Tu dors ?"},
  {"id": "T:Start#4", "en": "…", "text": "[[Un hérisson, sûrement|Some hedgehog, surely]]"}
]}
```

- **`lang`** es el idioma de la traducción, y **`kind`** siempre es `translation`: para
  corregir una línea, cambia la historia misma.
- **`id`** dice qué línea es. `T:Start#2` es la tercera línea del pasaje `Start`: las líneas
  se cuentan desde 0, sin las vacías ni los comentarios `//`. En ink es el tercer texto de
  ese nudo, contando también los de sus opciones y etiquetas, y `T:#N` es uno del texto
  anterior al primer nudo.
- **`en`** es la huella de la línea original, en el idioma que sea, para que una línea que
  cambies después no aparezca con su traducción anterior. Al principio puede quedar vacío
  (`""`), y [el programa `storyengine`](../../../README.md#the-storyengine-program) los
  completa todos:

  ```
  storyengine fixstamp night-walk_en.twee night-walk_en.twee.fix.fr.json
  ```

- **`text`** es la línea traducida. Una opción conserva su pasaje: `[[Un hérisson,
  sûrement|Some hedgehog, surely]]`.
- **`base`**, junto a `lang`, es para una variante de un idioma que la historia ya tiene:
  con `"lang": "es-419", "base": "es"`, lo que el archivo omite se toma de la historia en
  español, no de la primera. Los `id` y `en` siguen siendo los de la primera.

Ten en cuenta:

- Una línea sin traducción, o que cambió después, queda como en la historia original, y
  `storyengine check` dice cuántas son.
- Una línea entre corchetes conserva su primera palabra, su archivo, su variable y su
  duración, y una línea `[if …]` o `[set …]` se conserva completa. Lo demás puede cambiar:
  el texto de una imagen, un título, el nombre de un chat o grupo, una pregunta, un lugar,
  un punto de regreso, un estado o las palabras de un perfil.
- El archivo de la historia debe indicar su idioma (`_en`).
- Si hay un archivo de historia en un idioma, se usa ese y no una traducción a ese idioma.
