# git

Conventions for keeping the record of work in the repository itself.

## Overview

In these conventions, the repository is the system of record for the work done in it. Everything needed to understand what was agreed, what was done and why is kept in the repository, written so that it can be understood without any other tool.

Forges, trackers and email are working spaces. Agreements are worked out there, and that's fine, but the final version is written into the repository, and the working space points to the record rather than the record depending on it.

A well-structured repository doesn't need a forge. A forge adds hosting, automation and a web interface. It has also replaced git's own features for collaboration and review with versions of its own, which keep the record in the forge rather than in the repository.[^torvalds] Collaboration, review and the record don't depend on a forge. Git was designed to work without a central service, and it already has what's needed:

- **Proposing a change.** `git format-patch` turns commits into patch files, each carrying its commit message, so a change and the reasons for it travel together. `git send-email` sends them to whoever needs to review them.
- **Accepting a change.** `git am` applies those patches with their authors and messages intact, so the record arrives with the change.
- **Asking for changes to be pulled.** `git request-pull` summarizes the changes between two points in history, and where to fetch them from, for someone else to pull.[^git-docs]

The Pro Git book describes the workflows these make possible, from a single maintainer accepting contributions to layers of maintainers passing changes up to one who integrates them.[^progit] And this isn't theoretical. The Linux kernel, one of the largest software projects in the world, is developed this way: changes are sent to mailing lists as patches, reviewed in replies, and applied with git, with the review recorded in the commit itself through trailers such as `Reviewed-by` and `Acked-by`.[^kernel]

Each element of the repository holds a part of the record:

- **Commits** record each piece of work: what changed, and the final version of what was agreed for it.
- **READMEs** record the ongoing agreement that the work happens within.
- **Issues** are where agreements are drafted before they're recorded.

How each element does this is set out in its own convention.

## Problem

The record of work is part of the shared resource described in the [root README](../README.md#problem), and the responsibility for keeping it is rarely stated.

Every piece of work leaves a record of what was agreed, what was done and why, and that record needs a home. Git provides what could hold it, in commits, history and files, but it says nothing about what they're for. That's usually left for each person to work out, and forges have filled the gap by making themselves part of the record: requests, reviews and decisions held in their own systems, with the repository pointing back to them. The record ends up split between a tool that travels and a service that doesn't, and the repository is only as portable as the part of the record it actually contains.

## Scope

In scope is anything that lives in the repository or travels with it, and how the working versions kept in other tools map onto it. The tools themselves are out of scope: no particular forge, tracker or host is assumed.

## Risks

Tools that squash or rewrite history when work is accepted can lose the record. Where that's another project's process, theirs governs, and the record is only as durable as they choose to make it.

## Status

Active, and growing as conventions are added. This README follows [git/readmes/1](git/readmes/1/).

## References

Each source is noted where it's used, and listed in full below.

[^torvalds]: Linus Torvalds, comment on a GitHub pull request, May 2012, explaining that git has its own pull-request module, which GitHub "decided to replace … with their own totally inferior version." Reproduced in ["Linus Torvald's Views on Why GitHub Sucks"](https://www.linuxtoday.com/developer/linus-torvalds-views-on-why-github-sucks), *Linux Today*.
[^git-docs]: Git documentation: [git format-patch](https://git-scm.com/docs/git-format-patch), [git send-email](https://git-scm.com/docs/git-send-email), [git am](https://git-scm.com/docs/git-am) and [git request-pull](https://git-scm.com/docs/git-request-pull).
[^progit]: Scott Chacon and Ben Straub, ["Distributed Git,"](https://git-scm.com/book/en/v2/Distributed-Git-Distributed-Workflows) chapter 5 of *Pro Git*, 2nd edition. Apress, 2014.
[^kernel]: The Linux kernel documentation, ["Submitting patches: the essential guide to getting your code into the kernel."](https://www.kernel.org/doc/html/latest/process/submitting-patches.html)
