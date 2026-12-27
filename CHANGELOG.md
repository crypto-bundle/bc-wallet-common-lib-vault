# Change Log

## [v0.0.26] - 27.12.2026
### Changed
* Migrated the linting configuration to golangci-lint v2
* Aligned the linting configuration Go version with the module toolchain

## [v0.0.25] - 27.12.2026
### Added
* Added logger helper service dependency for error attribute formatting during logging
  * Added local `loggerHelperService` interface (`ErrorAttr(err error) slog.Attr`) in `pkg/vault`
  * All service components that log errors now receive a logger helper service as a required dependency
### Changed
* Breaking change: `NewService` constructor signature extended with the `loggerHelper` parameter (last one)
* Error logging calls migrated from `slog.Any("error", err)` to `loggerHelper.ErrorAttr(err)`

## [v0.0.24] - 21.12.2026
### Security
* Bumped indirect dependencies to fix Dependabot vulnerabilities (CBDL-119)
  * github.com/go-jose/go-jose/v4 v4.0.5 -> v4.1.6
  * golang.org/x/crypto v0.36.0 -> v0.60.0
  * golang.org/x/net v0.38.0 -> v0.64.0
  * golang.org/x/text v0.23.0 -> v0.44.0

## [v0.0.23] - 21.12.2026
### Changed
* Migrated to Go 1.27.5

## [v0.0.22] - 28.04.2025
### Changed
* Removed 1.24 toolchain - main version go1.23

## [v0.0.21] - 27.04.2025
### Changed
* Bump versions of dependency libraries
  * github.com/go-jose/go-jose
  * github.com/hashicorp/go-retryablehttp
* Copyright changes:
  * Changed copyright in LICENSE file 
  * Added copyright banner to all *.go files
### Fixed
* Fixed some linter issues

## [v0.0.20] - 04.03.2025
### Changed
* Added support last lib-tinyerrors/lib-errors version
* Added support of Go 1.23

## [v0.0.19] - 04.10.2024
### Added
* Added support of last lib-logger version
* Added support of lib-errors for client auth flow:
  * github
  * kubernates
  * userpass
* Added linters config and fixed all linter issues

## [v0.0.18] - 02.10.2024
### Added
* Added support of lib-errors for main client-wrapper and token-auth

## [v0.0.16, v0.0.17] - 21.06.2024
### Added
* Added token renewal flow
  * Added VAULT_AUTH_TOKEN_RENEW_TTL environment variable - value in seconds of increment token expiration time. Zero value disable renewal flow.
* Added logger dependency

## [v0.0.15] - 17.06.2024
### Added
* Added new environment variable VAULT_AUTH_TOKEN_FILE_PATH
* Changed flow of assign vault token value - load Vault auth token from file.
  * If VAULT_AUTH_TOKEN variable is empty - load from file

## [v0.0.14] - 05.05.2024
### Changed
* Bump vault dependencies version

## [v0.0.13] - 16.04.2024
### Changed
* Bump golang version 1.19 -> 1.22

## [v0.0.12] - 15.04.2024
### Changed
* Changed env variables name for supporting kubernetes naming standard:
  * VAULT_HOST -> VAULT_SERVICE_HOST
  * VAULT_PORT -> VAULT_SERVICE_PORT

## [v0.0.11] - 13.04.2024
### Added
* Added support of healthcheck flow, which required by [lib-healthcheck](https://github.com/crypto-bundle/bc-wallet-common-lib-healthcheck)

## [v0.0.8 - v0.0.10] - 10.04.2024
### Changed
* Changed vault service-component - removed data encryption flow
  * Moved encryption flow to another service-component
  * Changed ENV variables name
* Changed README.md file-content - added "Data encryption" example block

## [v0.0.7] - 09.02.2024 15:41 MSK
### Added
* Added Vault helm-chart for local development. Chart cloned from [official Vault repository](https://github.com/hashicorp/vault-helm)
### Changed
* Changed config struct for support init with dependent base-config(from lib-config repo) service-component
* Changed go-namespace
* Changed README.md file-content - LICENSE section changed

## [v0.0.6] - 21.03.2023 23:20 MSK
### Changed
* Encrypt/Decrypt helpers
* Secrets loading flow
* Add vault auth
  * github
  * token
  * userpass
  * kubernates

## [v0.0.5] - 20.02.2023 00:28 MSK
### Changed
* Added config init flow via lib-config

## [v0.0.4] - 08.02.2023 10:25 MSK
### Changed
* Added config init flow via envconfig

## [v0.0.3] - 07.02.2023 23:11 MSK
### Changed
* Lib-vault moved to another repository - https://github.com/crypto-bundle/bc-wallet-common-lib-vault
* Added MIT license

## [v0.0.2] - 09.03.2022 18:41 MSK
### Changed
* Moved from common dir to root of lib-vault directory

## [v0.0.1] - 08.03.2022 00:49 MSK
### Added 
* Added vault client
* Added vault client config