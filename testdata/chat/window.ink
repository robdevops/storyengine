// An invented story: no knot at its start, tags on lines, every kind of
// text ink can make of a line.
# title: The window
# author: Alice
# format: chat
# kept: met, nights
VAR met = ""
VAR nights = 1
VAR name = ""
VAR age = 3
[group Roof: Alice, Bob]
Alice: Who shut the window? # loud
* Bob did -> asked
* {nights > 1} [Nobody, again] -> asked
* [Me] -> asked

=== asked ===
[checkpoint Morning]
{met == "yes": Alice: You again.|Alice: Hello, stranger.}
Alice: It is {nights} {nights == 1: night|nights} now.
[ask name What is the cat called?]
* [{name == "": It has no name|It is {name}}] -> named

=== named ===
~ met = "yes"
~ nights = nights + 1
[ask age How old is it?]
{ age > 9:
Bob: \[note\] An old cat, then.
- else:
Bob: A young cat, then.
}
{stopping:
- Bob: First time.
- Bob: Not the first time.
}
[ending Cat: {name} is in.]
-> END
