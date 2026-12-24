package archive

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"
)

// Source 一个归档来源。
type Source struct {
	ID         string
	Dirs       []string
	BackupRoot string
}

// Options 一次归档运行参数。
type Options struct {
	RootDir     string
	ActiveYears int
	WindowStart string
	WindowEnd   string
	Sources     []Source
	Now         func() time.Time
}

func (o Options) now() time.Time {
	if o.Now != nil {
		return o.Now()
	}
	return time.Now()
}

// Inventory 只读盘点。
func Inventory(opts Options) error {
	cutoff := Cutoff(opts.now(), opts.ActiveYears)
	for _, src := range opts.Sources {
		files, err := CollectLogicalFilesWithBackup(src.Dirs, src.BackupRoot)
		if err != nil {
			log.Errorf("inventory source=%s action=scan result=error err=%v", src.ID, err)
			return err
		}
		var overdue, dup, suspicious int
		var bytes int64
		months := map[string]int{}
		for _, f := range files {
			if ShouldArchive(f.AgeMtime, cutoff) {
				overdue++
				months[MonthKey(f.AgeMtime)]++
				for _, p := range f.AllPaths {
					if info, err := os.Stat(p); err == nil {
						bytes += info.Size()
					}
				}
			}
			if len(f.AllPaths) > 1 {
				dup++
			}
			if isSuspiciousCopyMtime(f, cutoff) {
				suspicious++
			}
		}
		log.Infof("inventory source=%s action=summary overdue=%d bytes=%d duplicates=%d suspicious_copy_mtime=%d cutoff=%s result=ok",
			src.ID, overdue, bytes, dup, suspicious, cutoff.Format("2006-01-02"))
		keys := make([]string, 0, len(months))
		for k := range months {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			log.Infof("inventory source=%s action=month month=%s files=%d", src.ID, k, months[k])
		}
	}
	return nil
}

func isSuspiciousCopyMtime(f LogicalFile, cutoff time.Time) bool {
	if ShouldArchive(f.AgeMtime, cutoff) {
		return false
	}
	cutoffYear := cutoff.Year()
	for _, p := range f.AllPaths {
		year, _ := dirYearMonth(p)
		if year == "" {
			continue
		}
		if year < fmt.Sprintf("%d", cutoffYear) {
			return true
		}
	}
	return false
}

func dirYearMonth(path string) (year, month string) {
	dir := filepath.Dir(path)
	month = filepath.Base(dir)
	year = filepath.Base(filepath.Dir(dir))
	if len(year) == 4 && len(month) == 2 && year >= "2000" && year <= "2099" {
		return year, month
	}
	return "", ""
}

// RunOnce 在当前时刻若处于窗口内，则处理超期文件；窗口外直接返回。
func RunOnce(opts Options) error {
	now := opts.now()
	if !InWindow(now, opts.WindowStart, opts.WindowEnd) {
		log.Infof("archive window skip action=idle now=%s start=%s end=%s result=outside",
			now.Format("15:04:05"), opts.WindowStart, opts.WindowEnd)
		return nil
	}
	log.Infof("archive window open start=%s end=%s cutoff=%s",
		opts.WindowStart, opts.WindowEnd, Cutoff(now, opts.ActiveYears).Format("2006-01-02"))
	if err := Inventory(opts); err != nil {
		return err
	}
	cutoff := Cutoff(now, opts.ActiveYears)
	for _, src := range opts.Sources {
		if err := archiveSource(opts, src, cutoff); err != nil {
			return err
		}
		if !InWindow(opts.now(), opts.WindowStart, opts.WindowEnd) {
			log.Infof("archive window close reason=end-time current_month_finished=true")
			return nil
		}
	}
	log.Infof("archive window close reason=done current_month_finished=true")
	return nil
}

