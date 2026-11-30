# Release v1.60.1 (2026-11-30)
* `buddy_variable`, `buddy_variable_ssh_key`: removing all `allowed_pipeline`, `allowed_sandboxes` or `allowed_environments` blocks from the configuration removes those rules again. The API now keeps a rule list that is left out of an update, so the apply failed with "Provider produced inconsistent result after apply" - the provider sends an empty list instead

# Release v1.60.0 (2026-11-20)
* Bump api-go-sdk to v1.60.0
* New resource `buddy_ruleset`: a ruleset that protects branches and tags of a project (`refs`, 1-20 patterns with the syntax of refs in pipelines, `:default` for the default branch). Rules: `required_pipelines`, `required_unit_tests_suites`, `required_visual_tests_suites` (identifiers, each must mark commits with its status), `require_up_to_date`, `require_pull_request`, `block_force_push`, `restrict_deletion`, `restrict_creation`, `restrict_update`. Bypass: `bypass_admins`, `bypass_others` and `bypass_user` / `bypass_group` blocks (`ALLOWED` / `DENIED`). Also `name`, `note`, `agent_note`, `disabled` and the computed `missing_sources`. Project rulesets only, workspace administrators and project managers only, token scopes `RULESET_READ` and `RULESET_MANAGE`. Import with `domain:project_name:ruleset_id`
* `buddy_ruleset` sends the whole ruleset on every change: a field or block removed from the configuration is cleared in Buddy, a ruleset changed outside of Terraform shows up in the plan
* New data sources `buddy_ruleset` (by `ruleset_id` or `identifier`, letter case does not matter) and `buddy_rulesets` (optionally filtered by `identifier_regex`)
* `buddy_pipeline`: `do_not_create_commit_status` now also means the run does not mark the commit in Buddy (commit, branch and tag status, pull request checks) and the pipeline cannot be a required check of a ruleset, not only that no status is sent to the Git provider. It cannot be set to `true` while a ruleset requires the pipeline

# Release v1.59.0 (2026-11-20)
* `buddy_variable`, `buddy_variable_ssh_key`: changing a variable no longer replaces it - adding access rules or changing `note`, `*_access_level` or `file_chmod` updates it in place and keeps its `variable_id`. Removing a scope field (`project_name`, `pipeline_id`, `action_id`, `environment_id`, `sandbox_id`) from the configuration now replaces the variable instead of being silently ignored

# Release v1.58.0 (2026-11-06)
* Bump api-go-sdk to v1.59.0
* `buddy_sandbox`: new `backup` (`OFF` - default, `HOURLY`, `DAILY`, `WEEKLY`), how often an automatic snapshot is taken. Snapshots are taken on schedule only while the sandbox is running, stopped sandboxes are skipped. Leaving it out turns backups off
* `buddy_sandbox`: new `snapshot_retention` (`keep_last` - the N most recent snapshots, or `keep_for_days` - the snapshots from the last N days, exactly one, at least 1). It applies to all snapshots of the sandbox, manual ones too, whether `backup` is on or not, and a change removes the excess snapshots right away. Leaving it out removes the retention, a retention set outside of Terraform shows up in the plan
* `buddy_sandbox`: new computed `last_backup_date`, when the last automatic snapshot was taken
* `buddy_sandbox` data source: new computed `backup`, `snapshot_retention` and `last_backup_date`

