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
Me: Found it, in my left boot.
Alice: Good. There are four. We brought three.
* [I'll go and look] -> fourth_tent
* [I'm staying in here] -> stay

== fourth_tent
Alice: I'll keep watch. If I text "biscuits", run.
[wait 5m]
{ has_torch:
    Alice: Who's in there?
    Me: Nobody. But the sleeping bag is warm.
    [ending Still warm: Behind you, a light goes on in your own tent.]
- else:
    Alice: Biscuits.
    Me: What? It's pitch dark without my torch.
    Alice: Who's that next to you?
    [ending In the dark: Somebody hands you a torch. It's yours.]
}
-> END

== stay
Alice: Me too. Zip it right up.
[ending Good night: In the morning there are three tents. Yours is tied shut from the outside.]
-> END
