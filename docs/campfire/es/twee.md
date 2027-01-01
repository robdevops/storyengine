# Más sobre Twee

[English](../twee.md) · [中文](../zh/twee.md) · [Français](../fr/twee.md) · [Deutsch](../de/twee.md) · **Español** · [日本語](../ja/twee.md) · [한국어](../ko/twee.md) · [Русский](../ru/twee.md)

Una historia de chat es sobre todo mensajes y [líneas entre corchetes](chat-format.md).
Debajo está Twee, la forma en texto de una historia de [Twine](https://twinery.org), y casi
todo funciona también en una historia de chat. Para una primera historia no necesitas nada
de esto. Todas las páginas están en el [índice](README.md).

## Pasajes

- **`:: Nombre`** empieza un pasaje. Lo que va después del nombre en `[etiquetas]` o `{…}`
  se ignora, salvo en un pasaje con la etiqueta `stylesheet`
  ([Aspecto](looks.md#a-style-sheet)).
- **Dónde empieza:** en el pasaje que Twine marca como inicio; si no hay, en `Start`, y si
  tampoco, en el primero.
- **`StoryTitle`** contiene el título. Sin él, se usa el nombre del archivo.
- **`StoryInit`** se ejecuta una vez antes del inicio, para definir variables. Sus enlaces
  no se siguen.
- **`StorySettings`** tiene los [ajustes](chat-format.md#settings), uno por línea.
- **Un nombre definido dos veces:** el último pasaje reemplaza al anterior, y la revisión lo
  avisa.
- **Una línea que empieza con `//`** es un comentario y nunca se muestra.

## Enlaces

| Enlace | Qué hace |
|---|---|
| `[[texto\|Destino]]` | Una opción, un botón aunque sea la única |
| `[[Destino]]` | Una opción si hay otras; solo, pasa directamente a Destino |
| `[[Sí^Fuerte y claro, Bob\|Destino]]` | El botón muestra lo que está antes del `^`, y el lector dice lo que está después |
| `[[texto->Destino]]`, `[[Destino<-texto]]` | Lo mismo que `[[texto\|Destino]]` |
| `[[delay 1h30m\|Destino]]` | Espera ese tiempo real y continúa. `[wait 1h30m]` es más simple |
| `[[delay 1h30m^Bob salió\|Destino]]` | Lo mismo, con `[Bob salió]` como estado de la espera |
| `[[delay 90s]]` | Hace una pausa en ese punto y luego sigue el pasaje. No funciona dentro de un `[if …]` |
| `<<textinput $name "[[OK\|Destino]]">>` | El lector escribe una respuesta, que se guarda en `$name`; el texto que la precede en su línea es la pregunta. `[ask name ¿Cómo te llamas?]` es más simple |
| ningún enlace | La historia termina aquí |

- **Las duraciones** se escriben como `30s`, `15m`, `2h`, `1h30m`, `1.5h` o `1d`, de 1
  segundo a 30 días. Un enlace es una espera solo si todo su texto es `delay` y una
  duración.
- **Una respuesta escrita** es una línea de 40 caracteres como máximo, sin marcas como `*`,
  `_`, `<` y `[`. Un tercer argumento es la réplica en lugar del texto de la pregunta:
  `<<textinput $pet "[[OK|Nombrado]]" "Se llama $pet.">>`. En una historia de chat en el
  reproductor, la respuesta puede tener 60 caracteres y conserva sus marcas, pero los
  corchetes se convierten en paréntesis, y la réplica es siempre lo que escribió el lector.
  La respuesta de un `<<textinput>>` siempre es texto, como en Twine.
- **`never ask: $age, $email`** en `StorySettings` indica variables por las que un
  `<<textinput>>` nunca pregunta, como datos personales: la pregunta se omite, como si el
  lector no quisiera responder.

## Pasajes especiales para volver atrás y para los finales

`StoryCheckpoints` indica los pasajes a los que se puede volver desde un final, como
enlaces cuyo texto es el del botón. Las líneas `[checkpoint …]` hacen lo mismo:

```
:: StoryCheckpoints
[[Comienzo del día 2|daytwo]]
```

`StoryEndings` indica los pasajes que terminan la historia, como enlaces cuyo texto, si lo
hay, es el nombre del final. La historia termina cuando se envían las líneas de ese pasaje,
sin seguir sus enlaces. Una línea `[ending …]` hace lo mismo:

```
:: StoryEndings
[[A salvo|saved]]
[[lost]]
```

## Variables

`[set …]` e `[if …]` bastan para casi cualquier historia
([Condiciones](chat-format.md#if-lines-shown-only-sometimes)). Esto también funciona,
incluso dentro de una línea:

- **Definir:** `<<set $v = 1>>`, `<<set $v to "texto">>`, `<<set $v = $v - 1>>`, `+=`, `-=`,
  y varias separadas por `;`.
- **Condiciones:** `<<if $v is 1>> … <<elseif $v gt 2>> … <<else>> … <<endif>>` (`<</if>>`
  también sirve), en una línea o en varias, una dentro de otra.
- **Operadores:** `is`, `eq`, `==`, `===` y `=`; `is not`, `isnot`, `neq`, `!=` y `!==`;
  `gt`, `gte`, `lt` y `lte`, también `>`, `>=`, `<` y `<=`; `and` y `&&`, `or` y `||`; `not`
  y `!`; `+`, `-`, `*`, `/`, `%` y paréntesis. `not` tiene prioridad sobre los demás: `!$a
  == 1` es `(!$a) == 1`.
- **Un texto que es un número** cuenta como ese número cuando se compara con otro: si el
  lector escribió `10`, `$age gt 9` es verdadero. `+` con un texto a cualquiera de los lados
  los une.
- **Sin definir:** una variable así vale 0 en una condición, y en el texto se muestra tal
  como está escrita.
- **Mostrar:** `$name` en un mensaje muestra su valor, y `<<print $v + 1>>`, `<<= $v>>` o
  `<<$v>>`, un valor calculado.
- **`_name`** es una variable que dura hasta el siguiente pasaje. Muéstrala con `<<print
  _name>>`.
- **`<<silently>> … <<endsilently>>`** ejecuta lo que contiene y no muestra nada.
- **`visited()`** es cuántas veces ha estado el lector en este pasaje en esta lectura,
  incluida la actual, y `visited("Salón")`, en otro.
- **`either("gato", "perro")`** es uno de sus valores, al azar, y **`random(1, 6)`**, un
  número entero entre el primero y el segundo.
- **`previous()`** da el nombre del pasaje del que viene la historia.
- **Listas:** `[1, "dos", $v]` es una, y `$list[0]` es su primer elemento. `<<set
  $list.push(4)>>` agrega un elemento al final y `<<set $list.unshift(4)>>`, al principio.
  Una lista es verdadera si tiene elementos.
- **`.toLowerCase()` y `.toUpperCase()`:** el texto de un valor, escrito como `abc` o como
  `ABC`.
- **`<<display "Nombre">>`** muestra ahí el pasaje Nombre, como si su texto estuviera
  escrito en ese lugar, hasta 8 niveles.
- Las demás macros se ignoran.

## Lo que una historia de chat ignora

Las líneas entre corchetes reemplazan a `StorySpeakers`, `default speaker`, `StoryBusy`,
`StoryBusyLong`, `StoryWaiting`, `StoryStatus`, `<<beat>>`, `<<typing>>`, `<<slow>>` y
`<<fast>>`. `<<img>>` y `<<audio>>` tampoco son para una historia de chat: escribe `[picture
gate.png]` y `[voice steps.mp3]`.
