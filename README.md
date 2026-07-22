# appBackup

Minimal Go app that:

1. scans a source directory
2. applies gitignore-like ignore rules
3. mirrors matched files into a destination
4. writes a changelog

## Layout

```text
appBackup/
  main.go
  internal/
    app.go
    config.go
    files.go
    report.go
    types.go
  input/
    runsettings/
      runsettings.yaml
    tables/
      BackupJobs.csv
      backup.ignore
```

`filenames.ignoreRules` defaults to `backup.ignore` and is resolved through `tableLocations`.
`report` and `max_diff_mb` live in `input/runsettings/runsettings.yaml` (`report: log_detailed.md` by default). The app keeps a single changelog and brief log file under `<target>.log/`, appending new observations each run.
`OVERFLOW_SIZE_MB` and `OVERFLOW_DESTINATION` in `BackupJobs.csv` control overflow handling; overflow files are copied flat into that directory, and existing same-name files are skipped.
When a file is added, it is copied into `<target>.log/<YYYYMMDD>_<run_id>/added/` with the source folder structure. When a file is modified, the original is copied as-is and the new version is copied as `name_modified.ext` into `<target>.log/<YYYYMMDD>_<run_id>/modified/`, preserving the source folder structure. When a file is removed, the old version is copied into `<target>.log/<YYYYMMDD>_<run_id>/deleted/`, preserving the source folder structure too.
The mirrored snapshot directory uses the source root name, and the archive folders stay under `<target>.log/`.

## Usage

1. Fill in `input/tables/BackupJobs.csv`
2. Run:

```bash
go run .
```

Use `-run` to select a row by `ID` or `NAME`.
Use `-input-dir` and `-output-dir` to override the input/output roots. If `DESTINATION` is empty, the app writes into the `output-dir` root.
Example:

```bash
go run . -run DEFAULT -input-dir C:\path\to\inputs -output-dir C:\path\to\backup
```

The app also writes a single `log_brief.csv` under `<target>.log/`, appending one row per backup action. The first column is an auto-increment `run_id`.
