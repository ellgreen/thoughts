# Slack and Teams

A team can post its actions to one Slack or Microsoft Teams channel. Only
actions are posted: what, who, when, and which retro. Notes and who wrote
them never leave thoughts.

## Connect a team

1. Make an incoming webhook for the channel:
   - **Slack:** create a Slack app, turn on incoming webhooks and add one to
     the channel. Its address starts `https://hooks.slack.com/services/`.
   - **Teams:** in the Workflows app, use the template that posts to a channel
     when a webhook request is received. Its address is on
     `api.powerplatform.com` or `logic.azure.com`. Older connector addresses
     (`webhook.office.com`) aren't accepted. If the test is refused, check the
     workflow lets anyone trigger it.
2. Paste the address on the team's page, then send a test.

Anyone who can sign in can connect or disconnect a team, as with everything
else in thoughts. The saved address is never shown again, only which service
it's for.

## What gets posted

- **A retro's open actions**, when someone presses "Post to Slack" (or Teams)
  while discussing. The board then says when they were last posted. If two
  people press at once, one message is sent.
- **A reminder the day before actions are due**, at 9:00 or as soon after as
  thoughts is running. Each team gets at most one a day. If it can't be
  delivered it isn't retried, and the server log says so. Actions from
  unlisted retros are left out.

9:00 and "tomorrow" are in the server's time zone, which is UTC in Docker
unless you set `TZ`, such as `TZ=Europe/London`.

Messages show up to 20 actions, then how many more there are.

## Settings

| Variable | Example | |
|---|---|---|
| `THOUGHTS_PUBLIC_URL` | `https://thoughts.example.com` | Adds a link back to the retro or team. Without it, messages have no link. |
| `THOUGHTS_CHAT_HOSTS` | `slack:chat.example.com,teams:*.logic.azure.us` | More hosts to allow, each with the format it takes: `slack:` or `teams:`. Include the port if it isn't 443. |

thoughts only posts to Slack's and Teams' own webhook hosts and the ones you
list, only over HTTPS, and never follows a redirect. Without that, anyone
signed in could aim the server at something on your network. Listing a host
lets everyone who can sign in send requests to any path on it. If thoughts
reaches the internet through a proxy, set `HTTPS_PROXY`.

## Checking it against the real thing

```bash
THOUGHTS_CHAT_LIVE_TEST=https://hooks.slack.com/services/... go test -run Live ./internal/chat/
```

This posts a message full of attempted mentions. Nobody should be notified.
