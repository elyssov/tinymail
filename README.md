# TinyMail

**A free email relay for your custom domain — built on top of Gmail.**

TinyMail lets you send and receive mail at `you@yourdomain.com` without paying for
hosted email. Instead of running a full mail server (or paying ~$36/year for
Google Workspace, Fastmail, etc.), TinyMail glues a custom domain to a Gmail
account you already own — for **$0/month**.

> ⚠️ **Status: early / work in progress.** This repo currently holds the design,
> license, and a skeleton entry point. The relay itself is being written next.

---

## What it is

A tiny, self-hostable mail relay that bridges your custom domain and a normal
Gmail inbox:

- **Inbound:** mail sent to `you@yourdomain.com` is accepted by TinyMail and
  **forwarded** to your real Gmail address. You read it in Gmail like any other
  message.
- **Outbound:** you reply from Gmail using Gmail's **"Send mail as"** alias, and
  the message leaves through an SMTP relay so it arrives *from* `you@yourdomain.com`
  with valid SPF/DKIM alignment — not flagged as spoofed.

The result: a fully working custom-domain address, with Gmail's spam filtering,
search, mobile apps, and storage doing all the heavy lifting.

---

## How it works

```
                ┌─────────────────────────┐
   inbound      │                         │   forward
  someone  ───▶ │  MX: mail.yourdomain.com│ ──────────▶  your Gmail inbox
  emails you    │      (TinyMail relay)   │              (read normally)
                │                         │
                └─────────────────────────┘

                ┌─────────────────────────┐
   outbound     │   Gmail "Send mail as"  │   SMTP relay
  you reply ──▶ │   alias yourdomain.com  │ ──────────▶  recipient
  from Gmail    │                         │              (From: you@yourdomain.com)
                └─────────────────────────┘
```

1. **DNS** — point an `MX` record for your domain at the host running TinyMail,
   and publish `SPF`/`DKIM`/`DMARC` records so outbound mail authenticates.
2. **Inbound relay** — TinyMail listens on port 25, accepts mail for your
   domain, and re-injects it to your Gmail address (forwarding, with envelope
   rewriting so replies work).
3. **Outbound** — Gmail's *Settings → Accounts → Send mail as* is configured to
   send through TinyMail's authenticated SMTP submission port (587). Gmail signs
   you in once; from then on your alias is a normal "From" option.

---

## Why

Hosted email for a vanity domain is one of the last things you still pay a
subscription for. Google Workspace starts around **$36/year per user**;
Fastmail, Zoho (paid tiers), and others are similar.

But if you already have a free Gmail account, almost everything you need already
exists — you're really only missing two small pieces of plumbing: something to
**receive** mail for your domain and hand it to Gmail, and something to **send**
mail *as* your domain. TinyMail is exactly those two pieces, and nothing else.

- ✅ **$0/month** — no mailbox subscription.
- ✅ Keep using Gmail (web, mobile, search, spam filtering, storage).
- ✅ Real `you@yourdomain.com` identity for both send and receive.
- ✅ Self-hosted and auditable — your mail, your box.

### Trade-offs (honest version)
- You run a small always-on host with a clean IP / port 25 reachable (a cheap
  VPS works). Some residential ISPs and clouds block port 25.
- You manage your own `SPF` / `DKIM` / `DMARC` so outbound mail isn't marked as
  spam. TinyMail aims to make this turnkey, but DNS is still on you.
- This is plumbing, not a managed service — no SLA, no support desk. That's the
  deal you make for $0.

---

## Roadmap

- [ ] Inbound SMTP receiver (port 25) with per-domain accept rules
- [ ] Forward-to-Gmail with envelope/return-path rewriting
- [ ] Outbound submission relay (port 587, authenticated)
- [ ] DKIM signing + SPF/DMARC setup helper
- [ ] One-command setup + systemd unit
- [ ] Config file (`tinymail.yaml`) for domains and routes

---

## License

[MIT](./LICENSE) — do whatever you want, no warranty.
