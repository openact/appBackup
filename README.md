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

## Usage

1. Fill in `input/tables/BackupJobs.csv`
2. Run:

```bash
go run .
```

Use `-run` to select a row by `ID` or `NAME`.
Use `-input-dir` and `-output-dir` to override the input/output roots.
Example:

```bash
go run . -run DEFAULT -input-dir C:\path\to\inputs -output-dir C:\path\to\backup
```

Set `max_diff_mb` in `input/tables/BackupJobs.csv` to keep large text/CSV files as summaries instead of full diffs.
