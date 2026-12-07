Feature: Logical pg_dump backups to RustFS
  CloudNativePG clusters can use the pg_dump plugin through ScheduledBackup CRDs.

  @small
  Scenario: ScheduledBackup uploads one dump per database for each PostgreSQL version
    Given a kind cluster for pgdump e2e tests
    And CloudNativePG is installed
    And RustFS is running as the S3 target
    And the pgdump plugin is deployed
    When I run logical backups for the configured PostgreSQL versions
    Then every PostgreSQL version should have uploaded dumps to RustFS
    And the postgres pods should contain the backup sidecar
    And I should be able to restore dumps from S3

  @small
  Scenario: ScheduledBackup honours the compression parameter
    Given a kind cluster for pgdump e2e tests
    And CloudNativePG is installed
    And RustFS is running as the S3 target
    And the pgdump plugin is deployed
    When I run compressed logical backups for the configured PostgreSQL versions
    Then every dump should use the requested compression and restore
    And a backup with an invalid compression should fail
    And a backup with a compression method should fail on PostgreSQL before 16

  @small
  Scenario: Ad-hoc Backup uploads dumps without a ScheduledBackup
    Given a kind cluster for pgdump e2e tests
    And CloudNativePG is installed
    And RustFS is running as the S3 target
    And the pgdump plugin is deployed
    When I run an ad-hoc logical backup
    Then the ad-hoc backup should complete and upload dumps to RustFS

  @small
  Scenario: ScheduledBackup honours a custom object key template
    Given a kind cluster for pgdump e2e tests
    And CloudNativePG is installed
    And RustFS is running as the S3 target
    And the pgdump plugin is deployed
    When I run a logical backup with a custom object key template
    Then the dumps should follow the custom object key template
    And a backup with an invalid object key template should fail

  @small
  Scenario: ScheduledBackup enforces retention of dumps and sidecars
    Given a kind cluster for pgdump e2e tests
    And CloudNativePG is installed
    And RustFS is running as the S3 target
    And the pgdump plugin is deployed
    When I run a logical backup with retention enabled
    Then expired dumps and their sidecars should be deleted

  @small
  Scenario: ScheduledBackup backs up with the default app user
    Given a kind cluster for pgdump e2e tests
    And CloudNativePG is installed
    And RustFS is running as the S3 target
    And the pgdump plugin is deployed
    When I run a logical backup as the app user
    Then the app user backup should complete and upload dumps to RustFS

  @large
  Scenario: Large backup exceeding the old 30s plugin timeout completes
    Given a kind cluster for pgdump e2e tests
    And CloudNativePG is installed
    And RustFS is running as the S3 target
    And the pgdump plugin is deployed
    When I run a large logical backup beyond the 30s timeout
    Then the large backup should complete and upload dumps to RustFS
    And the large backup should have taken longer than 30 seconds
    And the postgres pods should contain the backup sidecar
