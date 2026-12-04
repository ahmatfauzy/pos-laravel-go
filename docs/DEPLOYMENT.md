# Deployment and operations

This application is a Laravel for Go service with Inertia, React, TypeScript,
Tailwind CSS, and PostgreSQL. The Go server serves the production frontend
assets from `public/build`; the Vite development server is not needed in
production.

## Requirements

- Linux host with a Go toolchain compatible with `go.mod`.
- Bun and a Node.js version allowed by `package.json` (`22.18+`, `24.11+`, or
  `26+`) for building frontend assets.
- PostgreSQL reachable by the application.
- HTTPS termination at the deployment's reverse proxy/load balancer.

## Configure and build

1. Check out the release and create a private `.env` from `.env.example`.
2. Set `APP_ENV=production`, `APP_DEBUG=false`, the public `APP_URL`, and a
   unique `APP_KEY`. Generate a key with `laravel key:generate` (or the release
   binary's `key:generate` command) before serving traffic. Keep `.env` readable
   only by the service account; never commit it.
3. Set `DATABASE_URL` to the production PostgreSQL database. URL-encode special
   characters in the username or password. Use a dedicated database and
   credential with only the permissions the application needs.
4. Configure the production mail transport before enabling password resets.
   `.env.example` uses `MAIL_MAILER=log`; that writes mail to application logs
   and does not deliver reset links. Configure a supported real mail transport
   and sender address using the Laravel for Go mail configuration docs.
5. Build assets and the Go executable:

   ```sh
   bun install --frozen-lockfile
   bun run build
   go build -o pos .
   ```

   Keep `public/build` next to the executable and provide the release's `.env`
   to the process.

6. Run the forward migrations, then create the first business and owner account
   interactively. These commands are idempotent for completed migrations, but
   `pos:setup` intentionally refuses to run after any user exists:

   ```sh
   ./pos migrate
   ./pos pos:setup
   ```

7. Start the HTTP server and confirm `GET /up` returns a healthy response before
   routing public traffic to it:

   ```sh
   ./pos serve --host 127.0.0.1 --port 8000
   ```

Bind to loopback when a reverse proxy runs on the same host. If the proxy is
remote or a container boundary requires it, use a private network interface and
firewall that listener from public access. Configure the proxy to preserve the
original host and HTTPS scheme, serve `public/` static assets efficiently, and
forward application requests to the Go server. Do not expose the Go listener
directly to the public internet.

## Long-running processes

Run the web server, queue worker, and scheduler under a process supervisor such
as systemd. The repository's `bun run dev` command is for local development;
it starts Air, the development queue process, and Vite, so it is not a
production command.

- Web: `./pos serve --host 127.0.0.1 --port 8000`
- Queue worker: `./pos queue:work`
- Scheduler: `./pos schedule:work`

Use separate service units, a dedicated unprivileged account, automatic restart
on failure, and logs collected by the host's service manager. On deployment,
restart the queue worker so it loads the new release. Configure monitoring for
the web process, worker, scheduler, disk space, and PostgreSQL. The app's
health endpoint is `/up`.

The default environment selects database-backed sessions, cache, and queue.
Preserve their tables and use PostgreSQL backups for recovery. Set
`SESSION_ENCRYPT=true` for production and serve the application only over
HTTPS. Review the framework's session configuration for cookie options
supported by the installed Laravel for Go version before changing session
drivers or storage.

## External integrations

- Payment methods such as QRIS, bank transfer, and cards are recorded manually
  after the cashier verifies payment through the merchant's provider. The app
  does not authorize, settle, or verify electronic payments with a gateway and
  does not process provider webhooks. A recorded electronic tender is an
  operational record, not proof of settlement.
- Password reset links use the configured Laravel for Go mail transport. The
  development default is `MAIL_MAILER=log`; production delivery requires a
  supported mail transport, sender identity, credentials, and a verified
  delivery test.
- No payment gateway or mail credentials are included in the repository.
  Configure provider credentials through the deployment environment only when
  an integration is implemented and verified.
- Product images use the Laravel for Go `product-images` S3-compatible disk.
  Configure `R2_BUCKET`, `R2_ENDPOINT` (`https://<ACCOUNT_ID>.r2.cloudflarestorage.com`),
  `R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY`, `R2_REGION=auto`, and `R2_URL`.
  `R2_URL` must be the public custom domain attached to the bucket (recommended)
  or an enabled `r2.dev` public URL, because product thumbnails are delivered
  directly to browsers. Create an R2 S3 API token scoped to that bucket with
  object read/write access. The code stores object keys only; credentials and
  bucket URLs stay in the deployment environment.

## Database backup and restore

Store backups outside the application directory, restrict access, and encrypt
them at rest and in transit. Configure the `PGHOST`, `PGUSER`, and
`PGDATABASE` environment values for the backup job and use a private
`PGPASSFILE` with mode `0600` so the password is not placed in shell history or
the process command line. A custom-format PostgreSQL dump includes schema and
data:

```sh
pg_dump --format=custom --no-owner \
  --file=/secure/backups/pos-$(date +%F-%H%M).dump
```

Test backups by restoring into a separate, disposable database. Restore is
destructive to the target database; verify the target name before running it:

```sh
createdb pos_restore_check
pg_restore --clean --if-exists --no-owner --dbname=pos_restore_check /secure/backups/pos-YYYY-MM-DD-HHMM.dump
```

For an actual recovery, stop application writers, restore into the intended
database, verify the data, then resume services. Do not run `migrate:fresh` on a
production database. Keep a retention policy and document who can access
backups. Product images live in R2, so PostgreSQL backups do not contain them;
include the R2 bucket in the business's object retention and recovery plan.

## Deployment checks

- `APP_DEBUG=false`; `.env` and database credentials are not in version control.
- HTTPS is enabled and the public listener is protected by the reverse proxy.
- `GET /up` succeeds, login works, and the initial owner can access only their
  assigned outlets.
- Migrations have completed and a test backup can be restored separately.
- A real mail transport is configured and password-reset delivery is verified.
- Web, queue, and scheduler processes restart after host reboot and report
  failures to centralized logs.
- No production credentials or test users are present in development seed data.

## Framework references

- [Laravel for Go deployment](https://laravel.com/go/docs/deployment)
- [Laravel for Go configuration](https://laravel.com/go/docs/configuration)
- [Laravel for Go mail](https://laravel.com/go/docs/mail)
- [Laravel for Go sessions](https://laravel.com/go/docs/session)
- [Laravel for Go queues](https://laravel.com/go/docs/queues)
