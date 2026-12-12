# Deploying BuildCost

One small AWS server in Mumbai (`ap-south-1`) runs two separate stacks, **staging** and
**production**, each with its own Postgres, API, worker, website and nightly backup. One shared
Caddy in front serves both sites over HTTPS. The server, its fixed IP, a private backup bucket and
two budget emails all come from one CloudFormation template, `infra/aws/buildcost-server.yaml`.
AWS India accepts UPI for sign-up and monthly bills, so no credit card is needed.

```
visitor ──HTTPS──> edge caddy ──staging.YOUR-DOMAIN /api/*──> staging api ──> staging postgres
     (ports 80/443)    │                       other ──> staging web
                       └──YOUR-DOMAIN ... same for production
worker ──polls──> api        uploads and reports ──> server disk (blobs volume per environment)
backup ──nightly──> pg_dump kept on the server 14 days, and copied with the files to the S3 bucket
```

The server accepts only HTTP and HTTPS. There is no SSH port: you get a shell in the browser through
AWS Session Manager. Caddy gets and renews free Let's Encrypt certificates by itself once the domain
points at the server. Secrets live in Infisical; at deploy time they are exported to a file in
`/run/buildcost` (memory only) and deleted when the deploy finishes. Backups need no keys: the
server's own AWS role may write to its bucket and nothing else.

## Cost

| | While on the free plan | After it (paid plan) |
|---|---|---|
| t4g.small server (2 vCPU, 2 GB, plus 4 GB swap) | from the credits | about 8.2 USD a month |
| Fixed public IPv4 address | from the credits | about 3.7 USD a month |
| 30 GB disk (gp3) | from the credits | about 2.7 USD a month |
| Backup bucket (a few GB) | from the credits | under 0.2 USD a month |
| **Total** | **0 (about 15 USD of credits a month)** | **about 15 USD, roughly ₹1,650 with 18% GST** |

The free plan gives 100 USD of credits at sign-up (up to 100 more for trying listed services) and
lasts 6 months or until the credits run out. **When it ends, AWS closes the account** unless it was
upgraded to the paid plan; content is kept for 90 days. Upgrade before then (see below).

Two budget emails go to the address you give the stack: one when a month's usage passes 80% of the
expected amount (credits not counted), and one the first time real money is charged, which means the
credits are used up.

## How a deploy runs

- Every pull request runs the checks in `.github/workflows/ci.yml`: Go tests, Python tests,
  web typecheck and build, a build of every Docker image (on x86, and on Arm while the repository is
  public), and a lint of the AWS template.
- A push to `main` that passes the checks deploys **staging** on the server's own runner.
- Pushing a tag such as `v0.1.0` deploys **production** the same way.
- Deploys stay off until the repository variable `DEPLOY_ENABLED` is `true`.
- `deploy.sh` fetches secrets, adds the backup bucket from `/etc/buildcost/aws.env`, writes the
  environment's site into `/etc/buildcost/sites` for the edge Caddy (`infra/edge`), rebuilds the
  images on the server, runs database migrations (`migrate` service) and waits for the API to
  report healthy. If it does not, the job fails and prints the API and migration logs.

## One-time setup (owner's accounts)

1. **Repository private.** GitHub > Settings > General > Danger Zone > Change visibility.
   Do this before step 8: a self-hosted runner on a public repository can be used by strangers' pull requests.
2. **AWS account.** Sign up at aws.amazon.com with the standard sign-up form (shown as
   "Sign up for AWS (advanced)" where both are offered), because the quick Builder ID sign-up puts
   Indian accounts in Sydney and can't use Mumbai. Use your Indian address, pay by UPI AutoPay
   (AWS caps automatic UPI payments at ₹15,000) and pick the **Free plan**. Turn on MFA for the
   account's sign-in.
3. **Server.** Download `infra/aws/buildcost-server.yaml` from GitHub. In the AWS console switch the
   region to **Asia Pacific (Mumbai)**, open CloudFormation > Create stack > With new resources >
   Upload a template file. Stack name `buildcost`, `AlertEmail` your email, leave the rest. On the last
   page tick "I acknowledge that AWS CloudFormation might create IAM resources" and create it.
   After about five minutes the stack's **Outputs** tab shows `ServerIp` and `ShellLink`.
4. **Domain.** Buy it (any registrar that takes UPI). In its DNS settings add two `A` records
   pointing to `ServerIp`: `staging` and `@` (the bare domain).
5. **Infisical.** Create a project with environments `staging` and `prod`. Add the keys listed in
   `secrets.example` to each. Fill the five generated secrets with
   `infra/deploy/seed-secrets.sh <project-id> staging` (and `prod`) after `infisical login`.
   `PUBLIC_SITE_URL` is `https://staging.YOUR-DOMAIN` in staging and `https://YOUR-DOMAIN` in prod.
   Create a machine identity with Universal Auth and read access to both environments.
6. **Google sign-in.** Google Cloud console > APIs & Services > Credentials > OAuth client ID
   (Web). Authorised JavaScript origins: both site addresses. Put the client id in `GOOGLE_CLIENT_ID`.
7. **Razorpay.** Test mode: Settings > API Keys > generate keys. Webhooks: URL
   `https://staging.YOUR-DOMAIN/api/v1/webhooks/razorpay`, events `payment.captured` and
   `order.paid`, a secret of your choice. Put all three in Infisical `staging`.
8. **Server setup.** Open `ShellLink` (or EC2 > Instances > buildcost-server > Connect > Session
   Manager) and run `sudo buildcost-setup`. Docker, swap and the firewall were already installed at
   first boot; the script now asks for the Infisical project id and machine identity, and a runner
   token from GitHub > Settings > Actions > Runners > New self-hosted runner (typed input is hidden).
9. Set repository variable `DEPLOY_ENABLED` to `true` (Settings > Secrets and variables > Actions > Variables).
   The next push to `main` deploys staging at `https://staging.YOUR-DOMAIN`.

Production goes live the same way once Razorpay live keys exist (after KYC) and a `v*` tag is pushed.

## Before the free plan ends

- Upgrade the account to the paid plan: sign in to the AWS console, choose **Upgrade plan** (in
  Billing and Cost Management), then **Upgrade account**. Nothing on the server changes, credits left
  over keep paying, and after that the bill is about 15 USD a month. Without the upgrade AWS closes
  the account when the 6 months or the credits run out, and the server stops.
- For real customers, give the server more memory: EC2 > Instances > buildcost-server > Stop, then
  Actions > Instance settings > Change instance type > `t4g.medium` (4 GB, about 23 USD a month in all),
  then Start. The IP stays the same. Don't change the size by updating the stack: that can build a
  fresh server with an empty disk.

## Day to day

- First-boot log: `sudo cat /var/log/buildcost-prepare.log`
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

# or, from the S3 copy
docker compose -p buildcost-staging exec backup sh -c 'rclone lsl offsite:$BACKUP_S3_BUCKET/backups/staging'
docker compose -p buildcost-staging exec backup sh -c \
  'rclone copyto offsite:$BACKUP_S3_BUCKET/backups/staging/<file>.dump /tmp/r.dump && pg_restore --clean --if-exists --no-owner -d buildcost /tmp/r.dump'
```

Uploaded files live in the `buildcost-<env>_blobs` volume. If the server is lost, copy them back
from `offsite:$BACKUP_S3_BUCKET/files/<env>` into that volume on the new server. Deleting the stack
keeps the bucket and the server's disk (both are set to be retained), so delete those by hand if you
really mean to remove everything; a kept disk still costs about 2.7 USD a month.
