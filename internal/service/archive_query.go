package service

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"sysafari.com/softpak/rattler/internal/archive"
	"sysafari.com/softpak/rattler/internal/config"
	"sysafari.com/softpak/rattler/internal/util"
)

// ArchiveZipInfo 月度归档包摘要
type ArchiveZipInfo struct {
	Source       string `json:"source"`
	Year         string `json:"year"`
	Month        string `json:"month"`
	ZipName      string `json:"zipName"`
	Size         int64  `json:"size"`
	FileCount    int    `json:"fileCount"`
	DownloadPath string `json:"downloadPath"`
}

func archiveRoot() string {
	if config.GlobalConfig == nil {
		return ""
	}
	return strings.TrimSpace(config.GlobalConfig.Archive.RootDir)
}

func archiveDownloadPath(source, year, month string) string {
	return fmt.Sprintf("/api/archives/%s/%s/%s/download", source, year, month)
}

// ListArchiveZips 按年月闭区间列出 zip。
func ListArchiveZips(from, to, source string) ([]ArchiveZipInfo, error) {
	root := archiveRoot()
	if root == "" {
		return nil, fmt.Errorf("archive.root-dir is not configured")
	}
	var sources []string
	if source != "" {
		sources = []string{source}
	} else {
		for _, src := range config.GlobalConfig.ResolveArchiveSources() {
			sources = append(sources, src.ID)
		}
		if len(sources) == 0 {
			entries, _ := os.ReadDir(root)
			for _, e := range entries {
				if e.IsDir() && e.Name() != ".staging" {
					sources = append(sources, e.Name())
				}
			}
		}
	}

	var out []ArchiveZipInfo
	for _, src := range sources {
		srcDir := filepath.Join(root, src)
		years, err := os.ReadDir(srcDir)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		for _, y := range years {
			if !y.IsDir() || y.Name() == ".staging" {
				continue
			}
			zips, err := os.ReadDir(filepath.Join(srcDir, y.Name()))
			if err != nil {
				continue
			}
			for _, z := range zips {
				name := z.Name()
				if !strings.HasSuffix(strings.ToLower(name), ".zip") {
					continue
				}
				base := strings.TrimSuffix(name, filepath.Ext(name))
				if len(base) != 7 || base[4] != '-' {
					continue
				}
				ym := base
				if from != "" && ym < from {
					continue
				}
				if to != "" && ym > to {
					continue
				}
				path := filepath.Join(srcDir, y.Name(), name)
				info, err := os.Stat(path)
				if err != nil {
					continue
				}
				names, _ := archive.ListZipNames(path)
				month := base[5:7]
				out = append(out, ArchiveZipInfo{
					Source:       src,
					Year:         y.Name(),
					Month:        month,
					ZipName:      name,
					Size:         info.Size(),
					FileCount:    len(names),
					DownloadPath: archiveDownloadPath(src, y.Name(), month),
				})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Source != out[j].Source {
			return out[i].Source < out[j].Source
		}
		return out[i].Year+out[i].Month < out[j].Year+out[j].Month
	})
	return out, nil
}

// ResolveArchiveZip 返回月度 zip 物理路径。
func ResolveArchiveZip(source, year, month string) (string, error) {
	root := archiveRoot()
	if root == "" {
		return "", fmt.Errorf("archive.root-dir is not configured")
	}
	if len(month) == 1 {
		month = "0" + month
	}
	path := archive.MonthZipPath(root, source, year, month)
	if !util.IsExists(path) {
		return "", fmt.Errorf("archive zip not found")
	}
	return path, nil
}

// FindArchivedFile 在指定 source 的 zip 中查找文件名（含去前缀匹配）。
func FindArchivedFile(source, filename string) (zipPath, downloadPath string, found bool) {
	root := archiveRoot()
	if root == "" || source == "" || filename == "" {
		return "", "", false
	}
	want := strings.ToLower(filepath.Base(filename))
	wantKey := want
	if util.HasTaxBillBackupNamePrefix(want) {
		wantKey = strings.ToLower(want[7:])
	}

	srcDir := filepath.Join(root, source)
	_ = filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(path), ".zip") {
			return nil
		}
		names, err := archive.ListZipNames(path)
		if err != nil {
			return nil
		}
		for _, n := range names {
			base := strings.ToLower(filepath.Base(n))
			key := base
			if util.HasTaxBillBackupNamePrefix(base) {
				key = strings.ToLower(base[7:])
			}
			if base == want || key == wantKey {
				zipPath = path
				year := filepath.Base(filepath.Dir(path))
				monthFile := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
				month := ""
				if len(monthFile) >= 7 {
					month = monthFile[5:7]
				}
				downloadPath = archiveDownloadPath(source, year, month)
				found = true
				return fmt.Errorf("found")
			}
		}
		return nil
	})
	return zipPath, downloadPath, found
}

func taxBillArchiveSource(country string) string {
	return TaxBillArchiveSource(country)
}

func exportArchiveSource(country string) string {
	return ExportArchiveSource(country)
}

// TaxBillArchiveSource 税金单归档 source id
func TaxBillArchiveSource(country string) string {
	if config.GlobalConfig != nil {
		if id := config.GlobalConfig.ArchiveSourceID("tax-bill", country); id != "" {
			return id
		}
	}
	return "tax-bill-" + strings.ToLower(country)
}

// ExportArchiveSource Export 归档 source id
func ExportArchiveSource(country string) string {
	if config.GlobalConfig != nil {
		if id := config.GlobalConfig.ArchiveSourceID("export", country); id != "" {
			return id
		}
	}
	return "export-" + strings.ToLower(country)
}
