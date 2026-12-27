# AI developer-tool market scan, 2026-12-27

## Snapshot

The local ranking refresh completed at 06:00 UTC on 2026-12-27. It recorded 100 repositories and added one daily star-history row. The updater reported no active entry beyond the six-month maintenance limit. It still flagged `github/copilot.vim` for review because its last push was 137 days before the refresh.

## Candidate review

The [HotRepo daily list](https://hotrepo.ai/) showed these gains at 05:30 UTC:

| Repository | Daily gain | Decision |
| --- | ---: | --- |
| [Reverse API Engineer](https://github.com/kalil0321/reverse-api-engineer) | +1,380 | Add. It uses captured browser traffic and an AI agent to produce typed API clients. The project is an active developer tool and has an MIT license. |
| [Future AGI](https://github.com/future-agi/future-agi) | +906 | Add. It is an active, self-hostable platform for agent tracing, evaluation, and simulation. The repository uses Apache-2.0. |
| [OpenUI](https://github.com/thesysdev/openui) | +938 | Exclude. Its primary product is a generative-UI framework and runtime. The list excludes frameworks and libraries that developers import as building blocks. |
| [UI UX Pro Max Skill](https://github.com/nextlevelbuilder/ui-ux-pro-max-skill) | +1,299 | Exclude. It is a skill collection. The list excludes prompt and skill collections. |

The daily gains are discovery signals. They do not establish quality or continued adoption. The two additions pass the list's product scope, maintenance, and 1,000-star rules. The refresh recorded 13,217 stars for Reverse API Engineer and 6,606 for Future AGI.

## Maintenance changes

Removed `Aider-AI/aider` and `Pythagora-io/gpt-pilot`. Their last pushes were 218 and 191 days before the refresh. Both exceeded the documented six-month maintenance limit. Their older star history remains in `data/history.jsonl` until normal retention removes it.

The list remains at 100 entries. `make test` passes. The update uses GitHub's public repository metadata. It does not run a model or capture a website.
