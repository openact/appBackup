package backupchangelog

import (
	"io/fs"
	"time"
)

type fileRecord struct {
	RelPath string
	Hash    string
	Size    int64
	Mode    fs.FileMode
	ModTime time.Time
	Data    []byte
	IsText  bool
}

type changeKind string

const (
	changeAdded    changeKind = "added"
	changeModified changeKind = "modified"
	changeRemoved  changeKind = "removed"
)

type runSettings struct {
	FileLocations map[string][]string `yaml:"fileLocations"`
	Filenames     map[string]string   `yaml:"filenames"`
	Report        string              `yaml:"report"`
	MaxDiffMB     int64               `yaml:"max_diff_mb"`
}

type extractionRow struct {
	ID                  string
	Name                string
	Source              string
	Destination         string
	Ignore              string
	OverflowSizeMB      int64
	OverflowDestination string
}

type changeEntry struct {
	Kind     changeKind
	Current  *fileRecord
	Previous *fileRecord
}

type backupEntry struct {
	Src    string
	Dst    string
	Status string
}
