<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/brand/logo-dark.png">
  <img alt="thoughts" src="docs/brand/logo.png" width="360">
</picture>

Self-hosted retros in one container. Nobody sees your notes until everyone's
written theirs.

```bash
docker run -p 3000:3000 -v "$PWD/data:/data" ghcr.io/ellgreen/thoughts:2
```

![A retro in fifteen seconds: hidden notes, the reveal, grouping, voting, and the groups in order of votes](docs/screenshots/clip.gif)

The retro ends with actions, and the team's next one opens with them. SQLite
is inside the image, so there's nothing else to run.

## What it does

- **Reflect, group, vote, discuss.** Notes stay hidden, author and all,
  until everyone moves on. Then they're grouped by dragging, by picking one
  up and putting it down, or by keyboard, and voted on with votes that stack
  like dot stickers. Discussion takes the groups in order of votes. One bar
  at the top holds what the room shares; a dock at the bottom holds what's
  yours.
- **Actions that don't get lost.** A team's next retro opens with what the
  last one left unfinished: tick it off, carry it over or drop it. They can
  be posted to Slack or Teams, with a reminder the day before they're due.
- **Start before the meeting.** Give a retro a start time and share the link,
  and people can write when it suits them. A one-click check-in shows how the
  team is feeling, as an average only.
- **Remember what came up.** While discussing, a group says when the team's
  earlier retros had the same theme, and what was done about it.
- **A summary to finish on.** What mattered and who's doing what, on one page
  to print or share by link. Notes stay in the retro.
- **Run the room together.** A shared timer, an "I'm done" count, and a
  spotlight that brings everyone to the group being discussed. There's no
  host: anyone can do anything.
- **Keys for the common things.** `n` to write, `[` `]` between stages,
  `d` when you're done, `a` for an action, `t` for the timer. `?` lists
  them, `⌘K` finds anything else.
- **Sign in your way.** With just a name (the default, as in v1), your
  directory over LDAP with no service account, or any OpenID Connect
  provider.
- **AI if you want it.** Columns for a theme, suggested groups and names,
  drafted actions and a recap, from Anthropic, OpenAI, any OpenAI-compatible
  server, or GitHub Copilot. Suggestions change nothing until someone applies
  them, and the model never sees who wrote what.
- **Markdown export**, GIFs and images on notes, light and dark.

| | |
|---|---|
| ![Discussing, with the most-voted group in the spotlight](docs/screenshots/discuss.png) | ![The same retro in dark mode](docs/screenshots/discuss-dark.png) |
| ![Reflecting: other people's notes are hidden](docs/screenshots/reflect.png) | ![Voting: each vote lands as a stamp, and the dock counts what's left](docs/screenshots/vote.png) |

## Run it

Start it with the command at the top, then open <http://localhost:3000>.
Everything thoughts keeps is in
`/data/thoughts.sqlite`; back up that file.

Binaries for Linux, macOS and Windows are on the
[releases page](https://github.com/ellgreen/thoughts/releases) if you'd rather
not use Docker.

To let strangers try it, [demo mode](docs/demo.md) gives each visitor a sample
retro of their own with simulated teammates.

### Upgrading from v1

Change the tag to `2` and restart. v2 copies your v1 database, converts it in
one go, and keeps your links and sessions working.
[docs/upgrading.md](docs/upgrading.md) has the details, and how to go back.

## Settings

All settings are environment variables. The common ones:

| Variable | Default | |
|---|---|---|
| `THOUGHTS_ADDRESS` | `localhost:3000` (`:3000` in Docker) | Where to listen |
| `THOUGHTS_DATA_PATH` | `./data` (`/data` in Docker) | Where the database lives |
| `THOUGHTS_TLS_CERT_PATH`, `THOUGHTS_TLS_KEY_PATH` | unset | Serve HTTPS directly |
| `THOUGHTS_AUTH` | `name` | Ways to sign in: any of `name`, `ldap`, `oidc`, in order |
| `THOUGHTS_PUBLIC_URL` | unset | Where people open thoughts; needed for OIDC, and for links in Slack, Teams and link previews |
| `THOUGHTS_AI_DRIVER` | unset | `anthropic`, `openai`, `openai-compatible` or `copilot` |
| `THOUGHTS_GIF_API_KEY` | unset | Turns on GIF search ([Klipy](https://klipy.com/developers) by default; `THOUGHTS_GIF_PROVIDER=giphy` for Giphy). Pasting an image link works without it |
| `THOUGHTS_LOG_FORMAT` | `text` (`json` in Docker) | |

More in [docs/sign-in.md](docs/sign-in.md) (LDAP, OIDC),
[docs/ai.md](docs/ai.md) (AI drivers and what the model sees) and
[docs/chat.md](docs/chat.md) (Slack and Teams).

## Develop

You need Go, Node and pnpm, and [Task](https://taskfile.dev).

```bash
task dev           # the API on :3000, rebuilt on change
pnpm --dir ui dev  # the UI on :5173, proxying to the API
task check         # everything CI runs
```

[CLAUDE.md](CLAUDE.md) describes how the code is laid out and the rules it
follows; [docs/](docs) holds the design, decisions and roadmap.

## Licence

GPL-3.0. See [COPYING](COPYING).
