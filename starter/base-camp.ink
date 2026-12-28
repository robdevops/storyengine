# title: Base camp
# format: chat

VAR has_torch = false

[chat Alice]
Alice: Are you awake? Whisper.
Alice: [picture base-camp.png: Count the tents.]
* [There are four] -> four
* [I'll find my torch] -> torch

== four
Alice: We brought three.
* [I'll go and look] -> fourth_tent
* [I'm staying in here] -> stay

== torch
~ has_torch = true
Alice: In your left boot, as always. There are four. We brought three.
* [I'll go and look] -> fourth_tent
* [I'm staying in here] -> stay

== fourth_tent
Alice: I'll keep watch. If I text "biscuits", run.
[wait 5m]
{ has_torch:
    Alice: Who's in there?
    * [Nobody. But the sleeping bag is warm] -> empty_tent
- else:
    Alice: Biscuits.
    * [What? It's pitch dark in here] -> too_dark
}

== empty_tent
[ending Still warm: Behind you, a light goes on in your own tent.]
-> END

== too_dark
Alice: Who's that next to you?
[ending In the dark: Somebody hands you a torch. It's yours.]
-> END

== stay
Alice: Me too. Zip it right up.
[ending Good night: In the morning there are three tents. Yours is tied shut from the outside.]
-> END
