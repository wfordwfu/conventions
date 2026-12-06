# conventions

How I work, written down with the sources I follow. It holds the conventions I actually use, the defaults and examples that go with them, and links to the specifications behind them, so anyone reading my work can see what I'm following and check it for themselves.

This isn't a finished set of rules. It grows as real work proves something out, and anything here can change. Ideas and next steps are tracked as [issues](https://github.com/wfordwfu/conventions/issues) until they're in use.

Where an established convention exists, I follow it rather than invent my own. Where I couldn't find one, I say so.

## Principles in use

- **Degrade gracefully.** When something optional is missing, I lose that feature, not the whole thing.
  Source: [graceful degradation](https://developer.mozilla.org/en-US/docs/Glossary/Graceful_degradation) and [progressive enhancement](https://developer.mozilla.org/en-US/docs/Glossary/Progressive_Enhancement) (MDN).
- **The most specific setting wins.** When defaults come from several places, a project's own settings override shared ones, which override my personal ones.
  Source: how [git layers its configuration](https://git-scm.com/docs/git-config#FILES).
- **Ask before broad or irreversible changes.** Tools say what they're about to do and wait for a yes.
  Source: "error prevention" in [Nielsen's usability heuristics](https://www.nngroup.com/articles/ten-usability-heuristics/).
- **Keep secrets out of shared places,** including lists of what's private.
  Source: [The Twelve-Factor App, III. Config](https://12factor.net/config); git's private [`info/exclude`](https://git-scm.com/docs/gitignore) file.
- **Keep configuration in standard locations.**
  Source: the [XDG Base Directory Specification](https://specifications.freedesktop.org/basedir-spec/latest/).

## Where these are applied

- [dotfiles](https://github.com/wfordwfu/dotfiles): my shell, editor and tool setup, with tests that check several of the principles above.

## Versions

Everything here that other work refers to, such as default lists, is versioned per folder with [Semantic Versioning](https://semver.org/spec/v2.0.0.html). The folder holds the major version (for example `git/commits/1/`), and is append-only:

- Adding an entry, or clarifying wording without changing meaning, stays in the same folder.
- Removing or renaming an entry, or changing what one means, is a new major version in a new folder.

So anything that links to a list can always be decoded: every entry it could have used is still there, with the same meaning.
