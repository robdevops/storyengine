# title: Between floors
# format: chat
# show countdown: on
# show time away: on
# music: lounge.mp3
# skin name: Lift 2
# light background: efe9de
# light panel: faf6ee
# light button: ece3d2
# light line: d8cdb8
# light wait: 2a211a
# light mine: 7a3b2e
# light active: 7a3b2e
# light accent: d9952b
# dark background: 14110f
# dark panel: 211b17
# dark bubble: 2e2620
# dark button: 2e2620
# dark line: 463a30
# dark wait: 2e2620
# dark mine: 8a4434
# dark active: f0b355
# dark accent: f0b355
# bubbles: soft
# pictures: round

VAR has_read = false
VAR was_asked = false
VAR told_her = false
VAR is_out = false
VAR name = ""

-> start

== start
[chat Alice]
[day Thursday night]
[time 02:06]
[profile Alice alice.jpg: Stuck in a lift.]
[profile Bob bob.jpg: Night porter. Nineteen years.]
You work nights on the emergency line for lifts.
Alice: Hello? The sticker in here says to text this number if the lift stops.
Alice: It has stopped.
Alice: [picture panel.jpg: Somewhere between 4 and 5.]
* [Anything broken?] -> hurt
* [Which lift are you in?] -> which

== hurt
Alice: Only my dignity. Hotel Aurelia, Lift 2.
-> music

== which
Alice: Hotel Aurelia, Lift 2. Not a scratch on me, since you ask.
-> music

