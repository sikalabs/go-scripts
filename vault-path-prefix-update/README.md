# vault-path-prefix-update

Recursively copy (or move) secrets from one path prefix to another within a
single HashiCorp Vault, e.g. `secret/kubernetes/dev` -> `secret/kubernetes/test`.
Supports both KV v1 and KV v2 secrets engines (auto-detected per mount), and
the source and target may be on different mounts.

## Install (master)

```
go install github.com/sikalabs/go-scripts/vault-path-prefix-update@master
```

## Example Usage

Dry run:

```bash
vault-path-prefix-update \
  --addr https://vault.example.com \
  --token hvs.token \
  --from secret/kubernetes/dev \
  --to secret/kubernetes/test \
  --dry-run
```

Copy (source secrets are kept):

```bash
vault-path-prefix-update \
  --addr https://vault.example.com \
  --token hvs.token \
  --from secret/kubernetes/dev \
  --to secret/kubernetes/test
```

Move (source secrets are deleted after copy, for KV v2 including all versions):

```bash
vault-path-prefix-update \
  --addr https://vault.example.com \
  --token hvs.token \
  --from secret/kubernetes/dev \
  --to secret/kubernetes/test \
  --delete-source
```

`--from` and `--to` must include the mount name and must not overlap.

## Configuration Sources

Every flag can also be set via an environment variable
(`VAULT_PATH_PREFIX_UPDATE_` followed by the flag name, upper-cased with `-`
replaced by `_`), or via a `.env` file in the current directory.
Precedence: flag > env var > `.env`.

```bash
# .env
VAULT_PATH_PREFIX_UPDATE_ADDR=https://vault.example.com
VAULT_PATH_PREFIX_UPDATE_TOKEN=hvs.token
VAULT_PATH_PREFIX_UPDATE_FROM=secret/kubernetes/dev
VAULT_PATH_PREFIX_UPDATE_TO=secret/kubernetes/test
```
