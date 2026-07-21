package backupchangelog

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"unicode/utf8"

	gitignore "github.com/denormal/go-gitignore"
)

func loadIgnoreMatcher(sourceRoot, ignorePath string) (gitignore.GitIgnore, error) {
	if ignorePath == "" {
		return nil, nil
	}
	f, err := os.Open(ignorePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return gitignore.New(f, sourceRoot, nil), nil
}

func scanSource(srcRoot string, ignoreMatcher gitignore.GitIgnore, skipRel string) (map[string]*fileRecord, error) {
	files := make(map[string]*fileRecord)
	err := filepath.WalkDir(srcRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == srcRoot {
			return nil
		}

		rel, err := filepath.Rel(srcRoot, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)

		if skipRel != "" && rel == skipRel {
			return nil
		}
		if d.IsDir() && ignored(ignoreMatcher, rel, true) {
			return filepath.SkipDir
		}
		if !d.Type().IsRegular() {
			if d.IsDir() {
				return nil
			}
			return fmt.Errorf("unsupported file type: %s", path)
		}
		if ignored(ignoreMatcher, rel, false) {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		files[rel] = &fileRecord{
			RelPath: rel,
			Hash:    hex.EncodeToString(sum[:]),
			Size:    int64(len(data)),
			Mode:    info.Mode(),
			ModTime: info.ModTime(),
			Data:    data,
			IsText:  isText(data),
		}
		return nil
	})
	return files, err
}

func scanCurrent(currentRoot string) (map[string]*fileRecord, error) {
	files := make(map[string]*fileRecord)
	if _, err := os.Stat(currentRoot); os.IsNotExist(err) {
		return files, nil
	}
	err := filepath.WalkDir(currentRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == currentRoot || !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(currentRoot, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		files[rel] = &fileRecord{
			RelPath: rel,
			Hash:    hex.EncodeToString(sum[:]),
			Size:    int64(len(data)),
			Mode:    info.Mode(),
			ModTime: info.ModTime(),
			Data:    data,
			IsText:  isText(data),
		}
		return nil
	})
	return files, err
}

func syncCurrent(currentRoot string, srcFiles, currentFiles map[string]*fileRecord) error {
	for rel, src := range srcFiles {
		dstPath := filepath.Join(currentRoot, filepath.FromSlash(rel))
		cur := currentFiles[rel]
		if cur != nil && cur.Hash == src.Hash {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dstPath, src.Data, src.Mode.Perm()); err != nil {
			return err
		}
		if err := os.Chmod(dstPath, src.Mode.Perm()); err != nil {
			return err
		}
		if err := os.Chtimes(dstPath, src.ModTime, src.ModTime); err != nil {
			return err
		}
	}

	for rel := range currentFiles {
		if _, ok := srcFiles[rel]; ok {
			continue
		}
		dstPath := filepath.Join(currentRoot, filepath.FromSlash(rel))
		if err := os.Remove(dstPath); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

func ignored(ignoreMatcher gitignore.GitIgnore, rel string, isDir bool) bool {
	if ignoreMatcher == nil || rel == "." {
		return false
	}
	m := ignoreMatcher.Relative(rel, isDir)
	return m != nil && m.Ignore()
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func isText(data []byte) bool {
	if len(data) == 0 {
		return true
	}
	if bytes.Contains(data, []byte{0}) {
		return false
	}
	return utf8.Valid(data)
}
