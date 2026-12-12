# Deploying BuildCost

One small server runs two separate stacks, **staging** and **production**, each with its own
Postgres, API, worker, website and nightly backup. One shared Caddy in front serves both sites
over HTTPS. Nothing in this setup needs a credit card: the server and domain can be paid by UPI
or a debit card, and Infisical and Backblaze B2 have free plans that ask for no card.

```
visitor ──HTTPS──> edge caddy ──staging.YOUR-DOMAIN /api/*──> staging api ──> staging postgres
     (ports 80/443)    │                       other ──> staging web
                       └──YOUR-DOMAIN ... same for production
worker ──polls──> api        uploads and reports ──> server disk (blobs volume per environment)
backup ──nightly──> pg_dump kept on the server 14 days, and optionally copied with the files to Backblaze B2
```

The firewall allows only SSH, HTTP and HTTPS. Caddy gets and renews free Let's Encrypt
certificates by itself once the domain points at the server. Secrets live in Infisical; at deploy
time they are exported to a file in `/run/buildcost` (memory only) and deleted when the deploy finishes.

## How a deploy runs

- Every pull request runs the checks in `.github/workflows/ci.yml`: Go tests, Python tests,
  web typecheck and build, and a build of every Docker image.
- A push to `main` that passes the checks deploys **staging** on the server's own runner.
- Pushing a tag such as `v0.1.0` deploys **production** the same way.
- Deploys stay off until the repository variable `DEPLOY_ENABLED` is `true`.
- `deploy.sh` fetches secrets, writes the environment's site into `/etc/buildcost/sites` for the
  edge Caddy (`infra/edge`), rebuilds the images on the server, runs database migrations
  (`migrate` service) and waits for the API to report healthy. If it does not, the job fails and
  prints the API and migration logs.

## One-time setup (owner's accounts)

1. **Repository private.** GitHub > Settings > General > Danger Zone > Change visibility.
   Do this before step 8: a self-hosted runner on a public repository can be used by strangers' pull requests.
2. **Server.** Hostinger VPS, plan KVM 2 (2 vCPU, 8 GB) or KVM 1 (4 GB, enough for testing),
   data centre India, operating system Ubuntu 24.04. Pay by UPI, RuPay or a debit card.
   Set a root password or add your SSH key in the setup screen. Note the server's IP address.
3. **Domain.** Buy it (Hostinger sells domains and takes the same payments). In its DNS settings
   add two `A` records pointing to the server's IP: `staging` and `@` (the bare domain).
4. **Infisical.** Create a project with environments `staging` and `prod`. Add the keys listed in
   `secrets.example` to each. Fill the five generated secrets with
   `infra/deploy/seed-secrets.sh <project-id> staging` (and `prod`) after `infisical login`.
   `PUBLIC_SITE_URL` is `https://staging.YOUR-DOMAIN` in staging and `https://YOUR-DOMAIN` in prod.
   Create a machine identity with Universal Auth and read access to both environments.
5. **Google sign-in.** Google Cloud console > APIs & Services > Credentials > OAuth client ID
   (Web). Authorised JavaScript origins: both site addresses. Put the client id in `GOOGLE_CLIENT_ID`.
6. **Razorpay.** Test mode: Settings > API Keys > generate keys. Webhooks: URL
   `https://staging.YOUR-DOMAIN/api/v1/webhooks/razorpay`, events `payment.captured` and
   `order.paid`, a secret of your choice. Put all three in Infisical `staging`.
7. **Off-site backup (optional, free).** Backblaze B2: create a private bucket per environment
   with lifecycle "Keep only the last version", and an application key limited to that bucket.
   Put the bucket's S3 endpoint (shown on the bucket, `https://s3.<region>.backblazeb2.com`),
   bucket name, key id and key in the four `BACKUP_S3_*` keys. Without them, backups stay on the server only.
8. **Server setup.** SSH in, copy `setup-server.sh` over and run `sudo bash setup-server.sh`.
   It turns on the firewall, adds swap, installs Docker, the Infisical CLI and a GitHub runner,
   and asks for the Infisical project id and machine identity, and a runner token from
   GitHub > Settings > Actions > Runners > New self-hosted runner.
9. Set repository variable `DEPLOY_ENABLED` to `true` (Settings > Secrets and variables > Actions > Variables).
   The next push to `main` deploys staging at `https://staging.YOUR-DOMAIN`.

Production goes live the same way once Razorpay live keys exist (after KYC) and a `v*` tag is pushed.

## Day to day

- Logs: `docker compose -p buildcost-staging logs -f api worker`
- Front door logs: `docker compose -p buildcost-edge logs -f caddy`
- Manual deploy (as user `deploy`, in the runner's checkout): `infra/deploy/deploy.sh staging`
- Backup now: `docker compose -p buildcost-staging exec backup backup.sh now`

## Restoring a backup

```sh
# list the backups kept on the server
docker compose -p buildcost-staging exec backup ls -l /backups
# restore one over the current database
docker compose -p buildcost-staging exec backup \
  pg_restore --clean --if-exists --no-owner -d buildcost /backups/<file>.dump

# or, from the off-site copy (when BACKUP_S3_* are set)
docker compose -p buildcost-staging exec backup sh -c 'rclone lsl offsite:$BACKUP_S3_BUCKET/backups/staging'
docker compose -p buildcost-staging exec backup sh -c \
  'rclone copyto offsite:$BACKUP_S3_BUCKET/backups/staging/<file>.dump /tmp/r.dump && pg_restore --clean --if-exists --no-owner -d buildcost /tmp/r.dump'
```

Uploaded files live in the `buildcost-<env>_blobs` volume. If the server is lost, copy them back
from `offsite:$BACKUP_S3_BUCKET/files/<env>` into that volume on the new server.
