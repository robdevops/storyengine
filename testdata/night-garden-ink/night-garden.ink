# title: Night garden
# format: chat
# show countdown: on
# show time away: on
# music: night.mp3
# skin name: Greenhouse
# light background: e6ecd9
# light button: edf2e4
# light line: cdd8ba
# light wait: 22301b
# light mine: 3c6b2f
# light active: 3c6b2f
# light accent: e8a33d
# dark background: 12190f
# dark panel: 1d2719
# dark bubble: 26331f
# dark button: 26331f
# dark line: 3a4a30
# dark wait: 26331f
# dark mine: 477d38
# dark active: a5d48f
# bubbles: soft
# pictures: round
# message sound: tap.mp3
VAR has_key = 0
VAR bob = 0
VAR pet = ""
-> start

=== start ===
[time 21:14]
[chat Alice]
[profile Alice alice.png: Tomatoes, mostly. Awake too late.]
[profile Bob bob.png: Keeper of the spare key.]
[profile Garden keepers keepers.png]
[day Day 2, evening]
[Alice is outside]
Alice: Are you awake?
Alice: The greenhouse light is on. Nobody’s been in there since June.
* [I’m here. Are you inside?] -> inside
* [It’s probably just the timer] -> timer

=== inside ===
Alice: Outside. By the water barrel.
-> look

=== timer ===
Alice: There’s no timer. I unplugged it myself.
-> look

=== look ===
[later 1m]
Alice: [picture greenhouse-lit.png]
Alice: Now listen to this.
Alice: [voice rustle.mp3]
[delay 2s]
Alice: I’ll ask the others. Give me a bit.
[delay 25m]
[group Garden keepers: Alice]
Alice: Someone’s in the greenhouse.
[Bob joined]
Bob: Who had the spare key last?
Bob: [location North gate]
Bob: That’s where I left it. On the hook.
[question Did you have the key?]
* [Not me] -> nokey
* [I’ve still got it] -> key

=== nokey ===
Me: Not me. I gave it back in spring.
Me: 🔑🤷
Alice: Then who took it?
-> between_us

=== key ===
~ has_key = 1
Me: I’ve still got it. It’s in my coat.
Alice: So nobody needed a key to get in. Great.
-> between_us

=== between_us ===
[checkpoint the talk with Bob]
[later 3m]
[chat Bob]
{ has_key == 1:
Bob: You had the key all along? Then it’s the wind.
- else:
Bob: Between us, it’s the wind. It’s always the wind.
}
Bob: Should I come over anyway?
[question Do you want Bob there?]
* [Yes, come over] -> come
* [No, get some sleep] -> sleep

=== come ===
~ bob = 1
Me: Yes, come over. She’s alone out there.
Bob: Fine. Boots on.
Bob: [voice steps.mp3]
-> noise

=== sleep ===
Bob: Best news all day. Night.
[Bob is offline]
-> noise

=== noise ===
[later 3m]
[chat Alice]
Alice: Back. I can hear something moving behind the tomato plants.
Alice: I need a plan.
[checkpoint the noise in the greenhouse]
[question What should Alice do?]
* [Go in and look] -> go_in
* [Wait for Bob] -> wait_for_bob
* [Lights out] -> light_off

=== go_in ===
Alice: Going in. If I scream, I’m being brave.
[music heartbeat.mp3 once]
[Alice is in the greenhouse 4m]
Alice: [picture hedgehog.png]
Alice: It’s a hedgehog. A very offended hedgehog.
Alice: It ate half a tomato and it’s staring at me.
[question It needs a name.]
[ask pet Name the hedgehog]
Alice: {pet}. Yes. It looks like a {pet}.
[question Where will {pet} sleep?]
* [picture straw-box.png: A box of straw] -> box
* [picture flowerpot.png: The big flowerpot] -> flowerpot

=== box ===
Me: [picture straw-box.png]
Alice: I have one by the door.
-> stay

=== flowerpot ===
Me: The big flowerpot, it has a view.
Alice: And a roof, if I turn it round.
-> stay

=== stay ===
Alice: {pet} can stay until spring. Good night.
[Alice is asleep 8h]
[day Day 3, morning]
[music morning.mp3]
[profile Alice: Tomatoes, and one hedgehog.]
Alice: [video hedgehog.mp4: Breakfast.]
[ending The new tenant: {pet} moves in behind the tomato plants.]
-> END

=== wait_for_bob ===
{ bob == 1:
    -> both
- else:
    -> alone
}

=== both ===
[Bob is on the way 12m]
[chat Garden keepers]
Bob: At the greenhouse. I brought the big torch.
Alice: [picture hedgehog.png]
Bob: That’s your burglar?
Alice: It ate half a tomato.
[question It needs a name.]
[ask pet Name the hedgehog]
Bob: {pet} the hedgehog. Fine by me.
Alice: I’ll find it a box.
[Alice is busy 20m]
Alice: [video hedgehog.mp4: It likes the box.]
Alice: Night shift for three, then. You, Bob and {pet}.
Bob: I’m not getting up early for {pet}.
[Bob left]
[ending Three keepers: Bob gets up early for {pet} every day that week.]
-> END

=== alone ===
Alice: Didn’t he go to bed?
[Alice is waiting by the barrel 40m]
Alice: He’s not coming, is he.
Alice: I’m going home. The light’s still on.
Alice: [picture greenhouse-lit.png]
[ending Still on: Nobody ever found out who was in there.]
-> END

=== light_off ===
Alice: Okay. Off.
[music off]
Alice: [picture greenhouse-dark.png]
Alice: It’s still in there. Now it’s eating in the dark.
Alice: Fine, let it have them.
[Alice left]
[ending A midnight snack: By morning, four tomatoes are gone.]
-> END
