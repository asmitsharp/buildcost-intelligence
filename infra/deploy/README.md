# Deploying BuildCost

One small server runs two separate stacks, **staging** and **production**, each with its own
Postgres, API, worker, website, Caddy router, Cloudflare tunnel and nightly backup.

```
visitor ──HTTPS──> Cloudflare ──tunnel──> caddy ──/api/*──> api ──> postgres
                                             └──────other──> web
worker ──polls──> api            uploads and reports ──> Cloudflare R2 (one bucket per environment)
backup ──nightly pg_dump──> R2 bucket, backups/<env>/, kept 14 days
```

No port is open on the server except SSH. Secrets live in Infisical; at deploy time they are
exported to a file in `/run/buildcost` (memory only) and deleted when the deploy finishes.

## How a deploy runs

- Every pull request runs the checks in `.github/workflows/ci.yml`: Go tests, Python tests,
  web typecheck and build, and a build of every Docker image.
- A push to `main` that passes the checks deploys **staging** on the server's own runner.
- Pushing a tag such as `v0.1.0` deploys **production** the same way.
- Deploys stay off until the repository variable `DEPLOY_ENABLED` is `true`.
- `deploy.sh` fetches secrets, rebuilds the images on the server, runs database migrations
  (`migrate` service) and waits for the API to report healthy. If it does not, the job fails and
  prints the API and migration logs.

## One-time setup (owner's accounts)

1. **Domain.** Buy it and add it to Cloudflare (free plan), then switch the registrar's
   nameservers to the two Cloudflare gives you.
2. **Repository private.** GitHub > Settings > General > Danger Zone > Change visibility.
   Do this before step 9: a self-hosted runner on a public repository can be used by strangers' pull requests.
3. **Server.** Oracle Cloud Free Tier, region Mumbai, an Ampere A1 instance (Ubuntu 24.04,
   2 OCPU, 12 GB). Keep the SSH key it gives you.
4. **Cloudflare R2.** Create buckets `buildcost-staging` and `buildcost-prod`. For each, create an
   R2 API token with *Object Read & Write* on that bucket only. Add this CORS policy to each bucket
   (Settings > CORS policy), with the environment's own site address:
   ```json
   [{"AllowedOrigins":["https://staging.YOUR-DOMAIN"],"AllowedMethods":["PUT","GET"],"AllowedHeaders":["Content-Type"],"MaxAgeSeconds":3600}]
   ```
5. **Cloudflare tunnels.** Zero Trust > Networks > Tunnels: create `buildcost-staging` and
   `buildcost-prod` (type Cloudflared). For each, add a public hostname
   (`staging.YOUR-DOMAIN`, and `YOUR-DOMAIN`) pointing to service `http://caddy:80`.
   Copy each tunnel's token into Infisical in step 6, not anywhere else.
6. **Infisical.** Create a project with environments `staging` and `prod`. Add the keys listed in
   `secrets.example` to each. Fill the four generated secrets with
   `infra/deploy/seed-secrets.sh <project-id> staging` (and `prod`) after `infisical login`.
   Create a machine identity with Universal Auth and read access to both environments.
7. **Google sign-in.** Google Cloud console > APIs & Services > Credentials > OAuth client ID
   (Web). Authorised JavaScript origins: both site addresses. Put the client id in `GOOGLE_CLIENT_ID`.
8. **Razorpay.** Test mode: Settings > API Keys > generate keys. Webhooks: URL
   `https://staging.YOUR-DOMAIN/api/v1/webhooks/razorpay`, events `payment.captured` and
   `order.paid`, a secret of your choice. Put all three in Infisical `staging`.
9. **Server setup.** SSH in, copy `setup-server.sh` over and run `sudo bash setup-server.sh`.
   It asks for the Infisical project id and machine identity, and a runner token from
   GitHub > Settings > Actions > Runners > New self-hosted runner.
10. Set repository variable `DEPLOY_ENABLED` to `true` (Settings > Secrets and variables > Actions > Variables).
    The next push to `main` deploys staging.

Production goes live the same way once Razorpay live keys exist (after KYC) and a `v*` tag is pushed.

## Day to day

- Logs: `docker compose -p buildcost-staging logs -f api worker`
- Manual deploy (as user `deploy`, in the runner's checkout): `infra/deploy/deploy.sh staging`
- Backup now: `docker compose -p buildcost-staging exec backup backup.sh now`

## Restoring a backup

```sh
# list backups
docker compose -p buildcost-staging exec backup sh -c 'rclone lsl r2:$BACKUP_BUCKET/backups/staging'
# copy one into the backup container and restore it over the current database
docker compose -p buildcost-staging exec backup sh -c \
  'rclone copyto r2:$BACKUP_BUCKET/backups/staging/<file>.dump /tmp/r.dump && pg_restore --clean --if-exists --no-owner -d buildcost /tmp/r.dump'
```
