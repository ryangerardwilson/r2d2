## ADDED Requirements

### Requirement: r2d2 health tracks the l337 SQLite backup

`r2d2 health` SHALL include `s3://backups/l337.sqlite` in its health catalog as a skippable backup object.

#### Scenario: Healthy l337 backup reports ok

- **GIVEN** `s3://backups/l337.sqlite` is present in `nebula s3`
- **WHEN** `health.Check` runs
- **THEN** the row for `s3://backups/l337.sqlite` MUST report `ok`