== music
Alice: The lights went. The flute music didn't. I'd like that on record.
* [Noted: one passenger, one flute solo] -> your_name
* [Breathe. I'll get you out] -> your_name

== your_name
Alice: Good. If this flute is the last sound I ever hear, I want a name for the complaint.
[ask name What's your name?]
Alice: Hello, {name}. I'm Alice.
Alice: Is it normal that there's a dust sheet over the mirror?
* [I'll ask the hotel] -> porter

== porter
[music unease.mp3]
[chat Bob]
Me: Lift emergency line. You have someone stuck in Lift 2.
Bob: No, I haven't.
Bob: Lift 2 has been shut since April. It's empty.
* [I'm talking to her right now] -> photo
* [Would you go and look?] -> photo

== photo
[wait 5s]
Bob: [picture lobby.jpg: Shut. See for yourself.]
[question Look closely at his picture.]
* [The dial says it's between 4 and 5] -> dial
* [My mistake. Sorry to bother you] -> sorry

== dial
[wait 6s]
Bob: Close the call, {name}.
* [I never told you my name] -> gone

== sorry
Bob: No bother. Good night, {name}.
* [I never told you my name] -> gone
* [Good night] -> close

== close
[wait 4s]
[chat Alice]
Alice: Are they coming?
Alice: Hello?
[question Bob says the lift is empty.]
* [I'm still on the line] -> slip
* [Close the call] -> closed

== closed
[music off]
Alice: Please don't
[wait 4s]
[time 02:14]
02:14. Lift 2. Hotel says nobody is in it. Call closed.
[ending Call closed: It's the second time you have closed a call about Lift 2.]
-> END

== gone
[Bob is offline]
[wait 3s]
[chat Alice]
-> slip

== slip
[checkpoint the first drop]
[music off]
[sound slip.mp3]
[wait 5s]
Alice: It dropped. Not far. My stomach is still up there.
Alice: [voice slip.mp3: (Metal groans. Something bangs. Alice swears.)]
Alice: Tell me lifts do that.
* [They don't. Sit on the floor and hold the rail] -> straight
* [They do that all the time] -> soothe

== straight
Alice: Thanks for not saying it's normal.
-> ask_her

== soothe
Alice: You're a terrible liar, {name}. Remember that.
-> ask_her

== ask_her
[music unease.mp3]
[question This lift has been shut since April.]
* [So why are you in it?] -> brother
* [The porter says nobody's in it] -> brother

== brother
[wait 5s]
Alice: All right. I'm not a guest. I took the key from behind the desk.
Alice: In April this lift fell two floors. My brother was in it.
[profile Alice: His sister.]
[wait 4s]
Alice: He cleaned here at night. The hotel says he forced the doors. They say nobody ever reported a fault.
Alice: Last week somebody pushed a note under my door. "Look behind the mirror."
* [And did you?] -> book

== book
Alice: [picture logbook.jpg: It's the fault book. It's his handwriting.]
[checkpoint the fault book]
Alice: They told us there was no book.
[question Her phone is at 9%.]
* [Read me the last page] -> read
* [Save your battery. Read it when you're out] -> save

== read
~ has_read = true
Alice: "2 March. Brake slips on the way down. Told the manager."
Alice: "30 March. Worse. Going up it holds. Going down it doesn't. Told the manager."
Alice: "9 April, 02:14. Rang the emergency line. They said use the stairs. Call closed."
[wait 4s]
Alice: The lift fell at four.
[music off]
[wait 5s]
Alice: He wrote down who he talked to.
Alice: {name}, it says {name}.
-> answer

== answer
~ was_asked = true
[question She's waiting.]
* [It was me] -> own_up
* [It's a common name] -> deny

== own_up
~ told_her = true
Me: It was me. I had eleven calls that night. I closed his and took the next one.
[Alice is offline]
[wait 10s]
Alice: You could have said it's a common name.
Alice: I'd have believed you.
{ is_out:
    -> morning
- else:
    Alice: Now get me out. You owe my family a lift.
    -> bob_is_back
}

== deny
Alice: Right. Silly of me.
[wait 4s]
Alice: Sorry. It's been a long night.
{ is_out:
    -> common_name
- else:
    -> bob_is_back
}

== save
Alice: Sensible. I hate sensible.
-> bob_is_back

== bob_is_back
[wait 3s]
[music unease.mp3]
[chat Bob]
Bob: I've had my ear to the doors. I can hear that flute.
Bob: She's in there, isn't she?
* [Yes, and it's slipping] -> bob_talks
* [You said it was empty] -> bob_talks

== bob_talks
Bob: The note was mine. I hid that book the day the owners came looking for it.
Bob: I never opened it. I couldn't.
Bob: I thought you'd tell the owners. So I lied, and I tried to get her out by myself.
Bob: The doors won't move.
* {has_read} [He told you my name] -> bob_knows
* {not has_read} [Where did you get my name?] -> bob_knows

== bob_knows
Bob: Her brother rang your line that night. Two hours before it fell.
Bob: He came back laughing. "{name} says take the stairs." He had forty kilos of towels.
[wait 5s]
Bob: Tonight I guessed. You didn't say I was wrong.
[music off]
[sound slip.mp3]
[wait 5s]
Bob: I heard that from the lobby.
Bob: The fire brigade needs twenty minutes. That brake hasn't got twenty minutes.
Bob: There's a wheel in the attic. I can wind her out by hand.
* [Go. Run] -> climb
* {not told_her} [Run. And don't tell her it was me] -> no_word

== no_word
Bob: I've kept quiet for eight months. Look where it got us.
-> climb

== climb
Bob: I'm sixty-three. I'll go. We'll see about run.
[music lounge.mp3]
[chat Alice]
Alice: It moved again. Talk to me. Anything.
[question Bob has six floors to climb.]
* [Tell me about your brother] -> whistle
* [How's the flute?] -> whistle

== whistle
Alice: He used to whistle this stupid tune at breakfast. The lift tune. I threw toast at him.
Alice: Eight months of quiet breakfasts.
Alice: And now I'm locked in with it. He'd never let me forget this.
[checkpoint the climb]
[group Lift 2: Alice, Bob]
Bob: Alice, it's Bob, the porter. I'm coming up to wind you out by hand.
Bob: Third floor. Need a second.
Alice: Take two. I'm not going anywhere.
[music slipping.mp3]
[sound slip.mp3]
[wait 4s]
Alice: I take that back.
[Bob is climbing the stairs 3m]
Bob: I'm at the wheel.
Bob: And Alice. The note was me.
Alice: [video dial.mp4: Bob. It's going.]
-> which_way

== which_way
Bob: I let the brake off and wind. One go. 4 is just below her, 5 is a long way up.
Bob: {name}, you're the lift people. Which way?
{ has_read:
    Alice: I read it to you! My light's gone, I can't see the page. {name}, what did it say?
}
[question The brake won't last another minute.]
* [picture down.jpg: Down to 4] -> down
* [picture up.jpg: Up to 5] -> up
* {not has_read} [Alice, open the book. Last page!] -> late

== late
~ has_read = true
Alice: "Brake slips on the way down."
Alice: "Going up it holds. Going down it doesn't."
Alice: And there's a name here, who he rang that
[sound slip.mp3]
Bob: Up, then. Say the word.
* [picture up.jpg: Up to 5] -> up

== up
Me: Up! Wind her up!
Bob: Up. Grab something, love.
[Bob is winding 20s]
Alice: I can see a line of light.
Alice: I can see carpet. Hideous carpet. I've never loved a carpet so much.
[sound ding.mp3]
[music landing.mp3]
[wait 3s]
Alice: [picture landing.jpg: Fifth floor.]
Bob: I'm sitting down now. For about a week.
~ is_out = true
{ was_asked:
    { told_her:
        -> morning
    - else:
        -> common_name
    }
- else:
    -> on_the_landing
}

== on_the_landing
[wait 5s]
[chat Alice]
Alice: I'm sitting on this hideous carpet, reading.
Alice: He rang the emergency line that night. 02:14. They closed the call. At four it fell.
[music off]
[wait 4s]
Alice: He wrote down who he talked to. {name}, it says {name}.
-> answer

== common_name
[music unease.mp3]
[wait 5s]
[group Lift 2]
Alice: Bob, who did he talk to that night? {name} says it's a common name.
Bob: It was this one. I said so to {name} before I took the stairs.
[wait 5s]
Alice: I said sorry to you.
[Alice left]
[ending A common name: Every night at 02:14, you look at the phone.]
-> END

== morning
[music landing.mp3]
[Alice is asleep 8h]
[day Friday]
[profile Alice: Fifth floor. Never again.]
[chat Alice]
Alice: Bob took the book to the police while I slept. They're reopening the case.
Alice: They want somebody who was on the line that night.
[question She hasn't asked. She's only telling you.]
* [I'll be there] -> on_record
* [I can't] -> off_record

== on_record
Alice: Take the stairs, {name}.
[wait 3s]
Alice: That was a joke. He'd have liked it.
[ending On the record: You say it out loud, and his sister is in the front row.]
-> END

== off_record
Alice: I know.
Alice: Then I'll read it to them myself. All of it, with the names.
[ending Off the record: You turn on the news with the sound off.]
-> END

== down
Me: Down! 4 is closer!
Bob: Down. Letting go of the brake.
[wait 4s]
Bob: It's not holding
[music off]
[sound fall.mp3]
[wait 20s]
Bob: Alice?
[Bob is running down the stairs 1m]
Bob: Alice, answer me.
[wait 8s]
Alice: I'm out. I got through the doors at 4 as it went.
Alice: [picture shaft.jpg]
[music unease.mp3]
Alice: The book was still in the lift.
Bob: Then there's nothing left. Nothing to say he ever rang.
[wait 5s]
{ told_her:
    Alice: There's {name}. {name} remembers.
- else:
    Bob: Unless {name} remembers.
}
[question 9 April, 02:14. "Use the stairs."]
* [It was my call] -> witness
* [I take a lot of calls] -> nothing

== witness
{ told_her:
    Me: What I told you in there, I'll tell anyone.
- else:
    Me: It was my call. He rang, I told him to use the stairs, and I closed it.
    [wait 6s]
    { was_asked:
        Alice: Common name, you said.
        Me: I lied.
    - else:
        Alice: That was you?
        Me: That was me.
    }
}
[music landing.mp3]
[wait 6s]
Alice: Would you tell a judge?
Me: Yes.
[ending The only witness: The book is gone. You aren't.]
-> END

== nothing
[wait 6s]
{ told_her:
    Alice: You remembered it fine when I was stuck in there.
- else:
    Alice: I'm sure you do.
}
[Alice left]
[Bob left]
[ending Nothing on record: At 02:31 the phone rings. You let it ring.]
-> END
