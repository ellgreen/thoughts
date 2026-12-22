# Demo mode

`THOUGHTS_DEMO=true` turns an install into a public try-it-out. A visitor
presses one button and is in a sample retro of their own with Priya, Sam and
Jo, who are simulated: they write hidden notes, say they're done, reveal,
group, vote and react as the visitor moves through the stages. They use the
same commands as real people, so what a visitor sees is the real thing.

It's for showing thoughts to strangers. Don't turn it on for a team.

## What's different

- Each visitor can only open their own retro. There are no lists, teams, tags
  or other ways to sign in.
- AI, GIF search and images on notes are off, whatever else is configured.
- The summary works, but can't be shared by link. There's no posting to chat.
- A retro is deleted an hour after it's started, or when the visitor leaves
  after that. Three hours is the most anyone gets.
- Simulated people stop when nobody has the retro open.
- If a visitor only watches, a teammate reveals the notes about 25 seconds
  after they arrive. Once they've started writing, it's 45.

## It won't start on real data

Demo mode deletes retros, so it checks the database first and refuses to start
if it finds anyone, any retro or any team that demo mode didn't make, or a v1
database. Give it an empty directory. When it refuses, it leaves your data as
it was.

## Settings

| Variable | Default | |
|---|---|---|
| `THOUGHTS_DEMO` | `false` | Turn demo mode on |
| `THOUGHTS_DEMO_PROXIES` | `0` | How many reverse proxies are in front |

## Limits

- One address can start five demos at once, then one a minute. IPv6 addresses
  are limited by /64.
- 200 demos at a time. When they're all taken, any that nobody is in and that
  are over five minutes old make way.
- Six tabs, and 1,500 changes, for each demo.

The first limit needs the visitor's address. Behind a reverse proxy, every
request comes from the proxy, so without `THOUGHTS_DEMO_PROXIES` all visitors
share one allowance and most are turned away. Set it to the number of proxies
in front: thoughts then reads that many entries from the right of
`X-Forwarded-For`, which are the ones your proxies added. Don't set it higher
than the real number, or visitors can make up an address. Port 3000 must only
be reachable through the proxy.

There is no limit on plain page loads. Put a CDN or your proxy's own rate
limit in front if you expect a rush.

## Hosting one

This needs a machine with ports 80 and 443 open and a name pointing at it.
Caddy gets the certificate by itself.

```yaml
services:
  thoughts:
    image: ghcr.io/ellgreen/thoughts:2
    restart: unless-stopped
    environment:
      THOUGHTS_DEMO: "true"
      THOUGHTS_DEMO_PROXIES: "1"
    tmpfs:
      - /data
    mem_limit: 512m
    cpus: 1

  caddy:
    image: caddy:2
    restart: unless-stopped
    command: caddy reverse-proxy --from demo.example.com --to thoughts:3000
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - caddy:/data

volumes:
  caddy:
```

`/data` is in memory, so a restart clears every demo. Change
`demo.example.com` to your own name, then `docker compose up -d`.
