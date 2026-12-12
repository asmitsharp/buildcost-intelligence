# Deploying BuildCost

There is one environment, **production**, on one Amazon Lightsail server in Mumbai
(`ap-south-1`): Postgres, the API, the worker, the website and a nightly backup, with Caddy in front
serving the site over HTTPS. There is no staging. Razorpay runs with test-mode keys until KYC is
done; everything else is the real production setup. The server, its fixed IP, the backup bucket
and a budget email all come from one CloudFormation template, `infra/aws/buildcost-server.yaml`.
AWS India accepts UPI for sign-up and monthly bills, so no credit card is needed.

```
visitor ──HTTPS──> edge caddy ──YOUR-DOMAIN /api/*──> api ──> postgres
     (ports 80/443)                   other ──> web
worker ──polls──> api        uploads and reports ──> server disk (blobs volume)
backup ──nightly──> pg_dump kept on the server 14 days, and copied with the files to the bucket
```

The server accepts HTTP and HTTPS from the internet. SSH is open only to the Lightsail console's own
browser terminal. Caddy gets and renews free Let's Encrypt certificates by itself once the domain
points at the server. Secrets live in Infisical; at deploy time they are exported to a file in
`/run/buildcost` (memory only) and deleted when the deploy finishes.

## Cost (paid plan, no credits)

Prices from the Lightsail pricing page, December 2026; rupees at about ₹95 to the dollar.
AWS India adds 18% GST.

