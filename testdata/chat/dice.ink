# title: The dice
# format: chat
# kept: luck
VAR luck = 0
VAR age = 10
VAR seed = 7
{ seed > 0:
  ~ SEED_RANDOM(seed)
}
[group Dice &amp; tea: Alice, Bob]
Alice: You rolled {RANDOM(1, 6)}, <b>then {RANDOM(1, 6)}</b>, and {RANDOM(-3, -1)}.
~ luck = RANDOM(1, 1000)
Bob: <i>Hm</i>, {luck}. A &lt;b&gt; &amp; a <u>line</u>, <Bob> <br> 5 < 6 &\#39;ok&\#39;.
[ask age How <i>old</i>, Bob &amp; co?]
{age + 1 > 11: Alice: Older. | Alice: Younger.}
-> round
=== round ===
Alice: {~red|green|blue|white} and {~one|two}.
{shuffle once:
- Bob: First.
- Bob: Second.
}
{shuffle stopping:
- Bob: Ay.
- Bob: Bee.
- Bob: Last.
}
{shuffle:
- Alice: Tea &amp; <em>cake</em>.
- Alice: Toast.
- ~ luck = RANDOM(1, 9)
  Alice: Nothing, {luck}.
}
+ [Go on, <b>Alice</b> &amp; Bob]
  -> round
+ Again, <i>Bob</i>?
  Me: Yes &quot;again&quot;.
  -> round
+ Stop now &amp; then[], <b>Bob</b>.
  ~ SEED_RANDOM(luck)
  Bob: {RANDOM(0, 2147483646)}
  [ending Done]
  -> END
