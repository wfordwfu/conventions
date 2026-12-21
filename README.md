# conventions

A standard for professional engagement in shared work, and the conventions that put it into practice. It covers how work is agreed, checked and recorded, with every idea traced to a published source, and it doesn't depend on any particular tool or forge. How work is agreed between the people involved is set out in [`working-agreement`](working-agreement/).

Where an established convention exists, it's followed rather than a new one invented. Where none could be found, that's said.

The rest of this README applies the [working agreement](working-agreement/) to this repository itself, one section for each of its principles.

## The problem

Work is collaboration: people acting together to produce something they all depend on. Each person holds a role, and each role carries responsibilities for the work. Each person works from assumptions about what those responsibilities are, both their own and everyone else's.[^ostrom]

The problem is the gap between the actual responsibilities of the role and the assumptions about the role people have. Taken to an extreme, this is the Tragedy of the Commons.

Regardless of the scale, the problem still exists. The work will continue to get done, each person does their part as they assume it to be, but not in a way anyone intended. Each person's assumptions are a little different, and they're rarely stated, so the gap stays invisible until the work shows it. The gap is systemic. The tools people work in, the norms they inherit and the titles they hold all shape assumptions about roles, and none of them attempt to close the gap between those assumptions and the actual responsibilities.

The gap has a cost. When a responsibility falls to the wrong role, the work is still covered, but by someone further from where it was done, and often without the authority to fix it directly. Fixing it there costs more than getting it right at the source, because more has been built on top of it, and a role without the authority to act has to escalate, wait or work around it. The Toyota Production System treats this as waste: quality is built in where the work is done, and the waiting and rework that come from doing it anywhere else are costs to be removed.[^ohno]

Closing the gap starts with respect. An assumption about someone's role is a decision about their responsibilities made without them, and it relates to them as a function rather than as a person. Martin Buber described this as the difference between I–It and I–Thou: between treating someone as an object and meeting them as a whole person.[^buber] Respect is meeting them: asking what their role is rather than assuming it, and stating your own so that nobody has to assume it of you. It applies to every role equally, starting with your own. Toyota holds respect for people as one of the two foundations of its way of working, alongside continuous improvement, and pairs it with a practice of presence: go and see for yourself, rather than working from what you assume or are told.[^liker]

Respect has to be practised, and to last, the practice has to fit within the tools and norms people already use rather than replace them.

## Approach

The gap closes when assumptions about roles are replaced by responsibilities that the people involved have stated and agreed. Peter Block's *Flawless Consulting* describes how to do that in practice.[^block]

Agreement comes in two steps. First, the people involved agree on the roles the work needs, the responsibilities each role carries, and what each needs from the others. Then they agree on who takes each role on. Neither step is assumed. What's needed is asked for, and a role only becomes someone's when they agree to take it on. Assigning it without that agreement is just an assumption made formal, so each person is free to say yes, to say no, or to agree on something different. To make the first step concrete, each scope in this repository drafts the roles involved in its kind of work and the responsibilities expected of each. Where nothing else has been agreed, those drafted roles are a plain starting point for the conversation, not a substitute for it, and anything the people involved agree on takes precedence.

The agreement comes before the work, and the result is checked against it afterwards. When the work turns out differently than expected, because the problem isn't what it seemed or something new is needed, the people involved agree again rather than letting the work drift back onto assumptions. Throughout, each person says plainly what they see, including what's uncomfortable, because an unspoken concern is just another assumption.

These agreements are made between people, in whatever conversation the work happens in. The conventions in this repository exist to support them, and they're kept as written, sourced and versioned conventions for the reasons below.

**Written down.** An agreement that isn't written down drifts back into assumptions. A written convention turns an assumption about a role into something anyone can read, question and agree to.

**Standard where possible.** Where an established convention exists, it's followed rather than a new one invented, and where none could be found, that's said. Every convention traces to its source, so none of it rests on one person's preferences, and anyone can check it for themselves.

**In version control.** The conventions live with the work, not in a tool that might be replaced. Because they're versioned, any piece of work can point to the exact version of the convention it follows, and that reference keeps its meaning however the conventions change later. Any version control system would do; git is used because it's the established standard.

**Independent of tools.** The conventions work within the tools and norms people already use, without requiring any of them. Where a tool lacks something, the practice degrades gracefully to whatever medium is at hand, often plain email, rather than failing.[^mdn]

**Closest to the work.** The rules nearest the work take precedence: a project's own over shared ones, and shared ones over personal ones.[^gitconfig] Ostrom found that shared resources last when their rules fit local conditions and are made by the people they apply to.[^ostrom] Conventions that anyone can adopt, adapt and override let each team or project settle its own, rather than having them imposed.

**Options kept open.** Decisions that limit later options are deferred until they have to be made, unless deferring would cost too much.[^poppendieck] The conventions don't commit to any forge, earlier versions stay readable, and anything can change. Broad or irreversible changes, the most limiting of all, wait for an explicit yes.[^nielsen]

**Not a policy.** None of this is binding. It's a stated standard that people choose to work by, open to question and revision as the work teaches more.

## References

Each source is noted where it's used, and listed in full below. Each scope lists its own sources.

[^ostrom]: Elinor Ostrom, *Governing the Commons: The Evolution of Institutions for Collective Action*. Cambridge University Press, 1990; and *Understanding Institutional Diversity*. Princeton University Press, 2005.
[^ohno]: Taiichi Ohno, *Toyota Production System: Beyond Large-Scale Production*. Productivity Press, 1988.
[^buber]: Martin Buber, *I and Thou*, 1923. Translated by Walter Kaufmann. Charles Scribner's Sons, 1970.
[^liker]: Jeffrey Liker, *The Toyota Way*. McGraw-Hill, 2004.
[^block]: Peter Block, *Flawless Consulting: A Guide to Getting Your Expertise Used*, 4th edition. Wiley, 2023. ISBN 978-1-394-17730-1.
[^mdn]: [Graceful degradation](https://developer.mozilla.org/en-US/docs/Glossary/Graceful_degradation) and [progressive enhancement](https://developer.mozilla.org/en-US/docs/Glossary/Progressive_Enhancement), MDN.
[^gitconfig]: How git layers its [configuration files](https://git-scm.com/docs/git-config#FILES), most specific last.
[^poppendieck]: Mary and Tom Poppendieck, *Lean Software Development: An Agile Toolkit*. Addison-Wesley, 2003. "Decide as late as possible."
[^nielsen]: "Error prevention," in Jakob Nielsen's [10 usability heuristics](https://www.nngroup.com/articles/ten-usability-heuristics/).

This README follows [working-agreement/readmes/1](working-agreement/readmes/1/).
