package service

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	log "github.com/sirupsen/logrus"
	"sysafari.com/softpak/rattler/internal/archive"
	"sysafari.com/softpak/rattler/internal/config"
	"sysafari.com/softpak/rattler/internal/model"
	"sysafari.com/softpak/rattler/internal/util"
)

// SearchFile Search softpak file
type SearchFile struct {
	DeclareCountry string
	Year           string
	Month          string
	Type           string
	Directory      string
	Filenames      []string
	SearchResult   []model.SearchFileResult
	Errors         []string
}

func (sf *SearchFile) searchDirs() (original string, dated []string) {
	switch sf.Type {
	case "TAX_BILL":
		original = strings.TrimSpace(config.GlobalConfig.GetStorageTaxBillOriginalDir(sf.DeclareCountry))
		backup := strings.TrimSpace(config.GlobalConfig.GetStorageTaxBillBackupDir(sf.DeclareCountry))
		sf.Directory = backup
		if sf.Directory == "" {
			sf.Directory = original
		}
		if backup != "" {
			dated = append(dated, joinYearMonth(backup, sf.Year, sf.Month))
		}
	case "EXPORT_XML":
		backup := strings.TrimSpace(config.GlobalConfig.GetExportBackupDir(sf.DeclareCountry))
		sf.Directory = backup
		if backup != "" {
			dated = append(dated, joinYearMonth(backup, sf.Year, sf.Month))
		}
	default:
		sf.Errors = append(sf.Errors, "unsupported type")
	}
	return original, dated
}

func joinYearMonth(dir, year, month string) string {
	if year != "" {
		dir = filepath.Join(dir, year)
		if month != "" {
			dir = filepath.Join(dir, month)
		}
	}
	return dir
}

func searchKey(fileType, filename string) string {
	if fileType == "TAX_BILL" {
		return strings.ToLower(util.TaxBillNameWithoutBackupPrefix(filename))
	}
	if util.HasTaxBillBackupNamePrefix(filename) {
		return strings.ToLower(filename[7:])
	}
	return strings.ToLower(filename)
}

func (sf *SearchFile) matchName(filename, text string) bool {
	if strings.Contains(filename, text) {
		return true
	}
	if sf.Type == "TAX_BILL" {
		return strings.Contains(util.TaxBillNameWithoutBackupPrefix(filename), text)
	}
	return false
}

func (sf *SearchFile) walkMatch(dir string, fromBackup bool, seen map[string]int) error {
	if dir == "" || !util.IsDir(dir) || !util.IsExists(dir) {
		return nil
	}
	var files []string
	if err := filepath.Walk(dir, util.Visit(&files)); err != nil {
		return err
	}
	log.Infof("The directory: %s contains %d files.", dir, len(files))
	for _, file := range files {
		filename := filepath.Base(file)
		for _, s := range sf.Filenames {
			if !sf.matchName(filename, s) {
				continue
			}
			sfr := model.SearchFileResult{
				Type:       sf.Type,
				SearchText: s,
				Filename:   filename,
			}
			absPath, err := filepath.Abs(file)
			if err != nil {
				sfr.Filepath = file
			} else {
				sfr.Filepath = absPath
			}
			key := searchKey(sf.Type, filename)
			if idx, ok := seen[key]; ok {
				if fromBackup {
					sf.SearchResult[idx] = sfr
				}
				break
			}
			seen[key] = len(sf.SearchResult)
			sf.SearchResult = append(sf.SearchResult, sfr)
			break
		}
	}
	return nil
}

func (sf *SearchFile) search() {
	original, dated := sf.searchDirs()
	if len(sf.Errors) > 0 {
		return
	}

	seen := map[string]int{}
	existed := 0
	if original != "" && util.IsDir(original) && util.IsExists(original) {
		existed++
		if err := sf.walkMatch(original, false, seen); err != nil {
			sf.Errors = append(sf.Errors, fmt.Sprintf("Failed to get all file names through the directory:%s", original))
			return
		}
	}
	for _, dir := range dated {
		if dir == "" || !util.IsDir(dir) || !util.IsExists(dir) {
			continue
		}
		existed++
		if err := sf.walkMatch(dir, true, seen); err != nil {
			sf.Errors = append(sf.Errors, fmt.Sprintf("Failed to get all file names through the directory:%s", dir))
			return
		}
	}

	sf.appendArchivedMatches(seen)

	if existed == 0 && len(sf.SearchResult) == 0 {
		sf.Errors = append(sf.Errors, fmt.Sprintf("The file directory %s not exists", sf.Directory))
	}
}

func (sf *SearchFile) appendArchivedMatches(seen map[string]int) {
	source := ""
	switch sf.Type {
	case "TAX_BILL":
		source = taxBillArchiveSource(sf.DeclareCountry)
	case "EXPORT_XML":
		source = exportArchiveSource(sf.DeclareCountry)
	default:
		return
	}
	root := archiveRoot()
	if root == "" {
		return
	}
	srcDir := filepath.Join(root, source)
	_ = filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() || !strings.HasSuffix(strings.ToLower(path), ".zip") {
			return nil
		}
		names, err := archive.ListZipNames(path)
		if err != nil {
			return nil
		}
		year := filepath.Base(filepath.Dir(path))
		base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		month := ""
		if len(base) >= 7 {
			month = base[5:7]
		}
		if sf.Year != "" && year != sf.Year {
			return nil
		}
		if sf.Month != "" && month != sf.Month {
			want := sf.Month
			if len(want) == 1 {
				want = "0" + want
			}
			if month != want {
				return nil
			}
		}
		dl := archiveDownloadPath(source, year, month)
		for _, name := range names {
			filename := filepath.Base(name)
			for _, s := range sf.Filenames {
				if !sf.matchName(filename, s) {
					continue
				}
				key := searchKey(sf.Type, filename)
				if _, ok := seen[key]; ok {
					break
				}
				seen[key] = len(sf.SearchResult)
				sf.SearchResult = append(sf.SearchResult, model.SearchFileResult{
					Type:                sf.Type,
					SearchText:          s,
					Filename:            filename,
					Archived:            true,
					ArchiveDownloadPath: dl,
				})
				break
			}
		}
		return nil
	})
}

// GetSearchResult Begin to search
func (sf *SearchFile) GetSearchResult() ([]model.SearchFileResult, []string) {
	sf.search()
	return sf.SearchResult, sf.Errors
}
