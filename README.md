<p align="center"><img src="web/static/icon.svg" width="72" alt="Majordomo logo"></p>
<h1 align="center">Majordomo: OpenJarvis alternative in Go</h1>
<p align="center">A self-hosted, local-first personal AI assistant with a private library, daily briefings and an energy and cost ledger.<br>Full source code: public site, user panel, team roles, billing, support desk and admin.</p>

![Majordomo Today page](docs/screenshots/dashboard.jpg)

## What it does

Majordomo answers from your own documents, keeps the task list and prepares a morning briefing. Register the computers that run your models and it will use them before any cloud service.

- **Local-first routing**: each assistant is set to local first, local only or cloud first
- **Model nodes** with health checks every two minutes, priorities and automatic fallback
- **Ledger** with node, time, tokens, estimated energy and cost for every request
- **Private library** with ranked full-text search (BM25) and answers that name the document
- **Tasks** you can manage by hand, through the API or in plain words: “Remind me to call the supplier tomorrow”
- **Briefings** on a cron schedule with due tasks and RSS or Atom headlines
- **Assistants** with their own instructions, tools and routing rule
- **History** with every step, tool input and output

## Screenshots

| Ask | Ledger |
| --- | --- |
| ![Questions and answers](docs/screenshots/ask.jpg) | ![Energy and cost ledger](docs/screenshots/ledger.jpg) |

| Tasks | Briefings |
| --- | --- |
| ![Tasks](docs/screenshots/tasks.jpg) | ![Briefings](docs/screenshots/briefings.jpg) |

| Library | Assistant |
| --- | --- |
| ![Library document](docs/screenshots/library.jpg) | ![Assistant settings](docs/screenshots/assistant.jpg) |

| Public site | Mobile |
| --- | --- |
| ![Home page](docs/screenshots/home.jpg) | <img src="docs/screenshots/mobile.jpg" width="260" alt="Mobile Today page"> |

## Use your own hardware

Start the server with `ALLOW_PRIVATE_NETWORK=true`, then add a node under **Model nodes**. For Ollama on the same machine:

| Field | Value |
| --- | --- |
| Place | Local |
| Endpoint | `http://127.0.0.1:11434/v1` |
| Model | the name shown by `ollama list` |
| Power while answering | your computer's draw in watts |

An assistant set to **local only** stops with a clear message when no local node is healthy. It never switches to the cloud.

Energy is an estimate: node watts multiplied by run time.

## API example

```bash
curl -X POST http://127.0.0.1:8080/api/v1/runs \
  -H "Authorization: Bearer $API_KEY" \
  -d '{"goal": "What is the hotel limit per night?"}'
```

## Business features in every workspace

| Area | What is included |
| --- | --- |
| Public site | Home, features, pricing, about, FAQ, blog, contact, status, API docs, terms, privacy, sitemap |
| Accounts | Sign-up, sign-in, password reset, device list, rate limits |
| Teams | Several workspaces per user, email invitations, seat limits |
| Billing | Plans with enforced limits, invoices, manual payment approval, Stripe Checkout with signed webhooks |
| Support | Ticket threads between customers and staff |
| API | REST API, scoped keys (read-only or read and write), 120 requests a minute per key |
| Data | Search, filters and CSV export in every module |
| Administration | Users, workspaces, invoices, support desk, messages, blog, email log, audit log, settings |
| Live updates | Notifications and run progress over server-sent events |

## Roles

| Role | Access |
| --- | --- |
| Owner | Everything in the workspace, including plan and payments |
| Manager | Team, API keys, model connection, activity log, all modules |
| Editor | Create and change records, start work |
| Viewer | Read and export |
| Support (platform) | Users and workspaces (read), tickets, contact messages |
| Administrator (platform) | The whole installation |

## Quick start

You need Go 1.27 or newer, or Docker.

```bash
git clone https://github.com/imranbru99/openjarvis-alternative-source-code.git
cd openjarvis-alternative-source-code
go run . -demo
```

Open http://127.0.0.1:8080 and sign in with `owner@demo.test` and `demo-pass-2026`. The same password works for `admin@`, `support@`, `manager@`, `editor@` and `viewer@demo.test`. The `-demo` flag is for local testing only.

### Production

```bash
cp .env.example .env
# set BASE_URL, ADMIN_EMAIL and ADMIN_PASSWORD in .env
docker compose up -d --build
```

Put a reverse proxy with HTTPS in front of port 8080 and set `TRUST_PROXY=true` in `.env`, so that limits count each visitor and not the proxy. The proxy has to add the visitor's address to `X-Forwarded-For`, and port 8080 should be reachable only through it. Back up the `data` volume: it holds the database and the encryption key.

## Connecting a language model

Without a model, a built-in rule-based planner handles links, arithmetic, Wikipedia lookups, dates and saved facts. For open-ended work, connect any OpenAI-compatible endpoint: OpenAI, OpenRouter, Groq, vLLM, LM Studio or Ollama. Set it for the whole server with `LLM_BASE_URL`, `LLM_API_KEY` and `LLM_MODEL`, or per workspace under **Settings**. Keys are stored encrypted with AES-GCM.

To let workspaces use a model on a private address, set `ALLOW_PRIVATE_NETWORK=true`. It is off by default so that users cannot reach your internal network.

## Technology

- Go with the standard library HTTP server, router and templates
- SQLite in WAL mode through a pure Go driver, so there is no CGO and no separate database
- Server-rendered pages with a small amount of plain JavaScript, no front-end build step
- One binary with every template and asset embedded
- PBKDF2 password hashing, cross-origin request protection, content security policy, private-address blocking for outgoing requests

```
main.go              start-up and shutdown
internal/platform    accounts, roles, billing, support, administration, module engine
internal/agent       model client, tools, built-in planner
internal/runner      queue, live steps, files, cron
internal/app         product modules
web                  templates, styles, scripts
```

Run the checks with `go vet ./... && go test ./...`.

## Known limits

- One server process per database. SQLite suits small and medium teams, not multi-server clusters.
- Paid plans last one month and are renewed by a new payment. There is no automatic card renewal.
- Stripe and email need your own accounts and keys. Test them with your credentials before launch.
- The terms and privacy pages are templates and need legal review.

## License

[MIT](LICENSE)

## Notice

Majordomo is an independent project with its own code and design. It is not affiliated with, endorsed by or derived from OpenJarvis. That name is used only to describe the kind of software this is an alternative to.

## Contact

Built and maintained by **Imran Ahmed**. For custom development, installation, integrations or a tailored version of this project:

- Contact: https://imrandev.bd/contact
- Website: https://imrandev.bd
- GitHub: https://github.com/imranbru99
