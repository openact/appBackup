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
	reportInput := extraction.Report
	maxDiffMB := extraction.MaxDiffMB
	if maxDiffMB <= 0 {
		maxDiffMB = 1
	}

	if sourceInput == "" || destinationInput == "" {
		return fmt.Errorf("source and destination are required via BackupJobs.csv or overrides")
	}

	sourceRoot, err := resolvePath(inputDir, sourceInput)
	if err != nil {
		return err
	}
	outputBase := outputDir
	if strings.TrimSpace(outputBase) == "" {
		outputBase = inputDir
	}

	destinationRoot, err := resolvePath(outputBase, destinationInput)
	if err != nil {
		return err
	}

	currentRoot := filepath.Join(destinationRoot, "current")
	reportPath := reportInput
	if reportPath == "" {
		reportPath = filepath.Join(destinationRoot, "changelog", time.Now().Format("20060102-150405")+".md")
	} else {
		reportPath, err = resolvePath(outputBase, reportPath)
		if err != nil {
			return err
		}
	}

	tableLocations := resolveTableLocations(inputDir, runCfg)
	defaultIgnoreRules := strings.TrimSpace(runCfg.Filenames["ignoreRules"])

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
	report := buildReport(sourceRoot, currentRoot, reportPath, changes, maxDiffBytes)

	added, modified, removed := countChanges(changes)
	fmt.Printf("run: %s\n", extraction.Name)
	fmt.Printf("source: %s\n", sourceRoot)
	fmt.Printf("destination: %s\n", destinationRoot)
	fmt.Printf("changes: +%d ~%d -%d (total %d)\n", added, modified, removed, len(changes))
	fmt.Printf("report: %s\n", reportPath)

	if err := os.MkdirAll(filepath.Dir(reportPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(reportPath, []byte(report), 0o644); err != nil {
		return err
	}
	if err := syncCurrent(currentRoot, srcFiles, currentFiles); err != nil {
		return err
	}
	fmt.Printf("report saved: %s\n", reportPath)
	return nil
}
