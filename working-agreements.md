# Working agreements

A working agreement is a stated understanding of a piece of work: what it's for, where it starts and stops, and who is involved in it. I have adopted this term in place of the conventional scope of work idea, because I wanted something that felt more like an action rather than a product to create.

"Working" is performing double duty in this context. It's an agreement about an instance of work, and it's the current agreed version of that work.

## What work is

In setting about on this effort, I wanted to prove to myself that building up this information was useful. Clarifying the scope of work is the first step in coming to terms, so I should be as precise as possible in defining work.

I think of work as a bounded run of the OODA loop: observe, orient, decide and act, repeated as information comes in.[^boyd] The loop can keep going. A piece of work is complete when the parties involved agree that it is, and the agreement may be amended along the way and consist of multiple agreements as the work progresses.

**Work is bounded.** It has a start, an end, the resources allocated to it, and success criteria it can be checked against. That's what separates it from change that simply happens, like a river cutting a canyon. Project management defines a project in much the same terms: a temporary effort, with a definite beginning and end, to produce a particular result.[^pmi] Work doesn't need a person to carry it out. An unattended build is work, because someone set its bounds.

**The weight of work is in deciding what it is.** Deciding precisely what to build has always been the hard part, and expressing it, in code or anything else, the lesser part.[^brooks] In knowledge work, defining the task is itself part of the task.[^drucker] As agents take on more of the expressing, the statement of what's wanted carries more of the work.

**Work introduces risk.** Every change puts the domain it changes at risk, whether or not anyone says so. So work carries two responsibilities: making the change, and keeping the domain in a working state. They pull against each other, since the surest way to protect what works is to leave it alone. Google's site reliability engineering practice describes this pull between product developers, who have an incentive to ship quickly, and reliability engineers, who have an incentive to resist a high rate of change.[^sre] A working agreement makes space for both responsibilities, so that neither is settled by default.

**Work is atomic.** Work should be described in the smallest unit of change the system is willing to bear. Even in organizations that organize around long-term projects, each task within that project should be broken into a series of easily understood and tracked operations. The smallest change the system can bear is also the smallest risk it takes on at once.

**The record of work is important.** The result of the work can largely speak for itself: a change shows what it changes. What it can't show is who decided, why, and what they understood at the time. Without a record of what was known and assumed, decisions get judged with hindsight by whoever comes later, and the reasoning that made them sensible is lost.[^dekker] A working agreement is where that part of the work is recorded.

## Not a contract

A working agreement isn't a contract.

A contract simplifies. It creates structure by setting terms meant to hold as circumstances change, and it can stay binding after its assumptions stop being true.

A working agreement does the reverse. It's an effort to write down the complexity of a piece of work as it's understood at the time: what's known, what's assumed, what could go wrong, who is involved and what each has agreed to do. It changes as the work reveals more of what's actually there. Reality is binding; the working agreement just describes it.

## Sources of risk

Some risk comes from the change itself: what it touches, and what could break. That risk often stays hidden simply because nobody has looked.

Some comes from the people doing the work. Each holds one or more roles, and each works from assumptions about what those roles are responsible for, their own and everyone else's. Those assumptions differ, and they're rarely stated, so the differences stay invisible until the work shows them. A responsibility that everyone assumes is someone else's is a risk nobody is carrying.

That second kind stays hidden for a further reason. Bringing it out means asking questions that can feel uncomfortable: what's expected of me, whose responsibility this is, whether anyone has checked. Most people avoid questions like these, not out of any failing, but because the habits that work usually rewards, such as being in control and having the answer, run the other way.[^argyris]

## Exposing assumptions

An assumption about a role is hard to see from the inside. To the one holding it, it's just how things work. Two people can each act sensibly on their own picture and still leave a gap between them.

A working agreement puts those pictures side by side. For each responsibility the work carries, it asks how it will be met, what it's understood to cover and what it depends on. Where the answers differ, or there aren't any, the gap can be seen before the work runs into it.

Seeing a gap doesn't close it, but it's hard to deal with a risk you don't know is there.

The questions also have to be safe to ask. When every piece of work raises the same ones, asking them says nothing about anyone. What they turn up is blameless: a gap between what was assumed and what was needed is information about the system the work happens in, not a fault in a person.

## What an agreement makes space for

A working agreement makes space for:

- the problem the work addresses;
- the bounds of the work: what's in, what's out, and what done looks like;
- the resources allocated to it;
- what's assumed, and what would show an assumption to be wrong;
- the risks the work introduces, and how each is handled;
- how each of the two responsibilities is addressed: for the change, and for the continued working state;
- the roles involved and the responsibilities each carries;
- decisions made, with their reasons, alongside whatever they affect;
- how the agreement changes when the work turns out differently than expected.