| Item | USD a month | ₹ a month |
|---|---|---|
| Lightsail Small: 2 vCPU, 2 GB memory (plus 4 GB swap), 60 GB SSD, 1.5 TB transfer in Mumbai, public IPv4 | 12.00 | 1,141 |
| Fixed (static) IP, while attached | 0 | 0 |
| Backup bucket, 5 GB bundle | 1.00 | 95 |
| CloudFormation, one budget | 0 | 0 |
| **AWS subtotal** | **13.00** | **1,236** |
| GST 18% | 2.34 | 223 |
| **AWS bill** | **15.34** | **about 1,460** |
| Domain (.in, about ₹900 a year) | | about 75 |
| Infisical, GitHub (private repo, deploys run on the server's own runner), Google sign-in, Razorpay test mode | | 0 |
| **All in** | | **about ₹1,535** |

Razorpay live mode later has no monthly fee; it takes about 2% of each payment plus GST.
A budget email goes to the address you give the stack when a month passes 80% of 16 USD, and when
the month is forecast to go over it.

## How a deploy runs

- Every pull request runs the checks in `.github/workflows/ci.yml`: Go tests, Python tests,
  web typecheck and build, a build of every Docker image, and a lint of the AWS template.
- Every push to `main` that passes the checks deploys **production** on the server's own runner.
  Deploys stay off until the repository variable `DEPLOY_ENABLED` is `true`.
- `deploy.sh` fetches secrets from Infisical `prod`, adds the bucket name from
  `/etc/buildcost/aws.env`, writes the site into `/etc/buildcost/sites` for the edge Caddy
  (`infra/edge`), rebuilds the images on the server, runs database migrations (`migrate` service)
  and waits for the API to report healthy. If it does not, the job fails and prints the API and
  migration logs.

## One-time setup (owner's accounts)

1. **Repository private.** GitHub > Settings > General > Danger Zone > Change visibility.
   Do this before step 9: a self-hosted runner on a public repository can be used by strangers' pull requests.
2. **AWS account on the paid plan.** If your account is on the free plan and its credits are used up,
   choose **Upgrade plan** in Billing and Cost Management now, or AWS closes the account. Payment is
   UPI AutoPay (AWS caps automatic UPI payments at ₹15,000). Turn on MFA for the account's sign-in.
3. **Server.** Download `infra/aws/buildcost-server.yaml` from GitHub. In the AWS console switch the
   region to **Asia Pacific (Mumbai)**, open CloudFormation > Create stack > With new resources >
   Upload a template file. Stack name `buildcost`, `AlertEmail` your email, leave the rest and create
   it. After about five minutes the stack's **Outputs** tab shows `ServerIp` and `BackupBucket`.
4. **Domain.** Buy it (any registrar that takes UPI). In its DNS settings add an `A` record for `@`
   (the bare domain) pointing to `ServerIp`.
5. **Backup key.** Lightsail console > Storage > the `buildcost-backups-…` bucket > Permissions >
   Create access key. Keep the two values for the next step; the secret is shown only once.
6. **Infisical.** Create a project and use its `prod` environment. Add the keys listed in
   `secrets.example`: `PUBLIC_SITE_URL` is `https://YOUR-DOMAIN`, and the backup key goes in
   `BACKUP_S3_ACCESS_KEY_ID` and `BACKUP_S3_SECRET_ACCESS_KEY`. Fill the five generated secrets with
   `infra/deploy/seed-secrets.sh <project-id>` after `infisical login`.
   Create a machine identity with Universal Auth and read access to `prod`.
7. **Google sign-in.** Google Cloud console > APIs & Services > Credentials > OAuth client ID
   (Web). Authorised JavaScript origin: `https://YOUR-DOMAIN`. Put the client id in `GOOGLE_CLIENT_ID`.
8. **Razorpay (test mode).** Settings > API Keys > generate test keys. Webhooks: URL
   `https://YOUR-DOMAIN/api/v1/webhooks/razorpay`, events `payment.captured` and `order.paid`, a
   secret of your choice. Put all three in Infisical `prod`.
9. **Server setup.** Lightsail console > Instances > `buildcost-server` > **Connect using SSH**, then
   run `sudo buildcost-setup`. Docker, swap and the firewall were already installed at first boot;
   the script now asks for the Infisical project id and machine identity, and a runner token from
   GitHub > Settings > Actions > Runners > New self-hosted runner (typed input is hidden).
10. Set repository variable `DEPLOY_ENABLED` to `true` (Settings > Secrets and variables > Actions > Variables).
    The next push to `main` deploys the site at `https://YOUR-DOMAIN`.

Going live with payments later: after Razorpay KYC, replace the three Razorpay values in Infisical
`prod` with live keys and a live webhook, then push or re-run the last deploy.

## Growing the server

For more memory, take a snapshot (Lightsail > `buildcost-server` > Snapshots > Create snapshot),
create a new instance from it on the 4 GB bundle (24 USD a month, about ₹2,800 with GST and the
bucket), then move the static IP `buildcost-ip` to the new instance and delete the old one. The
domain keeps working because the IP stays the same. Don't change `BundleId` by updating the stack:
that builds a fresh server with an empty disk.

## Day to day

- First-boot log: `sudo cat /var/log/buildcost-prepare.log`
- Logs: `docker compose -p buildcost-production logs -f api worker`
- Front door logs: `docker compose -p buildcost-edge logs -f caddy`
- Manual deploy (as user `deploy`, in the runner's checkout): `infra/deploy/deploy.sh`
- Backup now: `docker compose -p buildcost-production exec backup backup.sh now`

## Restoring a backup

```sh
# list the backups kept on the server
docker compose -p buildcost-production exec backup ls -l /backups
# restore one over the current database
docker compose -p buildcost-production exec backup \
  pg_restore --clean --if-exists --no-owner -d buildcost /backups/<file>.dump

# or, from the bucket copy
docker compose -p buildcost-production exec backup sh -c 'rclone lsl offsite:$BACKUP_S3_BUCKET/backups/production'
docker compose -p buildcost-production exec backup sh -c \
  'rclone copyto offsite:$BACKUP_S3_BUCKET/backups/production/<file>.dump /tmp/r.dump && pg_restore --clean --if-exists --no-owner -d buildcost /tmp/r.dump'
```

Uploaded files live in the `buildcost-production_blobs` volume. If the server is lost, copy them back
from `offsite:$BACKUP_S3_BUCKET/files/production` into that volume on the new server. Deleting the
stack deletes the server and its disk but keeps the bucket, so take a snapshot first if you need the
server's state.
