package backupchangelog

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func Run(configPath, outputDir, runName string) error {
	runCfg, inputDir, err := loadRunSettings(configPath)
	if err != nil {
		return err
	}

	extraction, err := loadBackupJobRow(inputDir, runCfg, runName)
	if err != nil {
		return err
	}

	sourceInput := extraction.Source
	destinationInput := extraction.Destination
	ignoreInput := extraction.Ignore
	overflowInput := extraction.OverflowDestination
	overflowSizeMB := extraction.OverflowSizeMB
	maxDiffMB := runCfg.MaxDiffMB
	if maxDiffMB <= 0 {
		maxDiffMB = 1
	}

	if sourceInput == "" {
		return fmt.Errorf("source is required via BackupJobs.csv or overrides")
	}

	sourceRoot, err := resolvePath(inputDir, sourceInput)
	if err != nil {
		return err
	}
	outputBase := outputDir
	if strings.TrimSpace(outputBase) == "" {
		outputBase = inputDir
	}

	destinationRoot := outputBase
	if strings.TrimSpace(destinationInput) != "" {
		destinationRoot, err = resolvePath(outputBase, destinationInput)
		if err != nil {
			return err
		}
	}

	now := time.Now()
	currentName := filepath.Base(filepath.Clean(sourceRoot))
	currentRoot := filepath.Join(destinationRoot, currentName)
	logRoot := filepath.Join(destinationRoot, currentName+".log")
	reportPath := runCfg.Report
	if reportPath == "" {
		reportPath = "log_detailed.md"
	}
	reportPath = flatLogPath(logRoot, reportPath)
	backupInfoPath := filepath.Join(logRoot, "log_brief.csv")
	runID, err := nextBackupRunID(backupInfoPath)
	if err != nil {
		return err
	}
	archiveRoot := filepath.Join(logRoot, fmt.Sprintf("%s_%d", now.Format("20060102"), runID))
	addedRoot := filepath.Join(archiveRoot, "added")
	deletedRoot := filepath.Join(archiveRoot, "deleted")
	modifiedRoot := filepath.Join(archiveRoot, "modified")

	tableLocations := resolveTableLocations(inputDir, runCfg)
	defaultIgnoreRules := strings.TrimSpace(runCfg.Filenames["ignoreRules"])
	overflowPath := ""
	if strings.TrimSpace(overflowInput) != "" {
		overflowPath, err = resolvePath(outputBase, overflowInput)
		if err != nil {
			return err
		}
	}

	ignorePath := ""
	if ignoreInput != "" {
		if path, findErr := findTableFile(inputDir, tableLocations, ignoreInput); findErr == nil {
			ignorePath = path
		} else {
			ignorePath, err = resolvePath(inputDir, ignoreInput)
			if err != nil {
				return err
			}
		}
	} else if defaultIgnoreRules != "" {
		if path, findErr := findTableFile(inputDir, tableLocations, defaultIgnoreRules); findErr == nil {
			ignorePath = path
		}
	} else if path, findErr := findTableFile(inputDir, tableLocations, "backup.ignore"); findErr == nil {
		ignorePath = path
	} else {
		candidate := filepath.Join(inputDir, "backup.ignore")
		if fileExists(candidate) {
			ignorePath = candidate
		}
	}

	matcher, err := loadIgnoreMatcher(sourceRoot, ignorePath)
	if err != nil {
		return err
	}

	ignoreRel := ""
	if ignorePath != "" {
		rel, relErr := filepath.Rel(sourceRoot, ignorePath)
		if relErr == nil && !strings.HasPrefix(rel, "..") {
			ignoreRel = filepath.ToSlash(rel)
		}
	}

	srcFiles, err := scanSource(sourceRoot, matcher, ignoreRel)
	if err != nil {
		return err
	}
	currentFiles, err := scanCurrent(currentRoot)
	if err != nil {
		return err
	}

	changes := diffTrees(srcFiles, currentFiles)
	maxDiffBytes := maxDiffMB * 1024 * 1024
	report := buildReport(now, sourceRoot, currentRoot, reportPath, changes, maxDiffBytes)

	added, modified, removed := countChanges(changes)
	fmt.Printf("run: %s\n", extraction.Name)
	fmt.Printf("source: %s\n", sourceRoot)
	fmt.Printf("destination: %s\n", currentRoot)
	fmt.Printf("changes: +%d ~%d -%d (total %d)\n", added, modified, removed, len(changes))
	fmt.Printf("report: %s\n", reportPath)
	fmt.Printf("backup info: %s\n", backupInfoPath)

	backupActions, err := syncCurrentWithPolicy(sourceRoot, currentRoot, addedRoot, deletedRoot, modifiedRoot, overflowPath, srcFiles, currentFiles, overflowSizeMB)
	if err != nil {
		return err
	}
	ignoredActions, err := scanIgnoredActions(sourceRoot, matcher, ignoreRel)
	if err != nil {
		return err
	}
	backupActions = append(ignoredActions, backupActions...)

	if err := os.MkdirAll(filepath.Dir(reportPath), 0o755); err != nil {
		return err
	}
	if err := appendChangelog(reportPath, report); err != nil {
		return err
	}
	if err := writeBackupInfo(backupInfoPath, runID, now, backupActions); err != nil {
		return err
	}
	fmt.Printf("report saved: %s\n", reportPath)
	fmt.Printf("backup info saved: %s\n", backupInfoPath)
	return nil
}

func flatLogPath(logRoot, p string) string {
	base := filepath.Base(p)
	ext := filepath.Ext(base)
	name := strings.TrimSuffix(base, ext)
	if name == "" {
		name = "changelog"
	}
	return filepath.Join(logRoot, name+ext)
}
