# title: The greenhouse
# format: chat

VAR has_key = false

[chat Alice]
Alice: There's a light on in the greenhouse. Is that you?
Alice: [picture greenhouse.png: Look!]
* [It isn't me] -> not_me
* [I'll look for the key] -> key

== not_me
Alice: Somebody is in there, then!
* [I'll go and see] -> greenhouse
* [I'm staying in bed] -> bed

== key
~ has_key = true
Me: Found it, under the flowerpot.
Alice: Good. Take the torch with you.
* [I'll go and see] -> greenhouse
* [I'm staying in bed] -> bed

== greenhouse
[wait 10s]
{ has_key:
    Alice: Did the key fit?
    Me: Yes. It's a hedgehog, sitting on the switch.
    [ending The hedgehog: You let it stay.]
- else:
    Alice: And?
    Me: It's locked. The light has gone out.
    [ending The locked door: You'll never know who it was.]
}
-> END

== bed
Alice: Fine, the plants can look after themselves.
[ending Good night: The light was still on in the morning.]
-> END
