# Rotating keys and keeping secrets out of `.env` (THL-OPS-KEYS)

**When:** once a year, whenever someone who knew a key leaves, and at once if a
key may have leaked (then also follow the breach steps in `SUPPORT.md`).

## 1. The token-signing key (`TOKEN_SECRET`): nobody is signed out (GAP G-042)

Every sign-in token is signed with this key. Changing it the simple way would sign
out every patient and every staff member at once. Instead:

1. On the server, in `infra/production/.env`:
   - copy the current value of `TOKEN_SECRET` into `TOKEN_SECRET_PREVIOUS`;
   - set `TOKEN_SECRET` to a new value: `openssl rand -hex 32`.
2. `docker compose up -d api` (terminal on the server, in `infra/production`).
   New sign-ins get tokens signed with the new key; tokens signed with the old key
   keep working.
3. **After 31 days** (a patient's token lasts 30 days), empty
   `TOKEN_SECRET_PREVIOUS=` and run `docker compose up -d api` again. Anyone still
   holding an old token signs in again; nothing else changes.

If the key leaked, skip the waiting: set the new key, leave `TOKEN_SECRET_PREVIOUS`
empty and restart. Everyone signs in again, which is the point.

## 2. The data key (`DATA_KEY`): protects two-factor secrets (GAP G-043)

1. In `.env`: copy `DATA_KEY` into `DATA_KEY_PREVIOUS`; set `DATA_KEY` to a new
   `openssl rand -hex 32`.
2. `docker compose up -d api`. Staff keep signing in with their authenticator
   codes: the API reads secrets with either key.
3. Seal every secret again with the new key (terminal on the server, in
   `infra/production`):

   ```
   docker compose run --rm -e THELIVU_DATA_KEY="$(grep ^DATA_KEY= .env | cut -d= -f2)" \
     -e THELIVU_DATA_KEY_PREVIOUS="$(grep ^DATA_KEY_PREVIOUS= .env | cut -d= -f2)" migrate rotate-data-key
   ```

   It prints how many secrets it sealed again. Running it twice is harmless. It
   is recorded in the audit trail as "rotate_data_key".
4. Empty `DATA_KEY_PREVIOUS=` and `docker compose up -d api`.

If it reports "unreadable" secrets, those staff set up two-factor again: an admin
uses "Reset two-factor" on the Staff page.

## 3. Secrets in files instead of `.env` (GAP G-044)

Every API setting can be given as a file: set `NAME_FILE=/path/to/file` instead of
`NAME=value` (for example `THELIVU_TOKEN_SECRET_FILE=/run/secrets/token_secret`).
The API reads the file at start; `NAME` wins if both are set. This lets the
secrets live in Docker secrets, AWS Secrets Manager or SSM Parameter Store
(mounted as files), so they are not in a plain `.env` on the server, not in
`docker inspect`, and not in a backup of the server's disk.

With Docker Compose secrets, for one key:

```yaml
services:
  api:
    environment:
      THELIVU_TOKEN_SECRET_FILE: /run/secrets/token_secret
    secrets: [token_secret]
secrets:
  token_secret:
    file: /etc/thelivu/token_secret   # chmod 600, owned by root
```

**Still open:** moving every secret this way, and choosing where they live (AWS
Secrets Manager is about $0.40 a secret a month) is the owner's decision when the
production server is set up (G-181).
