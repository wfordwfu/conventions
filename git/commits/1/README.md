# Commits

Commit messages following [Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/). The first line of each commit says what kind of change it is and what it touches, in a fixed shape, so history can be read at a glance. Why commits carry the lasting record of the work is set out in [`git`](../../).

```
type(scope): description

body

footer(s)
```

- **type:** what kind of change this is, from a fixed list. The defaults are in [`types.yml`](types.yml), each with a description and the convention it comes from. The type must exist in that list, or, if the commit has a `commits-types` footer, in the list it links to instead.
- **scope** (optional): which part of the project it touches. Scopes are specific to each project, so each project keeps its own list.
- **description:** a short summary of the change, in the imperative ("add", "fix", not "added", "fixes").
- **body** (optional): a longer explanation, for when the description alone isn't enough. It starts after a blank line.
- **footer(s):** `key: value` lines at the end, after a blank line. Footers are [git trailers](https://git-scm.com/docs/git-interpret-trailers): each is a word token (with `-` in place of spaces), followed by `: ` and a value. Every commit has at least the `commits-convention` footer.
  - `commits-convention`: a link to the version of this convention the commit follows, this folder, so anyone can read the rules and look up what the type means.
  - `commits-types` (optional): a link to a different type list, for a project that replaces the defaults with its own.

For example:

```
fix(zsh): guard brew completions when brew is missing

commits-convention: https://github.com/wfordwfu/conventions/tree/main/git/commits/1
```

Some messages are written by git itself rather than by a person. They're left as git writes them, with no type or footers, and the check lets them through:

- **Merge commits**, such as `Merge branch 'main' of …`, `Merge remote-tracking branch 'origin/main'` or `Merge pull request #12 from …`.
- **`fixup!`, `squash!` and `amend!` commits**, which mark changes to fold into an earlier commit (`git commit --fixup`, then `git rebase --autosquash`). They're folded in before pushing, so they don't stay in shared history.

These follow the defaults of [commitlint](https://github.com/conventional-changelog/commitlint/blob/master/@commitlint/is-ignored/src/defaults.ts), a widely used Conventional Commits checker. Unlike commitlint, revert commits are checked: git opens the editor for them, so they can use the `revert` type.

This folder is version 1 of the commit convention, versioned as described in the [top-level README](../../../README.md#versions).
