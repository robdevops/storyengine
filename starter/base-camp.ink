# title: Base camp
# format: chat

VAR has_torch = false

[chat Alice]
Alice: There's a light by the food tent. Is that you?
Alice: [picture base-camp.png: Look!]
* [It isn't me] -> not_me
* [I'll find my torch] -> torch

== not_me
Alice: Then who's eating our biscuits?
* [I'll go and see] -> food_tent
* [I'm staying in my tent] -> bed

== torch
~ has_torch = true
Me: Found it, in my left boot.
Alice: Good. Mind the guy ropes.
* [I'll go and see] -> food_tent
* [I'm staying in my tent] -> bed

== food_tent
[wait 10s]
{ has_torch:
    Alice: Did the torch help?
    Me: Yes. It's a marmot, sitting on the lantern.
    [ending The marmot: You let it finish the biscuits.]
- else:
    Alice: And?
    Me: I tripped on a rope. The light has gone out.
    [ending In the dark: You'll never know who it was.]
}
-> END

== bed
Alice: Fine, but you owe the whole camp a breakfast.
[ending Good night: In the morning, the biscuits were gone.]
-> END