Addressing a responsibility means stating how it will be met, or that it's knowingly left open. Both responsibilities may be met in the same way, but each is answered separately.

Making space is the requirement; filling it isn't. A space left empty is still useful, because the gap it leaves is visible: anyone reading can see that something wasn't considered, and ask. Whether the space exists can be checked automatically. How well it's filled in is a matter of judgement for the people involved.

## Ongoing working agreements

Most working agreements have an end, like a project to build a structure. Some are ongoing, such as maintaining software, and they work differently.

- **They aren't bounded.** An ongoing agreement has no end, so it isn't a piece of work itself. It's the standing context that pieces of work happen within.
- **Only the current version is in force.** It's versioned, but nobody works under an earlier version. Earlier versions are the record of how the agreement got to where it is.
- **They're maintained through bounded work.** Each change to an ongoing agreement is a piece of work with its own agreement. Keeping the agreement current is part of the responsibility for keeping the domain in a working state, not overhead on top of it.
- **Their parties aren't all present, or even knowable.** Maintainers keep returning, contributors arrive occasionally, and users mostly never speak, agreeing simply by relying on it. Block's contracting happens when someone enters a piece of work.[^block] An ongoing agreement is where that entry happens for people who were never there when it was written.

This is the side of work that's most often ignored. The cost of building something gets planned for. The cost of keeping it working usually doesn't, even though it's usually larger: one estimate puts 40–90% of a system's total cost after it's first released.[^sre-preface]

The case for working agreements is strongest here. When people expect to keep working together, cooperating pays in a way it may not in a single exchange.[^axelrod] It also helps when obligations are clear enough to tell whether they're being met.[^axelrod2004] A working agreement is a way of making them clear.

[^boyd]: John R. Boyd, "The Essence of Winning and Losing," 1995. Included, with Boyd's drawing of the OODA loop, in John R. Boyd, [*A Discourse on Winning and Losing*](https://www.airuniversity.af.edu/Portals/10/AUPress/Books/B_0151_Boyd_Discourse_Winning_Losing.pdf), edited by Grant T. Hammond. Air University Press, 2018.
[^pmi]: Project Management Institute, *A Guide to the Project Management Body of Knowledge (PMBOK Guide)*, 7th edition. PMI, 2021. A project is "a temporary endeavor undertaken to create a unique product, service, or result."
[^brooks]: Frederick P. Brooks, Jr., ["No Silver Bullet: Essence and Accidents of Software Engineering."](https://techreports.cs.unc.edu/papers/86-020.pdf) Technical report TR86-020, University of North Carolina at Chapel Hill, 1986. Published in *Computer*, April 1987.
[^drucker]: Peter F. Drucker, ["Knowledge-Worker Productivity: The Biggest Challenge."](https://cmr.berkeley.edu/1999/02/41-2-knowledge-worker-productivity-the-biggest-challenge/) *California Management Review*, Winter 1999.
[^sre]: Marc Alvidrez, ["Embracing Risk,"](https://sre.google/sre-book/embracing-risk/) in Betsy Beyer, Chris Jones, Jennifer Petoff and Niall Richard Murphy (eds.), *Site Reliability Engineering*. O'Reilly, 2016. See "Motivation for Error Budgets," written by Mark Roth.
[^dekker]: Sidney Dekker, *The Field Guide to Understanding 'Human Error'*, 3rd edition. CRC Press, 2014.
[^argyris]: Chris Argyris, ["Teaching Smart People How to Learn."](https://hbr.org/1991/05/teaching-smart-people-how-to-learn) *Harvard Business Review*, May–June 1991.
[^block]: Peter Block, *Flawless Consulting: A Guide to Getting Your Expertise Used*, 4th edition. Wiley, 2023. ISBN 978-1-394-17730-1.
[^sre-preface]: Betsy Beyer, Chris Jones, Jennifer Petoff and Niall Richard Murphy (eds.), ["Preface,"](https://sre.google/sre-book/preface/) *Site Reliability Engineering*. O'Reilly, 2016.
[^axelrod]: Robert Axelrod, *The Evolution of Cooperation*. Basic Books, 1984. Axelrod's own [adapted summary](https://ee.stanford.edu/~hellman/Breakthrough/book/pdfs/axelrod.pdf) of the book is available online.
[^axelrod2004]: Robert Axelrod, ["Theoretical Foundations of Partnerships for Economic Development,"](https://websites.umich.edu/~axe/research/Partnerships.pdf) in Liebenthal, Feinstein and Ingram (eds.), *Evaluation and Development: The Partnership Dimension*. Transaction, 2004, pp. 9–20. Link is to a draft.
