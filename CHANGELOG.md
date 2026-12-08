# Changelog

All notable changes to this provider are documented here. The format is based
on [Keep a Changelog](https://keepachangelog.com/), and the provider follows
[Semantic Versioning](https://semver.org/).

## [Unreleased]

### Fixed

- `laravelforge_servers` can be created. Planning failed with
  "`<field> is missing from object`" for the cloud-provider blocks that aren't
  set (`akamai`, `aws`, ...): the replace-on-change plan modifier round-trips
  nested blocks through generated types that can't hold an unknown object.
  Replacement for nested blocks is now decided in `ModifyPlan` from raw values,
  without changing generated code. `laravelforge_domain_certificates` had the
  same problem with `clone`, `csr`, `existing` and `letsencrypt`.
- Creating a server sends the cloud provider as `provider`, the field Forge's
  API requires; `cloud_provider` was rejected with HTTP 422.
- After creating a server, inputs that weren't configured and aren't returned
  by the API are stored as null instead of unknown. Terraform rejected the
  unknown values, leaving the new (billed) server untracked.

## [1.1.0] — 2026-11-02

### Fixed

- Planning an imported `laravelforge_sites` no longer replaces the site. The
  create-only settings an import leaves unset (`repository`, `domain_mode`,
  `tags`, …) were planned as "(known after apply)" as soon as anything else
  changed, and each forced a replacement. They now keep their value, and only
  setting one to something other than what the site has forces a replacement.
  `branch`, `php_version`, `push_to_deploy`, `root_directory` and
  `web_directory` likewise keep their value when left unset.
- Importing a `laravelforge_sites` also reads `source_control_provider`,
  `repository` (GitHub, GitLab and Bitbucket), `is_isolated`, `isolated_user`
  and `zero_downtime_deployments` back from Forge.

### Changed

- `laravelforge_sites.deployment_url` is sensitive: it carries the deploy
  token. An output that refers to it now needs `sensitive = true`.

## [1.0.2] — 2026-10-29

### Changed

- Built and released with newer GitHub Actions: checkout 7.0.1, setup-go 7.0.0,
  golangci-lint-action 9.3.0 and goreleaser-action 7.2.3. The provider itself
  is unchanged from 1.0.1.

## [1.0.1] — 2026-10-29

### Fixed

- Importing a `laravelforge_sites` reads its `type`, `php_version`, `name`,
  `branch` and `push_to_deploy` back from Forge. Before, they stayed null, so
  `terraform plan -generate-config-out` wrote `type = null`, which the schema
  refuses, and the first plan after an import wanted to update the site.

## [1.0.0]

> ⚠️ **BREAKING CHANGE — this release is not backward compatible with `0.1.x`.**
>
> The provider has been rewritten against Laravel Forge's new
> **organization-scoped API** (`https://forge.laravel.com/api`, JSON:API). The
> previous `0.x` releases targeted the legacy Forge v1 API and a different SDK.
> Every resource name, schema, and authentication mechanism has changed. There
> is **no automatic migration path** from `0.1.x` state — plan a re-import.

### Added

- Resources for the full organization API, generated from the Forge OpenAPI
  document and backed by hand-written CRUD: servers, sites, ssh_keys,
  database_schemas, database_users, recipes, teams, team_invites, roles,
  firewall_rules, monitors, nginx_templates, php_versions, php_opcache,
  background_processes, server/site scheduled jobs, site_domains,
  redirect_rules, security_rules, heartbeats, composer_credentials,
  deployment_webhooks, deployments, recipe_runs, region_vpcs, site_commands,
  domain_certificates.
- Provider configuration via `api_token` / `endpoint` (or the `FORGE_API_TOKEN`
  / `FORGE_ENDPOINT` environment variables).
- `terraform import` support for every resource.
- A reproducible code-generation pipeline (`make generate`).

### Changed

- Authentication is now an organization API token (HTTP bearer), not the legacy
  account API.
- All resources are organization-scoped (most require an `organization` and,
  where relevant, a `server`/`site`).

### Removed

- The legacy `0.x` resources and the `madewithlove/forge-go-sdk` dependency.

## How versioning works

This provider is published to the [Terraform Registry](https://registry.terraform.io/),
which derives each version from a Git tag pushed to this repository (the
`Release` workflow runs GoReleaser on tags matching `v*`). Consumers pin it with
a version constraint, e.g.:

```hcl
terraform {
  required_providers {
    laravelforge = {
      source  = "madewithlove/laravelforge"
      version = "~> 1.0"
    }
  }
}
```

Because this rewrite breaks compatibility with `0.1.x`, it must be released as a
new **major** version (`1.0.0`) so that existing `~> 0.1` constraints do not
silently upgrade into it. Cut the release by tagging the merge commit:

```sh
git tag v1.0.0
git push origin v1.0.0
```
