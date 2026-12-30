# title: Base camp

VAR has_torch = false

[chat Alice]
Alice: Hey, are you awake?
Alice: [picture base-camp.png: Uh... count the tents.]
* [There are four] -> four
* [I'll find my torch] -> torch

== four
Alice: We brought three. And whoever that is in the lit one hasn't moved since I woke up.
* [I'll go and look] -> fourth_tent
* [I'm staying in here] -> stay

== torch
~ has_torch = true
Alice: In your left boot, as always. There are four. We brought three.
* [I'll go and look] -> fourth_tent
* [I'm staying in here] -> stay

== fourth_tent
Alice: Its light went out the second you unzipped yours.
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
Alice: Then who's that in yours?
Alice: Your light's on. They're sitting just the way the other one sat.
Alice: They've got your hair.
Alice: They're texting. And it's coming up here as you. "Alice, are you awake?"
[ending Still warm: Your torch dims to a brown thread. Behind you the zip comes down, slowly, one tooth at a time. A hand feels its way in along the ground. It has your ring on. It finds the edge of the sleeping bag and lifts it, the way you do when you're cold and want to get back in.]
-> END

== too_dark
Alice: Two of you went in.
Alice: It was right behind you. It was putting its feet where yours had been.
Alice: Stop breathing for a moment. Listen.
* [I can still hear breathing] -> breathing

== breathing
Alice: Don't let it know you've noticed.
[ending In the dark: The breathing stops. Then something cold is laid in your palm, and fingers much too long close yours around it, one by one. It's your torch, the one you left in your boot. A thumb settles on top of yours, over the switch, and waits. It would like you to see.]
-> END

== stay
Alice: Me too. Zip it right up.
Alice: Is that you, walking round my tent?
* [No. I haven't moved] -> footsteps

== footsteps
Alice: It's stopped. It's on your side now.
Alice: If my voice calls you, it isn't mine. I'm only texting.
[ending Good night: A little after three, Alice's voice says your name through the canvas, close enough to dent it. It says it again and again until dawn, and gets a little better at it each time. In the morning there are three tents. Yours is tied shut from the outside, with the laces out of the boots you slept beside.]
-> END