# Release v1.57.0 (2026-11-05)
* Bump api-go-sdk to v1.58.0
* `buddy_target`: `type` accepts `PROJECT_REPO`, the project's repository target. Every project gets one with identifier `project_repository`, import it to manage its access rules - destroying the resource deletes it. Setting `project_name` on an imported `PROJECT_REPO` target does not replace it, the plan fails when the project does not own the target
* `buddy_target`: `name` is optional for `PROJECT_REPO`, leave it out to keep the name of an imported target, other types still require it. The API does not update `name`, `note`, `agent_note`, `tags`, `disabled` and `permissions` of a `PROJECT_REPO` target, changing them fails at plan time, a changed `identifier` recreates the target
* `buddy_target`: new `allowed_environments` blocks (`project`, `environment`, `access_level` one of `DENIED`, `READ_ONLY`, `READ_WRITE`) give every sandbox of an environment access to a `PROJECT_REPO` target. `project` is the project of a project environment, leave it out for a workspace environment. A rule for a specific sandbox in `allowed_sandboxes` takes precedence, at most 30 rules
* `buddy_target`: `sandboxes_access_level`, `allowed_sandboxes` and `allowed_environments` apply only to `PROJECT_REPO`, other types ignore them. `sandboxes_access_level` keeps its current value when not set (`READ_ONLY` for a new target), adding rules does not change it. For `PROJECT_REPO` both rule lists are read back from the API, so import and rules changed outside of Terraform show up in the plan, and removing the blocks removes the rules
* `buddy_variable`, `buddy_variable_ssh_key`: new `allowed_environments` blocks (`project`, `environment`, `access_level` one of `USE_ONLY`, `DENIED`) for workspace and project variables, read back from the API. Every rule must carry the opposite of `sandboxes_access_level` and all rules for one environment the same level. `sandboxes_access_level` cannot change while environment rules exist, remove them in a separate apply first

# Release v1.56.0 (2026-11-04)
* Bump api-go-sdk to v1.57.0
* `buddy_target`: `type` accepts `MYSQL`, `MONGO` and `CLICKHOUSE` (`host`, `port`, `auth` with `method` = `PASSWORD`, optionally `proxy` with only `name` - the identifier of an SSH target to tunnel through)
* `buddy_target`: new `database` (`MYSQL`, `MONGO`, `CLICKHOUSE`), `ssl_mode` (`MYSQL`: `DISABLE`, `REQUIRE` - default, `VERIFY_FULL`), `ca_certificate` (`MYSQL` with `VERIFY_FULL`, sensitive, not read back from the API) and `auth_source` (`MONGO`). `secure` turns on TLS for `CLICKHOUSE`
* `buddy_target` data source: new computed `database`, `ssl_mode` and `auth_source`

# Release v1.55.0 (2026-10-21)
* Bump api-go-sdk to v1.56.0
* `buddy_sandbox`: `permissions.others` and `permissions.user/group.access_level` accept `USE_ONLY` - running commands, the terminal and file operations without managing the sandbox

# Release v1.54.0 (2026-10-21)
* Bump api-go-sdk to v1.55.0
* `buddy_sandbox`: new `allowed_pipeline` blocks (`project`, `pipeline`, `access_level` one of `USE_ONLY`, `DENIED`) and `pipelines_access_level` (`USE_ONLY`, `DENIED`) to control which pipelines can use the sandbox's shadow target, the same way as for agents. By default all pipelines are allowed (`USE_ONLY`). When `pipelines_access_level` is not set it is `DENIED` with `allowed_pipeline` blocks and `USE_ONLY` without them, so removing the blocks restores the default. Not available for sandboxes in an environment
* `buddy_sandbox` data source: new computed `pipelines_access_level` and `allowed_pipelines`

# Release v1.53.0 (2026-10-15)
* Bump api-go-sdk to v1.54.0
* `buddy_sandbox`: new `fetch` blocks (`type` one of `PROJECT_REPO`, `PUBLIC_REPO`, `ARTIFACT`, plus `repository`, `ref`, `path`, `source_path`, `artifact`, `build_command`) to fetch repositories and artifacts into the sandbox. The API replaces the whole list and fetches every entry again, so the provider sends it only when the blocks change, removing all blocks removes the fetches
* `buddy_sandbox`: new computed `fetches` with the fetch state returned by the API (`id`, `status`, `current_revision`, `behind`, `outdated`, `fetched_date`, `error_message`), the `fetch` blocks are not read back on import
* `buddy_sandbox`: new `app` blocks (`command`, `identifier`, `path`), conflicts with `app_commands`, `apps` now also returns `identifier` and `path`
* `buddy_sandbox` resource and data source: new computed `scope`, `ssh_host`, `ssh_port` and `create_date`, the data source also returns `fetches`
* `buddy_sandbox`: endpoint `type` accepts `SSH`, `region` accepts `AS`, new `http.serve_path`
* `buddy_integration`: the API now requires `auth_type` for types with several authentication methods. When it is not set the provider picks it from the type: `TOKEN` for `GIT_HUB`, `GIT_LAB`, `DIGITAL_OCEAN`, `SHOPIFY` and `CLOUDFLARE` with `token`, `API_KEY` for `CLOUDFLARE` with `api_key`, `ACCESS_KEYS` for `AMAZON`, `SERVICE_PRINCIPAL` for `AZURE_CLOUD`, `SERVICE_ACCOUNT_JSON` for `GOOGLE_SERVICE_ACCOUNT`
* `buddy_integration`: `auth_type` accepts `TOKEN`, `API_KEY`, `ACCESS_KEYS`, `SERVICE_PRINCIPAL`, `SERVICE_ACCOUNT_JSON` and `TOKEN_APP_EXTENSION`. `DEFAULT` is deprecated, the API stores it as `ACCESS_KEYS`, `SERVICE_PRINCIPAL` or `SERVICE_ACCOUNT_JSON` - a configured `DEFAULT` stays in the state, an imported integration gets the new name
* `buddy_integration`: the API validates only the fields of the chosen `auth_type`, `CLOUDFLARE` with `token` together with `api_key` is rejected - set `token` (`TOKEN`) or `api_key` and `email` (`API_KEY`)

