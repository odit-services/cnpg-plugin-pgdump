# Changelog

## Version History

* [0.11.0](#0.11.0)
* [0.10.2](#0.10.2)
* [0.10.1](#0.10.1)
* [0.10.0](#0.10.0)
* [0.9.0](#0.9.0)
* [0.8.1](#0.8.1)
* [0.8.0](#0.8.0)
* [0.7.2](#0.7.2)
* [0.7.1](#0.7.1)
* [0.7.0](#0.7.0)
* [0.6.0](#0.6.0)
* [0.5.3](#0.5.3)
* [0.5.2](#0.5.2)
* [0.5.0](#0.5.0)

## Changes

<a name="0.11.0"></a>
### [0.11.0](/compare/0.10.2...0.11.0)

> 2026-12-14

#### 🩹 Fixes

* keep the backup sidecar working on CNPG 1.31
* **deps:** run go mod tidy
* **deps:** run go mod tidy

#### 🏡 Chore

* **deps:** update kubernetes
* **deps:** update module github.com/cloudnative-pg/api to v1.31.0
* **deps:** update module google.golang.org/grpc to v1.86.0

#### 🚀 Enhancements

* add PostgreSQL 19 support

#### ✅ Tests

* cover PostgreSQL 19 in e2e suite


<a name="0.10.2"></a>
### [0.10.2](/compare/0.10.1...0.10.2)

> 2026-12-14

#### 🩹 Fixes

* **ci:** auto-run go mod tidy on Renovate branches
* **deps:** run go mod tidy
* **deps:** run go mod tidy for aws-sdk-go-v2 monorepo update

#### 🏡 Chore

* **deps:** update renovatebot/github-action action to v48.0.3
* **deps:** update aws-sdk-go-v2 monorepo
* **deps:** update aws-sdk-go-v2 monorepo
* **deps:** update go.sum for google.golang.org/grpc v1.85.1
* **deps:** update module google.golang.org/grpc to v1.85.1


<a name="0.10.1"></a>
### [0.10.1](/compare/0.10.0...0.10.1)

> 2026-12-07

#### 🏡 Chore

* **release:** prepare 0.10.1

#### ✅ Tests

* **e2e:** run scenarios as parallel Go tests with shared setup


<a name="0.10.0"></a>
### [0.10.0](/compare/0.9.0...0.10.0)

> 2026-12-07

#### 🩹 Fixes

* **backup:** address compression review feedback
* **ci:** use gomodTidyE so Renovate still updates go.sum when tidy reports unresolvable imports
* **deps:** update go.sum for k8s.io/utils digest
* **deps:** update go.sum for aws-sdk-go-v2 monorepo

#### 🏡 Chore

* **deps:** update k8s.io/utils digest to 229abab
* **deps:** update aws-sdk-go-v2 monorepo
* **release:** prepare 0.10.0

#### 🚀 Enhancements

* pg_dump compression backup parameter
* **backup:** validate compression and cover it in e2e

#### 💅 Refactors

* **backup:** rename dumpArgs to pgDumpArgs

#### ✅ Tests

* **config:** wrap long lines flagged by lll
* **e2e:** cover backups as the default app user
* **e2e:** cover retention of dumps and sidecars
* **e2e:** cover custom object key templates
* **e2e:** cover ad-hoc Backup resources
* **e2e:** put the compression parameter on its own manifest line


<a name="0.9.0"></a>
### [0.9.0](/compare/0.8.1...0.9.0)

> 2026-12-07

#### 🏡 Chore

* **release:** prepare 0.9.0

#### 🚀 Enhancements

* drop PostgreSQL 14 support


<a name="0.8.1"></a>
### [0.8.1](/compare/0.8.0...0.8.1)

> 2026-12-07

#### 🩹 Fixes

* **backup:** never skip local CRC verification
* **deps:** run go mod tidy for aws-sdk-go-v2 monorepo update
* **deps:** update go.sum for machinery v0.7.1
* **release:** credit Co-authored-by contributors in release notes
* **renovate:** use full image so gomodTidy has a Go toolchain

#### 🏡 Chore

* **deps:** update renovatebot/github-action action to v48.0.2
* **deps:** update aws-sdk-go-v2 monorepo
* **deps:** update module github.com/cloudnative-pg/machinery to v0.7.1

#### 🚀 Enhancements

* verify the stored CRC64NVME against the local dump


<a name="0.8.0"></a>
### [0.8.0](/compare/0.7.2...0.8.0)

> 2026-11-30

#### 🩹 Fixes

* **deps:** update aws-sdk-go-v2 monorepo (#12)
* **deps:** update go.sum for machinery v0.7.0
* **deps:** update module github.com/cloudnative-pg/machinery to v0.7.0
* **e2e:** exclude .git from docker build context
* **renovate:** pin Go toolchain for artifacts and use chore for dep bumps (#30)

#### 🏡 Chore

* **release:** prepare 0.8.0

#### 📖 Documentation

* remove long-backup section, mark operator-sidecar as legacy


<a name="0.7.2"></a>
### [0.7.2](/compare/0.7.1...0.7.2)

> 2026-11-30

#### 🩹 Fixes

* **deps:** update kubernetes to v0.37.3 (#19)
* **docker:** pull base images via mirror.gcr.io to avoid rate limits

#### 🏡 Chore

* **deps:** update github-actions
* **release:** prepare 0.7.2


<a name="0.7.1"></a>
### [0.7.1](/compare/0.7.0...0.7.1)

> 2026-11-30

#### 🩹 Fixes

* **e2e:** cut kubectl-run deletion notice off binary downloads
* **renovate:** automerge non-major github-actions updates

#### 🏡 Chore

* **release:** prepare 0.7.1

#### 📖 Documentation

* document 30s limit and operator-sidecar workaround

#### ✅ Tests

* **backup:** cover multipart upload path for dumps over 5GB


<a name="0.7.0"></a>
### [0.7.0](/compare/0.6.0...0.7.0)

> 2026-11-30

#### 🩹 Fixes

* **lint:** wrap long lines, nolint deprecated manager, fix unparam

#### 🏡 Chore

* **release:** prepare 0.7.0

#### 🚀 Enhancements

* **backup:** verify uploads with SHA-256 and full-object CRC


<a name="0.6.0"></a>
### [0.6.0](/compare/0.5.3...0.6.0)

> 2026-11-30

#### 🩹 Fixes

* ignore backups of other plugins
* **release:** scope release notes to current version and credit contributors

#### 🏡 Chore

* **deps:** update renovatebot/github-action action to v48
* **release:** prepare 0.6.0

#### 🚀 Enhancements

* **reconciler:** log ignored backups of other plugins

#### 💅 Refactors

* **reconciler:** rename extractParameters to extractOwnPluginParameters

#### ✅ Tests

* **reconciler:** cover own-plugin handling


<a name="0.5.3"></a>
### [0.5.3](/compare/0.5.2...0.5.3)

> 2026-11-16

#### 🩹 Fixes

* **deps:** update module github.com/cloudnative-pg/machinery to v0.6.1
* **deps:** update aws-sdk-go-v2 monorepo
* **deps:** update module github.com/cloudnative-pg/api to v1.30.0 (#5)
* **deps:** update module github.com/cucumber/godog to v0.16.0
* **deps:** update kubernetes to v0.37.2 (#3)
* **deps:** update aws-sdk-go-v2 monorepo (#2)

#### 🏡 Chore

* **deps:** update renovatebot/github-action action to v46.3.14 (#11)
* **deps:** update github-actions
* **deps:** update renovatebot/github-action action to v46.3.13 (#4)


<a name="0.5.2"></a>
### [0.5.2](/compare/0.5.0...0.5.2)

> 2026-11-06

#### 🩹 Fixes

* **build:** multiarch image build for amd64 and arm64

#### 🏡 Chore

* **release:** prepare 0.5.2
* **release:** use plain semver tags without v prefix
* **release:** prepare v0.5.1


<a name="0.5.0"></a>
### 0.5.0

> 2026-11-05

#### 🩹 Fixes

* emit backup status once per backup
* avoid redundant plugin status reconciles
* set CNPG backup status phase
* skip inaccessible databases during discovery
* correct changelog extraction and remove duplicate entries
* enable standalone plugin startup with mtls
* **ci:** cache trivy db on runner disk, skip gha cache
* **ci:** drop gha docker cache
* **ci:** yaml syntax in release-notes heredoc block
* **docker:** cross-compile for target arch, drop gosu, upgrade alpine packages

#### 🏡 Chore

* add shikai release task
* wire e2e test workflow
* **deps:** bump go dependencies, go 1.27, pull fresh base images
* **release:** prepare v0.4.0
* **release:** prepare v0.3.3
* **release:** prepare v0.3.2
* **release:** prepare v0.3.1
* **release:** prepare v0.3.0
* **release:** prepare v0.2.0
* **release:** prepare v0.1.2
* **release:** prepare v0.1.1
* **release:** prepare v0.1.0

#### 📖 Documentation

* document one-time (ad-hoc) Backup in addition to ScheduledBackup
* add MIT license file
* document supported postgres versions in readme and release body
* explain cnpg plugin tls setup
* add ghcr quickstart
* show explicit s3 secret keys
* document taskfile and s3 secret refs
* add deployment and usage examples

#### 🚀 Enhancements

* configure backup user and inaccessible database handling
* select pg_dump by server version
* add timestamp object key placeholder
* support configurable backup object keys
* support per-backup s3 secrets
* implement cnpg pgdump backup plugin
* **config:** add bucket_secret_name / bucket_secret_key parameters
* **e2e:** seed sample data and add optional restore from S3 test
* **release:** draft first, publish after reports attached
* **release:** attach trivy report and sbom to github release
* **workflows:** align pipelines with s3ops/ghops (ci, test, lint, releases, renovate)
* **workflows:** Added docker build workflow

#### 💅 Refactors

* remove deployment s3 configuration

#### ✅ Tests

* run e2e in delegated rootless podman scope
* parallelize e2e postgres versions
* make e2e suite work with podman kind
* add kind cucumber e2e suite
* cover backup retention and config parsing



# Changelog

## Version History

* [0.10.1](#0.10.1)
* [0.10.0](#0.10.0)
* [0.9.0](#0.9.0)
* [0.8.1](#0.8.1)
* [0.8.0](#0.8.0)
* [0.7.2](#0.7.2)
* [0.7.1](#0.7.1)
* [0.7.0](#0.7.0)
* [0.6.0](#0.6.0)
* [0.5.3](#0.5.3)
* [0.5.2](#0.5.2)
* [0.5.0](#0.5.0)

## Changes

<a name="0.10.1"></a>
### [0.10.1](/compare/0.10.0...0.10.1)

> 2026-12-07

#### ✅ Tests

* **e2e:** run scenarios as parallel Go tests with shared setup


<a name="0.10.0"></a>
### [0.10.0](/compare/0.9.0...0.10.0)

> 2026-12-07

#### 🩹 Fixes

* **backup:** address compression review feedback
* **ci:** use gomodTidyE so Renovate still updates go.sum when tidy reports unresolvable imports
* **deps:** update go.sum for k8s.io/utils digest
* **deps:** update go.sum for aws-sdk-go-v2 monorepo

#### 🏡 Chore

* **deps:** update k8s.io/utils digest to 229abab
* **deps:** update aws-sdk-go-v2 monorepo
* **release:** prepare 0.10.0

#### 🚀 Enhancements

* pg_dump compression backup parameter
* **backup:** validate compression and cover it in e2e

#### 💅 Refactors

* **backup:** rename dumpArgs to pgDumpArgs

#### ✅ Tests

* **config:** wrap long lines flagged by lll
* **e2e:** cover backups as the default app user
* **e2e:** cover retention of dumps and sidecars
* **e2e:** cover custom object key templates
* **e2e:** cover ad-hoc Backup resources
* **e2e:** put the compression parameter on its own manifest line


<a name="0.9.0"></a>
### [0.9.0](/compare/0.8.1...0.9.0)

> 2026-12-07

#### 🏡 Chore

* **release:** prepare 0.9.0

#### 🚀 Enhancements

* drop PostgreSQL 14 support


<a name="0.8.1"></a>
### [0.8.1](/compare/0.8.0...0.8.1)

> 2026-12-07

#### 🩹 Fixes

* **backup:** never skip local CRC verification
* **deps:** run go mod tidy for aws-sdk-go-v2 monorepo update
* **deps:** update go.sum for machinery v0.7.1
* **release:** credit Co-authored-by contributors in release notes
* **renovate:** use full image so gomodTidy has a Go toolchain

#### 🏡 Chore

* **deps:** update renovatebot/github-action action to v48.0.2
* **deps:** update aws-sdk-go-v2 monorepo
* **deps:** update module github.com/cloudnative-pg/machinery to v0.7.1

#### 🚀 Enhancements

* verify the stored CRC64NVME against the local dump


<a name="0.8.0"></a>
### [0.8.0](/compare/0.7.2...0.8.0)

> 2026-11-30

#### 🩹 Fixes

* **deps:** update aws-sdk-go-v2 monorepo (#12)
* **deps:** update go.sum for machinery v0.7.0
* **deps:** update module github.com/cloudnative-pg/machinery to v0.7.0
* **e2e:** exclude .git from docker build context
* **renovate:** pin Go toolchain for artifacts and use chore for dep bumps (#30)

#### 🏡 Chore

* **release:** prepare 0.8.0

#### 📖 Documentation

* remove long-backup section, mark operator-sidecar as legacy


<a name="0.7.2"></a>
### [0.7.2](/compare/0.7.1...0.7.2)

> 2026-11-30

#### 🩹 Fixes

* **deps:** update kubernetes to v0.37.3 (#19)
* **docker:** pull base images via mirror.gcr.io to avoid rate limits

#### 🏡 Chore

* **deps:** update github-actions
* **release:** prepare 0.7.2


<a name="0.7.1"></a>
### [0.7.1](/compare/0.7.0...0.7.1)

> 2026-11-30

#### 🩹 Fixes

* **e2e:** cut kubectl-run deletion notice off binary downloads
* **renovate:** automerge non-major github-actions updates

#### 🏡 Chore

* **release:** prepare 0.7.1

#### 📖 Documentation

* document 30s limit and operator-sidecar workaround

#### ✅ Tests

* **backup:** cover multipart upload path for dumps over 5GB


<a name="0.7.0"></a>
### [0.7.0](/compare/0.6.0...0.7.0)

> 2026-11-30

#### 🩹 Fixes

* **lint:** wrap long lines, nolint deprecated manager, fix unparam

#### 🏡 Chore

* **release:** prepare 0.7.0

#### 🚀 Enhancements

* **backup:** verify uploads with SHA-256 and full-object CRC


<a name="0.6.0"></a>
### [0.6.0](/compare/0.5.3...0.6.0)

> 2026-11-30

#### 🩹 Fixes

* ignore backups of other plugins
* **release:** scope release notes to current version and credit contributors

#### 🏡 Chore

* **deps:** update renovatebot/github-action action to v48
* **release:** prepare 0.6.0

#### 🚀 Enhancements

* **reconciler:** log ignored backups of other plugins

#### 💅 Refactors

* **reconciler:** rename extractParameters to extractOwnPluginParameters

#### ✅ Tests

* **reconciler:** cover own-plugin handling


<a name="0.5.3"></a>
### [0.5.3](/compare/0.5.2...0.5.3)

> 2026-11-16

#### 🩹 Fixes

* **deps:** update module github.com/cloudnative-pg/machinery to v0.6.1
* **deps:** update aws-sdk-go-v2 monorepo
* **deps:** update module github.com/cloudnative-pg/api to v1.30.0 (#5)
* **deps:** update module github.com/cucumber/godog to v0.16.0
* **deps:** update kubernetes to v0.37.2 (#3)
* **deps:** update aws-sdk-go-v2 monorepo (#2)

#### 🏡 Chore

* **deps:** update renovatebot/github-action action to v46.3.14 (#11)
* **deps:** update github-actions
* **deps:** update renovatebot/github-action action to v46.3.13 (#4)


<a name="0.5.2"></a>
### [0.5.2](/compare/0.5.0...0.5.2)

> 2026-11-06

#### 🩹 Fixes

* **build:** multiarch image build for amd64 and arm64

#### 🏡 Chore

* **release:** prepare 0.5.2
* **release:** use plain semver tags without v prefix
* **release:** prepare v0.5.1


<a name="0.5.0"></a>
### 0.5.0

> 2026-11-05

#### 🩹 Fixes

* emit backup status once per backup
* avoid redundant plugin status reconciles
* set CNPG backup status phase
* skip inaccessible databases during discovery
* correct changelog extraction and remove duplicate entries
* enable standalone plugin startup with mtls
* **ci:** cache trivy db on runner disk, skip gha cache
* **ci:** drop gha docker cache
* **ci:** yaml syntax in release-notes heredoc block
* **docker:** cross-compile for target arch, drop gosu, upgrade alpine packages

#### 🏡 Chore

* add shikai release task
* wire e2e test workflow
* **deps:** bump go dependencies, go 1.27, pull fresh base images
* **release:** prepare v0.4.0
* **release:** prepare v0.3.3
* **release:** prepare v0.3.2
* **release:** prepare v0.3.1
* **release:** prepare v0.3.0
* **release:** prepare v0.2.0
* **release:** prepare v0.1.2
* **release:** prepare v0.1.1
* **release:** prepare v0.1.0

#### 📖 Documentation

* document one-time (ad-hoc) Backup in addition to ScheduledBackup
* add MIT license file
* document supported postgres versions in readme and release body
* explain cnpg plugin tls setup
* add ghcr quickstart
* show explicit s3 secret keys
* document taskfile and s3 secret refs
* add deployment and usage examples

#### 🚀 Enhancements

* configure backup user and inaccessible database handling
* select pg_dump by server version
* add timestamp object key placeholder
* support configurable backup object keys
* support per-backup s3 secrets
* implement cnpg pgdump backup plugin
* **config:** add bucket_secret_name / bucket_secret_key parameters
* **e2e:** seed sample data and add optional restore from S3 test
* **release:** draft first, publish after reports attached
* **release:** attach trivy report and sbom to github release
* **workflows:** align pipelines with s3ops/ghops (ci, test, lint, releases, renovate)
* **workflows:** Added docker build workflow

#### 💅 Refactors

* remove deployment s3 configuration

#### ✅ Tests

* run e2e in delegated rootless podman scope
* parallelize e2e postgres versions
* make e2e suite work with podman kind
* add kind cucumber e2e suite
* cover backup retention and config parsing



# Changelog

## Version History

* [0.10.0](#0.10.0)
* [0.9.0](#0.9.0)
* [0.8.1](#0.8.1)
* [0.8.0](#0.8.0)
* [0.7.2](#0.7.2)
* [0.7.1](#0.7.1)
* [0.7.0](#0.7.0)
* [0.6.0](#0.6.0)
* [0.5.3](#0.5.3)
* [0.5.2](#0.5.2)
* [0.5.0](#0.5.0)

## Changes

<a name="0.10.0"></a>
### [0.10.0](/compare/0.9.0...0.10.0)

> 2026-12-07

#### 🩹 Fixes

* **backup:** address compression review feedback
* **ci:** use gomodTidyE so Renovate still updates go.sum when tidy reports unresolvable imports
* **deps:** update go.sum for k8s.io/utils digest
* **deps:** update go.sum for aws-sdk-go-v2 monorepo

#### 🏡 Chore

* **deps:** update k8s.io/utils digest to 229abab
* **deps:** update aws-sdk-go-v2 monorepo

#### 🚀 Enhancements

* pg_dump compression backup parameter
* **backup:** validate compression and cover it in e2e

#### 💅 Refactors

* **backup:** rename dumpArgs to pgDumpArgs

#### ✅ Tests

* **config:** wrap long lines flagged by lll
* **e2e:** cover backups as the default app user
* **e2e:** cover retention of dumps and sidecars
* **e2e:** cover custom object key templates
* **e2e:** cover ad-hoc Backup resources
* **e2e:** put the compression parameter on its own manifest line


<a name="0.9.0"></a>
### [0.9.0](/compare/0.8.1...0.9.0)

> 2026-12-07

#### 🏡 Chore

* **release:** prepare 0.9.0

#### 🚀 Enhancements

* drop PostgreSQL 14 support


<a name="0.8.1"></a>
### [0.8.1](/compare/0.8.0...0.8.1)

> 2026-12-07

#### 🩹 Fixes

* **backup:** never skip local CRC verification
* **deps:** run go mod tidy for aws-sdk-go-v2 monorepo update
* **deps:** update go.sum for machinery v0.7.1
* **release:** credit Co-authored-by contributors in release notes
* **renovate:** use full image so gomodTidy has a Go toolchain

#### 🏡 Chore

* **deps:** update renovatebot/github-action action to v48.0.2
* **deps:** update aws-sdk-go-v2 monorepo
* **deps:** update module github.com/cloudnative-pg/machinery to v0.7.1

#### 🚀 Enhancements

* verify the stored CRC64NVME against the local dump


<a name="0.8.0"></a>
### [0.8.0](/compare/0.7.2...0.8.0)

> 2026-11-30

#### 🩹 Fixes

* **deps:** update aws-sdk-go-v2 monorepo (#12)
* **deps:** update go.sum for machinery v0.7.0
* **deps:** update module github.com/cloudnative-pg/machinery to v0.7.0
* **e2e:** exclude .git from docker build context
* **renovate:** pin Go toolchain for artifacts and use chore for dep bumps (#30)

#### 🏡 Chore

* **release:** prepare 0.8.0

#### 📖 Documentation

* remove long-backup section, mark operator-sidecar as legacy


<a name="0.7.2"></a>
### [0.7.2](/compare/0.7.1...0.7.2)

> 2026-11-30

#### 🩹 Fixes

* **deps:** update kubernetes to v0.37.3 (#19)
* **docker:** pull base images via mirror.gcr.io to avoid rate limits

#### 🏡 Chore

* **deps:** update github-actions
* **release:** prepare 0.7.2


<a name="0.7.1"></a>
### [0.7.1](/compare/0.7.0...0.7.1)

> 2026-11-30

#### 🩹 Fixes

* **e2e:** cut kubectl-run deletion notice off binary downloads
* **renovate:** automerge non-major github-actions updates

#### 🏡 Chore

* **release:** prepare 0.7.1

#### 📖 Documentation

* document 30s limit and operator-sidecar workaround

#### ✅ Tests

* **backup:** cover multipart upload path for dumps over 5GB


<a name="0.7.0"></a>
### [0.7.0](/compare/0.6.0...0.7.0)

> 2026-11-30

#### 🩹 Fixes

* **lint:** wrap long lines, nolint deprecated manager, fix unparam

#### 🏡 Chore

* **release:** prepare 0.7.0

#### 🚀 Enhancements

* **backup:** verify uploads with SHA-256 and full-object CRC


<a name="0.6.0"></a>
### [0.6.0](/compare/0.5.3...0.6.0)

> 2026-11-30

#### 🩹 Fixes

* ignore backups of other plugins
* **release:** scope release notes to current version and credit contributors

#### 🏡 Chore

* **deps:** update renovatebot/github-action action to v48
* **release:** prepare 0.6.0

#### 🚀 Enhancements

* **reconciler:** log ignored backups of other plugins

#### 💅 Refactors

* **reconciler:** rename extractParameters to extractOwnPluginParameters

#### ✅ Tests

* **reconciler:** cover own-plugin handling


<a name="0.5.3"></a>
### [0.5.3](/compare/0.5.2...0.5.3)

> 2026-11-16

#### 🩹 Fixes

* **deps:** update module github.com/cloudnative-pg/machinery to v0.6.1
* **deps:** update aws-sdk-go-v2 monorepo
* **deps:** update module github.com/cloudnative-pg/api to v1.30.0 (#5)
* **deps:** update module github.com/cucumber/godog to v0.16.0
* **deps:** update kubernetes to v0.37.2 (#3)
* **deps:** update aws-sdk-go-v2 monorepo (#2)

#### 🏡 Chore

* **deps:** update renovatebot/github-action action to v46.3.14 (#11)
* **deps:** update github-actions
* **deps:** update renovatebot/github-action action to v46.3.13 (#4)


<a name="0.5.2"></a>
### [0.5.2](/compare/0.5.0...0.5.2)

> 2026-11-06

#### 🩹 Fixes

* **build:** multiarch image build for amd64 and arm64

#### 🏡 Chore

* **release:** prepare 0.5.2
* **release:** use plain semver tags without v prefix
* **release:** prepare v0.5.1


<a name="0.5.0"></a>
### 0.5.0

> 2026-11-05

#### 🩹 Fixes

* emit backup status once per backup
* avoid redundant plugin status reconciles
* set CNPG backup status phase
* skip inaccessible databases during discovery
* correct changelog extraction and remove duplicate entries
* enable standalone plugin startup with mtls
* **ci:** cache trivy db on runner disk, skip gha cache
* **ci:** drop gha docker cache
* **ci:** yaml syntax in release-notes heredoc block
* **docker:** cross-compile for target arch, drop gosu, upgrade alpine packages

#### 🏡 Chore

* add shikai release task
* wire e2e test workflow
* **deps:** bump go dependencies, go 1.27, pull fresh base images
* **release:** prepare v0.4.0
* **release:** prepare v0.3.3
* **release:** prepare v0.3.2
* **release:** prepare v0.3.1
* **release:** prepare v0.3.0
* **release:** prepare v0.2.0
* **release:** prepare v0.1.2
* **release:** prepare v0.1.1
* **release:** prepare v0.1.0

#### 📖 Documentation

* document one-time (ad-hoc) Backup in addition to ScheduledBackup
* add MIT license file
* document supported postgres versions in readme and release body
* explain cnpg plugin tls setup
* add ghcr quickstart
* show explicit s3 secret keys
* document taskfile and s3 secret refs
* add deployment and usage examples

#### 🚀 Enhancements

* configure backup user and inaccessible database handling
* select pg_dump by server version
* add timestamp object key placeholder
* support configurable backup object keys
* support per-backup s3 secrets
* implement cnpg pgdump backup plugin
* **config:** add bucket_secret_name / bucket_secret_key parameters
* **e2e:** seed sample data and add optional restore from S3 test
* **release:** draft first, publish after reports attached
* **release:** attach trivy report and sbom to github release
* **workflows:** align pipelines with s3ops/ghops (ci, test, lint, releases, renovate)
* **workflows:** Added docker build workflow

#### 💅 Refactors

* remove deployment s3 configuration

#### ✅ Tests

* run e2e in delegated rootless podman scope
* parallelize e2e postgres versions
* make e2e suite work with podman kind
* add kind cucumber e2e suite
* cover backup retention and config parsing



# Changelog

## Version History

* [0.9.0](#0.9.0)
* [0.8.1](#0.8.1)
* [0.8.0](#0.8.0)
* [0.7.2](#0.7.2)
* [0.7.1](#0.7.1)
* [0.7.0](#0.7.0)
* [0.6.0](#0.6.0)
* [0.5.3](#0.5.3)
* [0.5.2](#0.5.2)
* [0.5.0](#0.5.0)

## Changes

<a name="0.9.0"></a>
### [0.9.0](/compare/0.8.1...0.9.0)

> 2026-12-02

#### 🚀 Enhancements

* drop PostgreSQL 14 support


<a name="0.8.1"></a>
### [0.8.1](/compare/0.8.0...0.8.1)

> 2026-12-07

#### 🩹 Fixes

* **backup:** never skip local CRC verification
* **deps:** run go mod tidy for aws-sdk-go-v2 monorepo update
* **deps:** update go.sum for machinery v0.7.1
* **release:** credit Co-authored-by contributors in release notes
* **renovate:** use full image so gomodTidy has a Go toolchain

#### 🏡 Chore

* **deps:** update renovatebot/github-action action to v48.0.2
* **deps:** update aws-sdk-go-v2 monorepo
* **deps:** update module github.com/cloudnative-pg/machinery to v0.7.1

#### 🚀 Enhancements

* verify the stored CRC64NVME against the local dump


<a name="0.8.0"></a>
### [0.8.0](/compare/0.7.2...0.8.0)

> 2026-11-30

#### 🩹 Fixes

* **deps:** update aws-sdk-go-v2 monorepo (#12)
* **deps:** update go.sum for machinery v0.7.0
* **deps:** update module github.com/cloudnative-pg/machinery to v0.7.0
* **e2e:** exclude .git from docker build context
* **renovate:** pin Go toolchain for artifacts and use chore for dep bumps (#30)

#### 🏡 Chore

* **release:** prepare 0.8.0

#### 📖 Documentation

* remove long-backup section, mark operator-sidecar as legacy


<a name="0.7.2"></a>
### [0.7.2](/compare/0.7.1...0.7.2)

> 2026-11-30

#### 🩹 Fixes

* **deps:** update kubernetes to v0.37.3 (#19)
* **docker:** pull base images via mirror.gcr.io to avoid rate limits

#### 🏡 Chore

* **deps:** update github-actions
* **release:** prepare 0.7.2


<a name="0.7.1"></a>
### [0.7.1](/compare/0.7.0...0.7.1)

> 2026-11-30

#### 🩹 Fixes

* **e2e:** cut kubectl-run deletion notice off binary downloads
* **renovate:** automerge non-major github-actions updates

#### 🏡 Chore

* **release:** prepare 0.7.1

#### 📖 Documentation

* document 30s limit and operator-sidecar workaround

#### ✅ Tests

* **backup:** cover multipart upload path for dumps over 5GB


<a name="0.7.0"></a>
### [0.7.0](/compare/0.6.0...0.7.0)

> 2026-11-30

#### 🩹 Fixes

* **lint:** wrap long lines, nolint deprecated manager, fix unparam

#### 🏡 Chore

* **release:** prepare 0.7.0

#### 🚀 Enhancements

* **backup:** verify uploads with SHA-256 and full-object CRC


<a name="0.6.0"></a>
### [0.6.0](/compare/0.5.3...0.6.0)

> 2026-11-30

#### 🩹 Fixes

* ignore backups of other plugins
* **release:** scope release notes to current version and credit contributors

#### 🏡 Chore

* **deps:** update renovatebot/github-action action to v48
* **release:** prepare 0.6.0

#### 🚀 Enhancements

* **reconciler:** log ignored backups of other plugins

#### 💅 Refactors

* **reconciler:** rename extractParameters to extractOwnPluginParameters

#### ✅ Tests

* **reconciler:** cover own-plugin handling


<a name="0.5.3"></a>
### [0.5.3](/compare/0.5.2...0.5.3)

> 2026-11-16

#### 🩹 Fixes

* **deps:** update module github.com/cloudnative-pg/machinery to v0.6.1
* **deps:** update aws-sdk-go-v2 monorepo
* **deps:** update module github.com/cloudnative-pg/api to v1.30.0 (#5)
* **deps:** update module github.com/cucumber/godog to v0.16.0
* **deps:** update kubernetes to v0.37.2 (#3)
* **deps:** update aws-sdk-go-v2 monorepo (#2)

#### 🏡 Chore

* **deps:** update renovatebot/github-action action to v46.3.14 (#11)
* **deps:** update github-actions
* **deps:** update renovatebot/github-action action to v46.3.13 (#4)


<a name="0.5.2"></a>
### [0.5.2](/compare/0.5.0...0.5.2)

> 2026-11-06

#### 🩹 Fixes

* **build:** multiarch image build for amd64 and arm64

#### 🏡 Chore

* **release:** prepare 0.5.2
* **release:** use plain semver tags without v prefix
* **release:** prepare v0.5.1


<a name="0.5.0"></a>
### 0.5.0

> 2026-11-05

#### 🩹 Fixes

* emit backup status once per backup
* avoid redundant plugin status reconciles
* set CNPG backup status phase
* skip inaccessible databases during discovery
* correct changelog extraction and remove duplicate entries
* enable standalone plugin startup with mtls
* **ci:** cache trivy db on runner disk, skip gha cache
* **ci:** drop gha docker cache
* **ci:** yaml syntax in release-notes heredoc block
* **docker:** cross-compile for target arch, drop gosu, upgrade alpine packages

#### 🏡 Chore

* add shikai release task
* wire e2e test workflow
* **deps:** bump go dependencies, go 1.27, pull fresh base images
* **release:** prepare v0.4.0
* **release:** prepare v0.3.3
* **release:** prepare v0.3.2
* **release:** prepare v0.3.1
* **release:** prepare v0.3.0
* **release:** prepare v0.2.0
* **release:** prepare v0.1.2
* **release:** prepare v0.1.1
* **release:** prepare v0.1.0

#### 📖 Documentation

* document one-time (ad-hoc) Backup in addition to ScheduledBackup
* add MIT license file
* document supported postgres versions in readme and release body
* explain cnpg plugin tls setup
* add ghcr quickstart
* show explicit s3 secret keys
* document taskfile and s3 secret refs
* add deployment and usage examples

#### 🚀 Enhancements

* configure backup user and inaccessible database handling
* select pg_dump by server version
* add timestamp object key placeholder
* support configurable backup object keys
* support per-backup s3 secrets
* implement cnpg pgdump backup plugin
* **config:** add bucket_secret_name / bucket_secret_key parameters
* **e2e:** seed sample data and add optional restore from S3 test
* **release:** draft first, publish after reports attached
* **release:** attach trivy report and sbom to github release
* **workflows:** align pipelines with s3ops/ghops (ci, test, lint, releases, renovate)
* **workflows:** Added docker build workflow

#### 💅 Refactors

* remove deployment s3 configuration

#### ✅ Tests

* run e2e in delegated rootless podman scope
* parallelize e2e postgres versions
* make e2e suite work with podman kind
* add kind cucumber e2e suite
* cover backup retention and config parsing



# Changelog

## Version History

* [0.8.0](#0.8.0)
* [0.7.2](#0.7.2)
* [0.7.1](#0.7.1)
* [0.7.0](#0.7.0)
* [0.6.0](#0.6.0)
* [0.5.3](#0.5.3)
* [0.5.2](#0.5.2)
* [0.5.0](#0.5.0)

## Changes

<a name="0.8.0"></a>
### [0.8.0](/compare/0.7.2...0.8.0)

> 2026-11-30

#### 🩹 Fixes

* **deps:** update aws-sdk-go-v2 monorepo (#12)
* **deps:** update go.sum for machinery v0.7.0
* **deps:** update module github.com/cloudnative-pg/machinery to v0.7.0
* **e2e:** exclude .git from docker build context
* **renovate:** pin Go toolchain for artifacts and use chore for dep bumps (#30)

#### 📖 Documentation

* remove long-backup section, mark operator-sidecar as legacy


<a name="0.7.2"></a>
### [0.7.2](/compare/0.7.1...0.7.2)

> 2026-11-30

#### 🩹 Fixes

* **deps:** update kubernetes to v0.37.3 (#19)
* **docker:** pull base images via mirror.gcr.io to avoid rate limits

#### 🏡 Chore

* **deps:** update github-actions
* **release:** prepare 0.7.2


<a name="0.7.1"></a>
### [0.7.1](/compare/0.7.0...0.7.1)

> 2026-11-30

#### 🩹 Fixes

* **e2e:** cut kubectl-run deletion notice off binary downloads
* **renovate:** automerge non-major github-actions updates

#### 🏡 Chore

* **release:** prepare 0.7.1

#### 📖 Documentation

* document 30s limit and operator-sidecar workaround

#### ✅ Tests

* **backup:** cover multipart upload path for dumps over 5GB


<a name="0.7.0"></a>
### [0.7.0](/compare/0.6.0...0.7.0)

> 2026-11-30

#### 🩹 Fixes

* **lint:** wrap long lines, nolint deprecated manager, fix unparam

#### 🏡 Chore

* **release:** prepare 0.7.0

#### 🚀 Enhancements

* **backup:** verify uploads with SHA-256 and full-object CRC


<a name="0.6.0"></a>
### [0.6.0](/compare/0.5.3...0.6.0)

> 2026-11-30

#### 🩹 Fixes

* ignore backups of other plugins
* **release:** scope release notes to current version and credit contributors

#### 🏡 Chore

* **deps:** update renovatebot/github-action action to v48
* **release:** prepare 0.6.0

#### 🚀 Enhancements

* **reconciler:** log ignored backups of other plugins

#### 💅 Refactors

* **reconciler:** rename extractParameters to extractOwnPluginParameters

#### ✅ Tests

* **reconciler:** cover own-plugin handling


<a name="0.5.3"></a>
### [0.5.3](/compare/0.5.2...0.5.3)

> 2026-11-16

#### 🩹 Fixes

* **deps:** update module github.com/cloudnative-pg/machinery to v0.6.1
* **deps:** update aws-sdk-go-v2 monorepo
* **deps:** update module github.com/cloudnative-pg/api to v1.30.0 (#5)
* **deps:** update module github.com/cucumber/godog to v0.16.0
* **deps:** update kubernetes to v0.37.2 (#3)
* **deps:** update aws-sdk-go-v2 monorepo (#2)

#### 🏡 Chore

* **deps:** update renovatebot/github-action action to v46.3.14 (#11)
* **deps:** update github-actions
* **deps:** update renovatebot/github-action action to v46.3.13 (#4)


<a name="0.5.2"></a>
### [0.5.2](/compare/0.5.0...0.5.2)

> 2026-11-06

#### 🩹 Fixes

* **build:** multiarch image build for amd64 and arm64

#### 🏡 Chore

* **release:** prepare 0.5.2
* **release:** use plain semver tags without v prefix
* **release:** prepare v0.5.1


<a name="0.5.0"></a>
### 0.5.0

> 2026-11-05

#### 🩹 Fixes

* emit backup status once per backup
* avoid redundant plugin status reconciles
* set CNPG backup status phase
* skip inaccessible databases during discovery
* correct changelog extraction and remove duplicate entries
* enable standalone plugin startup with mtls
* **ci:** cache trivy db on runner disk, skip gha cache
* **ci:** drop gha docker cache
* **ci:** yaml syntax in release-notes heredoc block
* **docker:** cross-compile for target arch, drop gosu, upgrade alpine packages

#### 🏡 Chore

* add shikai release task
* wire e2e test workflow
* **deps:** bump go dependencies, go 1.27, pull fresh base images
* **release:** prepare v0.4.0
* **release:** prepare v0.3.3
* **release:** prepare v0.3.2
* **release:** prepare v0.3.1
* **release:** prepare v0.3.0
* **release:** prepare v0.2.0
* **release:** prepare v0.1.2
* **release:** prepare v0.1.1
* **release:** prepare v0.1.0

#### 📖 Documentation

* document one-time (ad-hoc) Backup in addition to ScheduledBackup
* add MIT license file
* document supported postgres versions in readme and release body
* explain cnpg plugin tls setup
* add ghcr quickstart
* show explicit s3 secret keys
* document taskfile and s3 secret refs
* add deployment and usage examples

#### 🚀 Enhancements

* configure backup user and inaccessible database handling
* select pg_dump by server version
* add timestamp object key placeholder
* support configurable backup object keys
* support per-backup s3 secrets
* implement cnpg pgdump backup plugin
* **config:** add bucket_secret_name / bucket_secret_key parameters
* **e2e:** seed sample data and add optional restore from S3 test
* **release:** draft first, publish after reports attached
* **release:** attach trivy report and sbom to github release
* **workflows:** align pipelines with s3ops/ghops (ci, test, lint, releases, renovate)
* **workflows:** Added docker build workflow

#### 💅 Refactors

* remove deployment s3 configuration

#### ✅ Tests

* run e2e in delegated rootless podman scope
* parallelize e2e postgres versions
* make e2e suite work with podman kind
* add kind cucumber e2e suite
* cover backup retention and config parsing



# Changelog

## Version History

* [0.7.2](#0.7.2)
* [0.7.1](#0.7.1)
* [0.7.0](#0.7.0)
* [0.6.0](#0.6.0)
* [0.5.3](#0.5.3)
* [0.5.2](#0.5.2)
* [0.5.0](#0.5.0)

## Changes

<a name="0.7.2"></a>
### [0.7.2](/compare/0.7.1...0.7.2)

> 2026-11-30

#### 🩹 Fixes

* **deps:** update kubernetes to v0.37.3 (#19)
* **docker:** pull base images via mirror.gcr.io to avoid rate limits

#### 🏡 Chore

* **deps:** update github-actions
* **release:** prepare 0.7.2


<a name="0.7.1"></a>
### [0.7.1](/compare/0.7.0...0.7.1)

> 2026-11-30

#### 🩹 Fixes

* **e2e:** cut kubectl-run deletion notice off binary downloads
* **renovate:** automerge non-major github-actions updates

#### 🏡 Chore

* **release:** prepare 0.7.1

#### 📖 Documentation

* document 30s limit and operator-sidecar workaround

#### ✅ Tests

* **backup:** cover multipart upload path for dumps over 5GB


<a name="0.7.0"></a>
### [0.7.0](/compare/0.6.0...0.7.0)

> 2026-11-30

#### 🩹 Fixes

* **lint:** wrap long lines, nolint deprecated manager, fix unparam

#### 🏡 Chore

* **release:** prepare 0.7.0

#### 🚀 Enhancements

* **backup:** verify uploads with SHA-256 and full-object CRC


<a name="0.6.0"></a>
### [0.6.0](/compare/0.5.3...0.6.0)

> 2026-11-30

#### 🩹 Fixes

* ignore backups of other plugins
* **release:** scope release notes to current version and credit contributors

#### 🏡 Chore

* **deps:** update renovatebot/github-action action to v48
* **release:** prepare 0.6.0

#### 🚀 Enhancements

* **reconciler:** log ignored backups of other plugins

#### 💅 Refactors

* **reconciler:** rename extractParameters to extractOwnPluginParameters

#### ✅ Tests

* **reconciler:** cover own-plugin handling


<a name="0.5.3"></a>
### [0.5.3](/compare/0.5.2...0.5.3)

> 2026-11-16

#### 🩹 Fixes

* **deps:** update module github.com/cloudnative-pg/machinery to v0.6.1
* **deps:** update aws-sdk-go-v2 monorepo
* **deps:** update module github.com/cloudnative-pg/api to v1.30.0 (#5)
* **deps:** update module github.com/cucumber/godog to v0.16.0
* **deps:** update kubernetes to v0.37.2 (#3)
* **deps:** update aws-sdk-go-v2 monorepo (#2)

#### 🏡 Chore

* **deps:** update renovatebot/github-action action to v46.3.14 (#11)
* **deps:** update github-actions
* **deps:** update renovatebot/github-action action to v46.3.13 (#4)


<a name="0.5.2"></a>
### [0.5.2](/compare/0.5.0...0.5.2)

> 2026-11-06

#### 🩹 Fixes

* **build:** multiarch image build for amd64 and arm64

#### 🏡 Chore

* **release:** prepare 0.5.2
* **release:** use plain semver tags without v prefix
* **release:** prepare v0.5.1


<a name="0.5.0"></a>
### 0.5.0

> 2026-11-05

#### 🩹 Fixes

* emit backup status once per backup
* avoid redundant plugin status reconciles
* set CNPG backup status phase
* skip inaccessible databases during discovery
* correct changelog extraction and remove duplicate entries
* enable standalone plugin startup with mtls
* **ci:** cache trivy db on runner disk, skip gha cache
* **ci:** drop gha docker cache
* **ci:** yaml syntax in release-notes heredoc block
* **docker:** cross-compile for target arch, drop gosu, upgrade alpine packages

#### 🏡 Chore

* add shikai release task
* wire e2e test workflow
* **deps:** bump go dependencies, go 1.27, pull fresh base images
* **release:** prepare v0.4.0
* **release:** prepare v0.3.3
* **release:** prepare v0.3.2
* **release:** prepare v0.3.1
* **release:** prepare v0.3.0
* **release:** prepare v0.2.0
* **release:** prepare v0.1.2
* **release:** prepare v0.1.1
* **release:** prepare v0.1.0

#### 📖 Documentation

* document one-time (ad-hoc) Backup in addition to ScheduledBackup
* add MIT license file
* document supported postgres versions in readme and release body
* explain cnpg plugin tls setup
* add ghcr quickstart
* show explicit s3 secret keys
* document taskfile and s3 secret refs
* add deployment and usage examples

#### 🚀 Enhancements

* configure backup user and inaccessible database handling
* select pg_dump by server version
* add timestamp object key placeholder
* support configurable backup object keys
* support per-backup s3 secrets
* implement cnpg pgdump backup plugin
* **config:** add bucket_secret_name / bucket_secret_key parameters
* **e2e:** seed sample data and add optional restore from S3 test
* **release:** draft first, publish after reports attached
* **release:** attach trivy report and sbom to github release
* **workflows:** align pipelines with s3ops/ghops (ci, test, lint, releases, renovate)
* **workflows:** Added docker build workflow

#### 💅 Refactors

* remove deployment s3 configuration

#### ✅ Tests

* run e2e in delegated rootless podman scope
* parallelize e2e postgres versions
* make e2e suite work with podman kind
* add kind cucumber e2e suite
* cover backup retention and config parsing

