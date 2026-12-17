# Docs

Short guides to the template's building blocks. Each page covers what a package is for, how to use it and the rules it follows.

| Page                       | Package                         | What it covers                                                |
| -------------------------- | ------------------------------- | ------------------------------------------------------------- |
| [layout.md](layout.md)     | -                               | Directory layout, tooling, `just` recipes                     |
| [config.md](config.md)     | `pkg/config`, `internal/config` | Typed settings from the environment and `.env`                |
| [apperr.md](apperr.md)     | `pkg/apperr`                    | Application errors: kinds, user messages, field errors        |
| [validate.md](validate.md) | `pkg/validate`                  | Input validation builders, nesting with dot paths             |

Keep these pages short and up to date with the code: when you change a package's API, update its page in the same commit.