# Release v1.52.0 (2026-10-01)
* Bump api-go-sdk to v1.52.0
* [Breaking] `buddy_domain`: destroying the resource now deletes the domain with all its records from the workspace, before it was only removed from the state
* `buddy_domain`: `type` accepts `REGISTERED` and `CLAIMED`, new `auto_renew` (`REGISTERED` only) and `on_owner_behalf` (`REGISTERED` and `CLAIMED`, not returned by the API) attributes, new computed `html_url`. `PRIVATE` requires a plan with private zones
* New `buddy_domains` data source: lists domains, optionally filtered by `type` and `domain_regex`

# Release v1.51.0 (2026-09-25)
* Bump api-go-sdk to v1.51.0
* [Breaking] `buddy_pipeline`: `event.events` for `PULL_REQUEST` must be one of `OPENED`, `REOPENED`, `SYNCHRONIZED`, `CLOSED`, `MERGED`, `READY_FOR_REVIEW`, `LABELED`, `ASSIGNED`, `REVIEW_REQUESTED`, `EDITED`, the lowercase GitHub values (e.g. `opened`, `synchronize`) are no longer accepted

# Release v1.50.0 (2026-09-18)
* Bump api-go-sdk to v1.50.0
* `buddy_permission`: new `artifact_access_level` (one of `DENIED`, `READ_ONLY`, `READ_WRITE`, `MANAGE`), `routing_access_level` (one of `DENIED`, `READ_ONLY`, `MANAGE`) and `tunnel_agent_access_level` (one of `DENIED`, `READ_ONLY`, `USE_ONLY`, `MANAGE`) attributes
* `buddy_permission`: `project_team_access_level = "MANAGE"` now requires full access on every other resource - `READ_WRITE` on pipelines and sandboxes, `MANAGE` on repository, environments, targets, artifacts, routing and tunnel agents - the API rejects other combinations
* `buddy_permission`, `buddy_permissions`, `buddy_project_group`, `buddy_project_member` and their data sources: new `artifact_access_level`, `routing_access_level` and `tunnel_agent_access_level` attributes on the permission set

# Release v1.49.0 (2026-09-17)
* Bump api-go-sdk to v1.49.0
* `buddy_variable` and `buddy_variable_ssh_key`: new `sandbox_id` scope, mutually exclusive with `project_name`, `pipeline_id`, `action_id` and `environment_id`
* `buddy_variable`: new `run_only_settable` attribute, requires `settable = true`
* `buddy_variable` and `buddy_variable_ssh_key`: new `disabled` attribute
* `buddy_variable` and `buddy_variable_ssh_key`: new access rules for workspace and project scoped variables - `pipelines_access_level` and `sandboxes_access_level` (one of `USE_ONLY`, `DENIED`) plus `allowed_pipeline` and `allowed_sandboxes` blocks. Every rule must carry the access level opposite to its default, one pipeline cannot mix whole pipeline and per `action` rules, and the default cannot be changed while rules exist
* `buddy_variable`, `buddy_variables`, `buddy_variable_ssh_key` and `buddy_variables_ssh_keys` data sources: `sandbox_id` filter, plus `disabled` and `run_only_settable` attributes
* `buddy_member`, `buddy_project_member`, `buddy_group_member` and their data sources: new `username` attribute
* `buddy_profile` resource and data source: new `username` and `email` attributes
* `buddy_pipeline`: `trigger_user` in `trigger_condition` now also takes a username, the API stores it as the username no matter whether an email or a username was given

