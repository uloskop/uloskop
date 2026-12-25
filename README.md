# Úloskop

[English](README.en.md)

Otevřená solární váha pod úl, kterou si postavíte sami: každých 15 minut změří hmotnost úlu a pošle ji
přes Wi-Fi na server, kde uvidíte graf a data si stáhnete jako CSV.

![Úl na váze se solárním panelem](web/public/img/hero.webp)

> **Váha je v rané fázi vývoje.** Zatím jsme ji zkoušeli krátce a jen uvnitř. Dlouhodobý provoz venku se solárním panelem a teploměry ještě ověřený není, proto počítejte s možnými chybami. Stavíte a používáte ji na vlastní odpovědnost. Za případné škody neodpovídáme v rozsahu, v jakém to zákon dovoluje.

## Co je v repozitáři

| Složka | Obsah |
|---|---|
| `web/public/navod/` | montážní návod (HTML a PDF) |
| `scripts/stavebnice/` | zdroj obrázkového návodu `/navod/stavebnice/`: kroky a 3D modely. Po úpravě `bun install` ve `web/`, `bun scripts/stavebnice/build.ts` a `bash scripts/build-manual-pdf.sh`. |
| `firmware/` | firmware pro desku LaskaKit Meteo Mini (ESP32-C3) |
| `web/public/flash/` | instalátor firmwaru a nastavení váhy z prohlížeče |
| `backend/` | server v Go: účty, příjem měření, grafy, export CSV, sdílení |
| `web/` | web v Nuxtu a shadcn-vue: úvodní stránka a aplikace |

## Spuštění na vlastním serveru

Potřebujete Docker a reverzní proxy s HTTPS před kontejnerem (instalátor firmwaru
funguje jen přes HTTPS, váha důvěřuje certifikátům Let's Encrypt).

```sh
PUBLIC_URL=https://vaha.example.cz RESEND_API_KEY=re_... docker compose up -d --build
```

| Proměnná | Výchozí | Význam |
|---|---|---|
| `PUBLIC_URL` | povinná | adresa webu bez lomítka na konci |
| `SITE_NAME` | `Úloskop` | název v e-mailech a na webu |
| `OPERATOR_NAME`, `OPERATOR_EMAIL` | prázdné | kdo server provozuje; zobrazí se na stránce Ochrana údajů (povinné podle GDPR, nastavte před zveřejněním). Na tento e-mail také přijde upozornění, když se za den odešle polovina povolených e-mailů |
| `REPO_URL` | `https://github.com/uloskop/uloskop` | odkaz na zdrojový kód v patičce |
| `RESEND_API_KEY` | prázdné | klíč služby [Resend](https://resend.com) pro ověřovací e-maily; bez něj se e-maily jen vypisují do logu |
| `MAIL_FROM` | `Úloskop <uloskop@jan-kadlec.cz>` | odesílatel, doména musí být v Resendu ověřená |
| `MAIL_DAILY_LIMIT` | `100` | kolik e-mailů smí odejít za den (100 = bezplatný tarif Resendu). Registrace smí použít nejvýš 70 %, zbytek zůstává pro obnovu hesla |
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | prázdné | zapne přihlášení přes Google; OAuth klient typu Web application s návratovou adresou `PUBLIC_URL` + `/api/v1/auth/google/callback` |
| `UMAMI_URL`, `UMAMI_WEBSITE_ID` | prázdné | počítání návštěv ve vlastním [Umami](https://umami.is), bez cookies; bez nich se nic neměří |
| `MAX_SCALES_PER_USER` | `10` | limit vah na účet |
| `TRUST_PROXY` | `1` v Dockeru | počet vlastních proxy před serverem; IP adresa klienta je tolikátý záznam `X-Forwarded-For` zprava (s Cloudflare před Traefikem nastavte `2`) |

Data jsou v jednom souboru SQLite ve svazku `uloskop-data` (`/data/uloskop.db`). Server každý den uloží kopii do `/data/backups` a drží jich sedm. Jsou na stejném disku, proto je kopírujte i jinam.

## Vývoj

```sh
cd backend && go test ./... && go run .        # API na :8000, e-maily do logu
cd web && bun install && bun run dev             # web na :3000, /api jde na :8000
cd web && bun run generate                        # statický web, který server podává
scripts/build-manual-pdf.sh                    # po úpravě návodu znovu vytvoří PDF
firmware/build.sh                              # přeloží firmware (arduino-cli)
```

## Licence

MIT.

Výjimka: `web/public/navod/meteo-mini-*.svg` (a deska Meteo Mini na obrázcích ve `web/public/navod/stavebnice/img/`) jsou kresby z [chiptron.cz](https://chiptron.cz/pinouty/laskakit-meteo-mini-pinout/), [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/deed.cs), upraveno.
