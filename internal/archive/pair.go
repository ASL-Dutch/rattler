package archive

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"sysafari.com/softpak/rattler/internal/util"
)

// LogicalFile 同一逻辑文件在原目录/备份目录中的一组副本。
type LogicalFile struct {
	Key        string
	KeepPath   string
	AllPaths   []string
	AgeMtime   time.Time
	FromBackup bool
}

func logicalKey(name string) string {
	base := filepath.Base(name)
	if util.HasTaxBillBackupNamePrefix(base) {
		base = base[7:] // yyyyMM_
	}
	return strings.ToLower(base)
}

func isBackupCopy(path, backupRoot string) bool {
	if backupRoot != "" {
		rel, err := filepath.Rel(backupRoot, path)
		if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
			return true
		}
	}
	return util.HasTaxBillBackupNamePrefix(filepath.Base(path))
}

func skipArchiveFile(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".zip")
}

// CollectLogicalFiles 递归扫描目录并按去前缀原名配对。
func CollectLogicalFiles(dirs []string) ([]LogicalFile, error) {
	return CollectLogicalFilesWithBackup(dirs, "")
}

// CollectLogicalFilesWithBackup 扫描 dirs；backupRoot 用于判断哪一份算备份副本。
func CollectLogicalFilesWithBackup(dirs []string, backupRoot string) ([]LogicalFile, error) {
	byKey := map[string]*LogicalFile{}
	var order []string

	for _, dir := range dirs {
		dir = strings.TrimSpace(dir)
		if dir == "" {
			continue
		}
		if _, err := os.Stat(dir); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == ".staging" {
					return filepath.SkipDir
				}
				return nil
			}
			if skipArchiveFile(path) {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			key := logicalKey(path)
			fromBackup := isBackupCopy(path, backupRoot)
			cur, ok := byKey[key]
			if !ok {
				byKey[key] = &LogicalFile{
					Key:        key,
					KeepPath:   path,
					AllPaths:   []string{path},
					AgeMtime:   info.ModTime(),
					FromBackup: fromBackup,
				}
				order = append(order, key)
				return nil
			}
			cur.AllPaths = append(cur.AllPaths, path)
			if info.ModTime().Before(cur.AgeMtime) {
				cur.AgeMtime = info.ModTime()
			}
			if fromBackup && !cur.FromBackup {
				cur.KeepPath = path
				cur.FromBackup = true
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	out := make([]LogicalFile, 0, len(order))
	for _, key := range order {
		out = append(out, *byKey[key])
	}
	return out, nil
}