# Release v1.48.0 (2026-08-31)
* Bump api-go-sdk to v1.48.0
* [Breaking] `buddy_pipeline`: `no_skip_to_most_recent` (Boolean) removed, replaced by `skip_queued_runs` and `cancel_inprogress_runs` (String, one of `NEVER`, `ALWAYS`, `SAME_REF`, `SAME_ENVIRONMENT`, `SAME_ARTIFACT`) - `no_skip_to_most_recent = true` maps to `skip_queued_runs = "NEVER"`, `false` to `skip_queued_runs = "SAME_REF"`

# Release v1.47.0 (2026-08-19)
* Bump api-go-sdk to v1.47.0
* Documentation of the token scopes required by every resource and data source updated to the new `READ`/`WRITE`/`MANAGE` scope taxonomy - the old names are still accepted by the API but tokens now report the new ones

# Release v1.46.0 (2026-08-12)
* Add project_name to buddy_integration and buddy_integrations data sources, provide it to reach project scoped integrations - without it only workspace scoped ones are returned
* [Breaking] project_name, pipeline_id and environment_id are now mutually exclusive in buddy_target and buddy_targets - a target has a single owner and the API rejects more than one filter

# Release v1.45.0 (2026-08-11)
* Add sandbox in workspace & environment

# Release v1.44.1 (2026-07-31)
* Add agent_note to various resources 

# Release v1.44.0 (2026-07-29)
* Add note to various resources
* Deprecate description in favor of note in group, permission, variable and variable_ssh_key resources
* Remove description from group and permission data sources, the API no longer returns it
* Add region to the provider configuration
* Fix API request logging writing to stdout, which Terraform reported as `unexpected data`
* Redact sensitive values from API request logging

# Release v1.43.1 (2026-04-28)
* Add PRIVATE domain type

# Release v1.43.0 (2026-03-30)
* [Breaking] Replace boolean access flags with string-based access levels in buddy_environment and buddy_target
* Add access_level to allowed_pipeline, allowed_environment (buddy_environment) and allowed_pipeline (buddy_target)
* Add sandboxes_access_level and allowed_sandboxes to buddy_target
* Bump api dependency

# Release v1.42.2 (2026-03-24)
* Bump api dependency

# Release v1.42.1 (2026-03-16)
* Bump api dependency

# Release v1.42.0 (2026-03-12)
* Adds permissions to buddy_sandbox

# Release v1.41.0 (2026-03-10)
* [Breaking] Sandbox API change (buddy_sandbox)

# Release v1.40.0 (2026-01-27)
* Added target_access_level, environment_access_level to buddy_permission
* Added all_pipelines_allowed, allowed_pipeline to buddy_target 

# Release v1.39.0 (2026-01-13)
* [Breaking] Environment API change (buddy_envrionment)

# Release v1.38.0 (2025-10-30)
* Adds new pipeline prop - loop

# Release v1.37.1 (2025-10-28)
* bump api sdk

# Release v1.37.0 (2025-10-28)
* new pipeline event - EMAIL

# Release v1.36.1 (2025-10-15)
* new sandbox statuses, endpoint auth_type

# Release v1.36.0 (2025-10-03)
* [Breaking] - 'buddy_domain' & 'buddy_domain_record' to support api changes 

# Release v1.35.0 (2025-09-30)
* Add new pipeline event - WEBHOOK

# Release v1.34.0 (2025-09-23)
* Add sandbox resource & data

# Release v1.33.0 (2025-08-13)
* Bump deps & go version to 1.23

# Release v1.32.1 (2025-08-13)
* Bump api sdk version to v1.30.1

# Release v1.32.0 (2025-07-23)
* Adds `remote_ref` to pipeline, `remote_branch` deprecated

