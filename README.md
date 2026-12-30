# conventions

These are my best efforts at creating defaults for how work is done. They are aspirational and should not be considered binding in any way. They're a genuine effort to establish a standard for my own work, raise the level of the interactions I have, and tackle the problem in a holistic and cumulative way.

Every situation is different, and I don't claim to be an expert beyond being a thoughtful student in this space. If you disagree with something here, that is exactly the engagement I'm hoping to generate.

This document is an implementation of the ideas I've outlined in [working agreements](working-agreements.md) to improve communication.

## Overview

This project is a collection of tactics for different kinds of work, alongside standalone considerations of the problems they respond to.

- **Problem areas** describe a problem in general terms, independent of any tool or kind of work. Each is a single document at the top level of the repository, such as [working agreements](working-agreements.md).
- **Scopes** hold the tactics for a particular kind of work, each in its own directory. A tactic responds to a problem area, and is kept as a versioned convention, so that work can point to exactly the version it follows.

The reasoning behind both is set out below, in [How agreement works](#how-agreement-works) and [How the conventions are designed](#how-the-conventions-are-designed). I don't have an ontology for problem areas and scopes in mind; it's evolving as I go.

## Problem

Work is collaboration: people acting together to produce something they all depend on. Each person holds one or more roles that subsequently carry responsibilities for the work. Each person works from assumptions about what those responsibilities are, both their own and everyone else's. The problem is the gap between the actual responsibilities of the role and the assumptions people have about it. Shared work is a shared resource, and it fails when people use it without taking responsibility for maintaining it. Taken to an extreme, this is the Tragedy of the Commons: a resource overused and left unmaintained. Elinor Ostrom's work showed that it can be avoided when the people doing the work agree together on the rules for it, and can change them.[^ostrom]

Roles are seldom if ever thoughtfully planned out, stated or checked.  Most often they are assumed based on experience, historical and cultural traditions, to name a few of the many possible sources. There is rarely an effort to close the gap, nor acknowledge that instances of work may be unique.

The cumulative gap has a real cost. It shows up as things like unmaintained machines, slipping quality, technical debt, accidents, waste, burnout- each domain has names for it. When a responsibility falls to the wrong role, the work is still covered, but by someone further from where the problem originated, and often without the authority to fix it directly. Fixing it later costs more than getting it right at the source, because more has been built on top of it, and a role without the authority to act has to escalate, wait or work around it. Taiichi Ohno's Toyota Production System treats this as waste: quality is built in where the work is done, and the waiting and rework that come from doing it anywhere else are costs to be removed.[^ohno-tps]

## Scope

In scope are the conventions I use for my own work: the problem areas and scopes listed above, and the checks that go with them. Anything binding is out of scope, as is licensing, which I haven't settled yet.

## Roles

- **Maintainer:** I maintain this. I decide what's accepted, and I keep the current version working, in the time I have for it.
- **Contributors** propose changes, as described in [CONTRIBUTING.md](CONTRIBUTING.md).
- **Users** adopt or adapt any of it for their own work, and tell me where it doesn't hold up.
- **Agents** acting on it treat the conventions as instructions, and follow the most specific one that applies.

If you see your role differently, say so.

## Risks

This rests on a few assumptions: that the work is kept in version control, and git in particular, and that no particular forge or tool is required. It's evolving, so anything here can change, and it has a single maintainer.

## Status

Active, and still taking shape. This README follows [git/readmes/1](git/readmes/1/).

## How agreement works

The gap closes when assumptions about roles are replaced by responsibilities that the people involved have stated and agreed. Peter Block's *Flawless Consulting* describes how to do that in practice.[^block]

Agreement comes in two steps:

1. The people involved agree on the roles the work needs, the responsibilities each role carries, and what each needs from the others.
2. They agree on who takes each role on.

What's needed is asked for, and a role only becomes someone's when they agree to take it on. Assigning it without that agreement is just an assumption made formal, so each person is free to say yes, to say no, to ignore the request (taken as a no) or to suggest an alternative for agreement. The roles drafted in each scope are a plain starting point for that conversation, not a substitute for it, and anything the people involved agree on takes precedence. Gaps in agreement are noted as risks.

The agreement comes before the work, and the result is checked against it afterwards. When the work turns out differently than expected, because the problem isn't what it seemed or something new is needed, the people involved agree again rather than letting the work drift. Throughout, each person says plainly what they see, including what's uncomfortable.

## How the conventions are designed

**Written down.** A written convention turns an assumption about a role into something anyone can read, question and agree to.

**Standard where possible.** Where an established convention exists, it's followed rather than a new one invented. Where none can be found, one is created, clearly documented and kept as atomic as possible: one concern each. Every convention names its source or says that it has none, so anyone can check what it rests on.

**In version control.** The conventions live with the work. Because they're versioned, any piece of work can point to the exact version of the convention it follows, and that reference keeps its meaning however the conventions change later. Any version control system would do; git is used because it's the established standard.

**Independent of tools.** To last, a practice has to fit within the tools and norms people already use rather than replace them. The conventions don't require any particular tool or forge. Where a tool lacks something, the practice degrades gracefully to whatever medium is at hand, often plain email, rather than failing.[^mdn]

**Closest to the work.** Where rules overlap, the most specific one applies: a project's own over those shared across projects, and shared ones over any one person's preferences. Software configuration commonly works this way; git, for one, applies its most specific layer last.[^gitconfig] Ostrom found that shared resources last when their rules fit local conditions and are made by the people they apply to.[^ostrom] Conventions that anyone can adopt, adapt and override let each team or project settle its own, rather than having them imposed.

**Options kept open.** Decisions that limit later options are deferred until they have to be made, unless deferring would cost too much.[^poppendieck] Anything here can change, but broad or irreversible changes, the most limiting of all, wait for an explicit yes.[^nielsen]

## References

Each source is noted where it's used, and listed in full below.

[^ostrom]: Elinor Ostrom, ["Beyond Markets and States: Polycentric Governance of Complex Economic Systems"](https://www.nobelprize.org/prizes/economic-sciences/2009/ostrom/lecture/). Nobel Prize lecture, 8 December 2009.
[^ohno-tps]: Taiichi Ohno, *Toyota Production System: Beyond Large-Scale Production*. Productivity Press, 1988.
[^ohno-workplace]: Taiichi Ohno, *Taiichi Ohno's Workplace Management*, Special 100th Birthday Edition. Translated by Jon Miller. McGraw-Hill, 2013.
[^block]: Peter Block, *Flawless Consulting: A Guide to Getting Your Expertise Used*, 4th edition. Wiley, 2023. ISBN 978-1-394-17730-1.
[^mdn]: [Graceful degradation](https://developer.mozilla.org/en-US/docs/Glossary/Graceful_degradation) and [progressive enhancement](https://developer.mozilla.org/en-US/docs/Glossary/Progressive_Enhancement), MDN.
[^gitconfig]: How git layers its [configuration files](https://git-scm.com/docs/git-config#FILES), most specific last.
[^poppendieck]: Mary and Tom Poppendieck, *Lean Software Development: An Agile Toolkit*. Addison-Wesley, 2003. "Decide as late as possible."
[^nielsen]: "Error prevention," in Jakob Nielsen's [10 usability heuristics](https://www.nngroup.com/articles/ten-usability-heuristics/).
