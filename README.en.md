# Úloskop

[Česky](README.md)

An open solar beehive scale that you build yourself. Every 15 minutes it measures the weight of the hive and
sends it over Wi-Fi to a server, where you see a chart and can download the data as CSV.

![A beehive on the scale with a solar panel](web/public/img/hero.webp)

> **The scale is in early development.** So far we have tested it only briefly and only indoors. Long-term use outdoors with the solar panel and thermometers is not proven yet, so expect possible faults. You build and use it at your own risk. To the extent the law allows, we are not liable for any damage.

Website, manual and free data storage: [uloskop.cz/en](https://uloskop.cz/en/)

The code comments are in English; the serial console of the firmware answers in Czech.

## Run your own server

You need Docker and a reverse proxy with HTTPS in front of the container (the firmware installer works only
over HTTPS, and the scale trusts Let's Encrypt certificates).

```sh
PUBLIC_URL=https://scale.example.com RESEND_API_KEY=re_... docker compose up -d --build
```

| Variable | Default | Meaning |
|---|---|---|
| `PUBLIC_URL` | required | address of the website, without a trailing slash |
| `SITE_NAME` | `Úloskop` | name used in e-mails and on the website |
| `OPERATOR_NAME`, `OPERATOR_EMAIL` | empty | who runs the server; shown on the Privacy page (required by the GDPR, set it before you go public). This address also gets a warning when half of the daily e-mails are used |
| `REPO_URL` | `https://github.com/uloskop/uloskop` | source code link in the footer |
| `RESEND_API_KEY` | empty | key for [Resend](https://resend.com), which sends the account e-mails; without it, e-mails are only written to the log |
| `MAIL_FROM` | `Úloskop <uloskop@jan-kadlec.cz>` | sender; the domain must be verified in Resend |
| `MAIL_DAILY_LIMIT` | `100` | e-mails allowed per day (100 = the free Resend plan). Sign-ups may use at most 70 % of it, the rest is kept for password resets |
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | empty | turns on Google sign-in; an OAuth client of type Web application with the redirect address `PUBLIC_URL` + `/api/v1/auth/google/callback` |
| `UMAMI_URL`, `UMAMI_WEBSITE_ID` | empty | counts visits in your own [Umami](https://umami.is), without cookies; nothing is measured without them |
| `MAX_SCALES_PER_USER` | `10` | scales allowed per account |
| `TRUST_PROXY` | `1` in Docker | number of your own proxies in front of the server; the client IP is that many entries from the right in `X-Forwarded-For` (with Cloudflare in front of Traefik, set `2`) |

All data is in one SQLite file in the `uloskop-data` volume (`/data/uloskop.db`). The server saves a daily copy to `/data/backups` and keeps seven. They are on the same disk, so copy them somewhere else too.

## Development

See the commands in the [Czech README](README.md#vývoj).

## License

MIT, except `web/public/navod/meteo-mini-*.svg`, `web/public/en/manual/meteo-mini-pinout.svg` and the Meteo Mini board in the
pictures of the picture manual. Those are drawings from [chiptron.cz](https://chiptron.cz/pinouty/laskakit-meteo-mini-pinout/), [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), modified.