func archiveSource(opts Options, src Source, cutoff time.Time) error {
	files, err := CollectLogicalFilesWithBackup(src.Dirs, src.BackupRoot)
	if err != nil {
		return err
	}
	byMonth := map[string][]LogicalFile{}
	for _, f := range files {
		if !ShouldArchive(f.AgeMtime, cutoff) {
			continue
		}
		key := MonthKey(f.AgeMtime)
		byMonth[key] = append(byMonth[key], f)
	}
	months := make([]string, 0, len(byMonth))
	for m := range byMonth {
		months = append(months, m)
	}
	sort.Strings(months)

	for _, month := range months {
		if !InWindow(opts.now(), opts.WindowStart, opts.WindowEnd) {
			log.Infof("archive window close reason=end-time current_month_finished=true")
			return nil
		}
		if err := archiveMonth(opts, src, month, byMonth[month]); err != nil {
			log.Errorf("archive source=%s action=month month=%s result=error err=%v", src.ID, month, err)
			return err
		}
	}
	return nil
}

func archiveMonth(opts Options, src Source, month string, files []LogicalFile) error {
	year := month[:4]
	zipPath := filepath.Join(opts.RootDir, src.ID, year, month+".zip")
	staging := filepath.Join(opts.RootDir, src.ID, ".staging", month)
	if err := os.MkdirAll(staging, 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(opts.RootDir, 0o755); err != nil {
		return err
	}

	var need uint64
	for _, f := range files {
		for _, p := range f.AllPaths {
			if info, err := os.Stat(p); err == nil {
				need += uint64(info.Size())
			}
		}
	}
	need *= 2 // staging + zip 上限估计
	free, err := freeBytes(opts.RootDir)
	if err != nil {
		log.Warnf("archive source=%s action=space path=%s result=unknown err=%v", src.ID, opts.RootDir, err)
	} else if free < need {
		return fmt.Errorf("not enough disk space on archive root: free=%d need=%d", free, need)
	}

	var staged []ZipEntry
	var stagedPaths []string
	var duplicates []string
	for _, f := range files {
		keepName := filepath.Base(f.KeepPath)
		dest := filepath.Join(staging, keepName)
		if err := moveFile(f.KeepPath, dest); err != nil {
			return fmt.Errorf("stage %s: %w", f.KeepPath, err)
		}
		log.Infof("archive file staged source=%s path=%s mtime=%s zip=%s",
			src.ID, f.KeepPath, f.AgeMtime.Format("2006-01-02 15:04:05"), zipPath)
		staged = append(staged, ZipEntry{Name: keepName, Path: dest})
		stagedPaths = append(stagedPaths, dest)
		for _, p := range f.AllPaths {
			if p == f.KeepPath {
				continue
			}
			duplicates = append(duplicates, p)
		}
	}

	if err := WriteOrAppendZip(zipPath, staged); err != nil {
		return err
	}
	names := make([]string, 0, len(staged))
	for _, e := range staged {
		names = append(names, e.Name)
	}
	if err := VerifyZipContains(zipPath, names); err != nil {
		return err
	}
	for _, p := range duplicates {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("remove duplicate %s: %w", p, err)
		}
		log.Infof("archive duplicate removed source=%s path=%s result=ok", src.ID, p)
	}
	for _, p := range stagedPaths {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	log.Infof("archive zip verified source=%s zip=%s files=%d result=ok", src.ID, zipPath, len(staged))
	return nil
}

func moveFile(src, dest string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	if err := os.Rename(src, dest); err == nil {
		return nil
	}
	in, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.WriteFile(dest, in, 0o644); err != nil {
		return err
	}
	return os.Remove(src)
}

// Loop 常驻：窗口内执行，窗口外休眠。
func Loop(opts Options, stop <-chan struct{}) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		if err := RunOnce(opts); err != nil {
			log.Errorf("archive run result=error err=%v", err)
		}
		select {
		case <-stop:
			return
		case <-ticker.C:
		}
	}
}

// MonthZipPath 规范 zip 路径。
func MonthZipPath(root, source, year, month string) string {
	month = strings.TrimSpace(month)
	if len(month) == 1 {
		month = "0" + month
	}
	return filepath.Join(root, source, year, year+"-"+month+".zip")
}
