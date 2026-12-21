# e-profile

Charlie Aprilianto's profile site.

| Path | Holds |
|---|---|
| `portfolio/` | The backend: a [plaguin](https://github.com/chaanto/plaguin) app with the content, contact messages, photo and their backoffice |
| `web/` | The site, in SvelteKit: the page, the contact form and both CVs as PDFs |

The site reads everything from the backend with a backend key. The key stays on the server.

Both expect a plaguin checkout beside this repo, at `../plaguin`.

## Run the site

Needs Node 26 and a running plaguin with the portfolio app. In its backoffice:

1. Set the owner's email in the app's settings, and the SMTP server in Settings › Email.
2. Offer the portfolio resources and routes to API keys.
3. Create a backend key that can read the content, inbox and photo, and send messages.

Copy `web/.env.example` to `web/.env` and fill it in. Then, in `web/`:

    npm install
    npx playwright install chromium
    npm run build
    node --env-file=.env build

Behind a proxy, two settings keep the hourly message limit counting guests and not the proxy:

- `ADDRESS_HEADER` for the site names the header that holds the guest's address.
- `http.trusted_proxies` in plaguin's config lists the site's address.

## Test

The Go tests write to the Postgres database they are given, so give them a throwaway one. In `portfolio/`:

    PLAGUIN_TEST_DSN='postgres://postgres@127.0.0.1:5439/portfolio_test?sslmode=disable' go test ./...

In `web/`:

    npm run check
    npm test
    npx playwright test

The browser tests build plaguin and the site, and start them on throwaway databases named
`portfolio_e2e_*`. They need Go, `psql`, Poppler (`pdftotext`) and a Postgres that lets `postgres`
in without a password on port 5439.
