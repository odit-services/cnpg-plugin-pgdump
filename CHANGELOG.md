# Changelog

## Version History

* [0.7.1](#0.7.1)
* [0.7.0](#0.7.0)
* [0.6.0](#0.6.0)
* [0.5.3](#0.5.3)
* [0.5.2](#0.5.2)
* [0.5.0](#0.5.0)

## Changes

<a name="0.7.1"></a>
### [0.7.1](/compare/0.7.0...0.7.1)

> 2026-11-30

#### 🩹 Fixes

* **e2e:** cut kubectl-run deletion notice off binary downloads
* **renovate:** automerge non-major github-actions updates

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

* [0.7.0](#0.7.0)
* [0.6.0](#0.6.0)
* [0.5.3](#0.5.3)
* [0.5.2](#0.5.2)
* [0.5.0](#0.5.0)

## Changes

<a name="0.7.0"></a>
### [0.7.0](/compare/0.6.0...0.7.0)

> 2026-11-30

#### 🩹 Fixes

* **lint:** wrap long lines, nolint deprecated manager, fix unparam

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

* [0.6.0](#0.6.0)
* [0.5.3](#0.5.3)
* [0.5.2](#0.5.2)
* [0.5.0](#0.5.0)

## Changes

<a name="0.6.0"></a>
### [0.6.0](/compare/0.5.3...0.6.0)

> 2026-11-30

#### 🩹 Fixes

* ignore backups of other plugins
* **release:** scope release notes to current version and credit contributors

#### 🏡 Chore

* **deps:** update renovatebot/github-action action to v48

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

* [0.5.3](#0.5.3)
* [0.5.2](#0.5.2)
* [0.5.0](#0.5.0)
* [v0.5.1](#v0.5.1)
* [v0.4.0](#v0.4.0)
* [v0.3.3](#v0.3.3)
* [v0.3.2](#v0.3.2)
* [v0.3.1](#v0.3.1)
* [v0.3.0](#v0.3.0)
* [v0.2.0](#v0.2.0)
* [v0.1.2](#v0.1.2)
* [v0.1.1](#v0.1.1)
* [v0.1.0](#v0.1.0)

## Changes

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


<a name="v0.5.1"></a>
### [v0.5.1](/compare/v0.4.0...v0.5.1)

> 2026-11-06

#### 🩹 Fixes

* **build:** multiarch image build for amd64 and arm64

#### 🚀 Enhancements

* **release:** draft first, publish after reports attached


<a name="v0.4.0"></a>
### [v0.4.0](/compare/v0.3.3...v0.4.0)

> 2026-11-05

#### 🩹 Fixes

* **ci:** cache trivy db on runner disk, skip gha cache
* **ci:** drop gha docker cache
* **docker:** cross-compile for target arch, drop gosu, upgrade alpine packages

#### 🏡 Chore

* **deps:** bump go dependencies, go 1.27, pull fresh base images
* **release:** prepare v0.4.0

#### 🚀 Enhancements

* **release:** attach trivy report and sbom to github release
* **workflows:** align pipelines with s3ops/ghops (ci, test, lint, releases, renovate)


<a name="v0.3.3"></a>
### [v0.3.3](/compare/v0.3.2...v0.3.3)

> 2026-07-21

#### 🩹 Fixes

* emit backup status once per backup

#### 🏡 Chore

* **release:** prepare v0.3.3


<a name="v0.3.2"></a>
### [v0.3.2](/compare/v0.3.1...v0.3.2)

> 2026-07-20

#### 🩹 Fixes

* avoid redundant plugin status reconciles

#### 🏡 Chore

* **release:** prepare v0.3.2


<a name="v0.3.1"></a>
### [v0.3.1](/compare/v0.3.0...v0.3.1)

> 2026-07-01

#### 🩹 Fixes

* set CNPG backup status phase

#### 🏡 Chore

* **release:** prepare v0.3.1


<a name="v0.3.0"></a>
### [v0.3.0](/compare/v0.2.0...v0.3.0)

> 2026-07-01

#### 🩹 Fixes

* skip inaccessible databases during discovery

#### 🏡 Chore

* **release:** prepare v0.3.0

#### 🚀 Enhancements

* configure backup user and inaccessible database handling

#### ✅ Tests

* run e2e in delegated rootless podman scope


<a name="v0.2.0"></a>
### [v0.2.0](/compare/v0.1.2...v0.2.0)

> 2026-06-26

#### 🩹 Fixes

* **ci:** yaml syntax in release-notes heredoc block

#### 🏡 Chore

* **release:** prepare v0.2.0

#### 📖 Documentation

* document one-time (ad-hoc) Backup in addition to ScheduledBackup
* add MIT license file

#### 🚀 Enhancements

* **config:** add bucket_secret_name / bucket_secret_key parameters
* **e2e:** seed sample data and add optional restore from S3 test


<a name="v0.1.2"></a>
### [v0.1.2](/compare/v0.1.1...v0.1.2)

> 2026-06-26

#### 🩹 Fixes

* correct changelog extraction and remove duplicate entries

#### 🏡 Chore

* **release:** prepare v0.1.2

#### 📖 Documentation

* document supported postgres versions in readme and release body


<a name="v0.1.1"></a>
### [v0.1.1](/compare/v0.1.0...v0.1.1)

> 2026-06-26

#### 🏡 Chore

* **release:** prepare v0.1.1

#### 📖 Documentation

* explain cnpg plugin tls setup


<a name="v0.1.0"></a>
### v0.1.0

> 2026-06-26

#### 🩹 Fixes

* enable standalone plugin startup with mtls

#### 🏡 Chore

* add shikai release task
* wire e2e test workflow
* **release:** prepare v0.1.0

#### 📖 Documentation

* add ghcr quickstart
* show explicit s3 secret keys
* document taskfile and s3 secret refs
* add deployment and usage examples

#### 🚀 Enhancements

* select pg_dump by server version
* add timestamp object key placeholder
* support configurable backup object keys
* support per-backup s3 secrets
* implement cnpg pgdump backup plugin
* **workflows:** Added docker build workflow

#### 💅 Refactors

* remove deployment s3 configuration

#### ✅ Tests

* parallelize e2e postgres versions
* make e2e suite work with podman kind
* add kind cucumber e2e suite
* cover backup retention and config parsing