# Release v1.31.0 (2025-07-22)
* Adds geolocation to domain record

# Release v1.30.0 (2025-06-06)
* [Breaking] - 'type' removed from environment
* [Breaking] - 'allowed_pipelines' removed from environment

# Release v1.29.1 (2025-06-03)
* Adds variable scope validator

# Release v1.29.0 (2025-06-02)
* Adds targets

# Release v1.28.1 (2025-05-29)
* Adds identifier to pipeline

# Release v1.28.0 (2025-05-21)
* Adds environments

# Release v1.27.0 (2025-04-09)
* Adds manage_variables_by_yaml, manage_permissions_by_yaml to pipeline
* Adds domain records management

# Release v1.26.0 (2025-02-04)
* [Breaking] - 'on' in pipeline is removed

# Release v1.25.0 (2025-01-28)
* [Breaking] - cron, start_date and delay in pipeline are moved to event
* [Breaking] - zone_id -> timezone in pipeline trigger condition

# Release v1.24.1 (2024-12-10)
* Adds cpu to pipeline

# Release v1.24.0 (2024-11-08)
* Fix variable import

# Release v1.23.0 (2024-10-15)
* Adds new props to pipeline
* concurrent_pipeline_runs
* description_required
* git_changeset_base
* filesystem_changeset_base

# Release v1.22.0 (2024-09-25)
* Adds new events to pipeline

# Release v1.21.0 (2024-07-18)
* Adds `pause_on_repeated_failures` to pipeline

# Release v1.20.1 (2024-07-09)
* goreleaser fix

# Release v1.20.0 (2024-07-09)
* Changes in resource integration
* [BREAKING] Removes scopes other than `WORKSPACE`, `PROJECT`
* Adds `permissions`
* Adds `allowed_pipelines`

# Release v1.19.0 (2024-04-19)
* Adds identifier to integration

# Release v1.18.0 (2024-04-12)
* Go version 1.21
* Bump deps

# Release v1.17.0 (2024-03-13)
* Adds GIT configuration to pipeline

# Release v1.16.0 (2023-09-13)
* Adds new trigger conditions to pipeline

# Release v1.15.1 (2023-08-16)
* Adds timeout in api client
 
# Release v1.15.0 (2023-08-01)
* Adds OIDC support in integrations & login

# Release v1.14.0 (2023-07-17)
* Adds `STACK_HAWK` integration type

# Release v1.13.1 (2023-06-16)
* Fixes without_repository in buddy_project

# Release v1.13.0 (2023-06-02)
* Bumps min Go version to 1.19
* Migrates from sdk v2 to terraform plugin framework (no breaking changes)

# Release v1.12.0 (2023-03-28)
* Adds `buddy_sso` resource to manage SSO in workspace

# Release v1.11.1 (2023-01-23)
* Fix `auto_assign_permission_set_id` when `auto_assign_to_new_projects` == `false`

# Release v1.11.0 (2023-01-17)
* Adds `partner_token` to `buddy_integration`

# Release v1.10.0 (2023-01-10)
* Adds `permissions` to `buddy_pipeline`

# Release v1.9.0 (2022-12-13)
* Remove `display_name` from `buddy_variable_ssh_key`
* Adds `without_repository` to `buddy_project`

# Release v1.8.0 (2022-11-29)
* Adds `fetch_submodules, fetch_submodules_env_key, access, allow_pull_requests` to `buddy_project`
* Adds new scope `PRIVATE_IN_PROJECT` to `buddy_integration`

# Release v1.7.0 (2022-07-20)
* Adds `update_default_branch_from_external` to `buddy_project`

# Release v1.6.0 (2022-06-29)
* Adds `status` (`MANAGER`, `MEMBER`) to `buddy_group_member`

# Release v1.5.0 (2022-05-31)
* Adds `project_team_access_level` to permission

# Release v1.4.6 (2022-05-25)
* Adds `custom_repo_ssh_key_id` when creating custom project

# Release v1.4.5 (2022-04-19)
* Adds `GitHub` & `GitLab` token integration

# Release v1.4.4 (2022-04-19)
* Adds possibility to assign `buddy_group` and `buddy_member` to new projects by default using provided `buddy_permission`
