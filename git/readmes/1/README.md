# READMEs

A README is a repository's [ongoing working agreement](../../../working-agreements.md#ongoing-working-agreements). This convention sets out the sections that agreement is kept in.

## Overview

This convention gives every README the same structure, for three reasons:

- **So readers know where to look.** The same sections, in the same order, answer the same questions in every README.
- **So READMEs relate to one another.** A README in a subdirectory builds on the one above it and states only what's different, so a repository's READMEs read as one agreement rather than several unconnected ones.
- **So the rules are applied consistently.** The sections come from the [working agreement](../../../working-agreements.md), so every README makes space for the same things.

The reasoning follows Readme Driven Development: write the README first, as the place where a project's problem and approach are worked out before the work begins, and where they can be argued over and revised.[^rdd] The sections themselves come from the working agreement. No established standard for the structure of a README was found.

## Problem

READMEs are usually written without any common structure. Each is shaped by whoever wrote it, so two READMEs in the same repository may have little to do with each other, and one in a subdirectory rarely says how it relates to the one above it. Where a project does have rules for them, they're applied unevenly from one README to the next. A reader has to learn each one from scratch. This is the [git problem](../../#problem) in one element: nobody says what a README is for, so each one is left to whoever writes it, and the agreements a repository's work depends on end up hard to find, or missing altogether.

## Scope

In scope is every README in a repository, at the top level and in any directory below it. What a contributor needs to know about making changes is out of scope: that belongs in a `CONTRIBUTING.md`. So is licensing, which isn't settled yet.

A README stays largely free-form within its sections. Machine-readable structure, such as a block of metadata a tool could read, is out of scope for now. If one proves useful, it can come in a later version.

## Sections

Every README uses these six sections, in this order, under these headings. Any other content a README needs goes wherever it fits logically, under headings of its own.

A README describes what stays true as the work grows. Lists of what currently exists are left to the repository itself, so the README doesn't need updating every time something is added.

### Overview

What the thing is and what it does, enough for a reader to know what they're looking at before anything else.

### Problem

Why it exists, stated completely, so someone landing on this README understands it without reading anything else. Where it answers part of a problem stated elsewhere, it says so and links there.

### Scope

What's covered, and what isn't. An ongoing agreement has no "done", so what's in and out is the only bound it has.

### Roles

The roles the work involves, and what each is responsible for: making changes, and keeping it working, including with what capacity. Where it describes contributors, it links to `CONTRIBUTING.md`, even before that file exists. A link to a missing file marks an agreement still to be written.

A starting point:

> I maintain this. I decide what's accepted, and I keep the current version working, in the time I have for it. Contributors propose changes, as described in `CONTRIBUTING.md`. Users rely on it, and tell me when it doesn't hold up. If you see your role differently, say so.

### Risks

What could go wrong in relying on it, and the assumptions it rests on. An assumption that turns out to be wrong is a risk, so the two are kept together.

A starting point:

> I haven't recorded any risks beyond what's here. If you see one, I'd rather hear it than not.

### Status

The current state, and a line saying which version of this convention the README follows.

A starting point:

> Active. This README follows [git/readmes/1](https://github.com/wfordwfu/conventions/tree/main/git/readmes/1).

## Nested READMEs

A README applies to its directory and everything below it, and the closest README to the work takes precedence. A README in a subdirectory includes only the sections that differ for its own part of the repository. Usually that's Overview, Problem and Scope. Any section it leaves out is inherited from the README above it.

A repository's top-level README includes all six sections, written out in full, even where they match the starting points here. Inheritance is useful lower down, but a reader arriving at a repository shouldn't have to follow links to find out what it agrees to.

## Risks

Inheritance makes a nested README harder to read on its own, which is why the top-level README always writes everything out. There's no automated check yet, so nothing confirms that a README follows this convention beyond reading it.

## Status

Active. This README follows [git/readmes/1](https://github.com/wfordwfu/conventions/tree/main/git/readmes/1).

## References

Each source is noted where it's used, and listed in full below.

[^rdd]: Tom Preston-Werner, ["Readme Driven Development"](https://tom.preston-werner.com/2010/08/23/readme-driven-development.html), 23 August 2010.
