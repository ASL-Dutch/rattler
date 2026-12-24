package archive

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// ZipEntry 待写入 zip 的一个文件。
type ZipEntry struct {
	Name string
	Path string
}

// WriteOrAppendZip 创建或向已有 zip 追加文件；已存在的同名条目跳过。
func WriteOrAppendZip(zipPath string, entries []ZipEntry) error {
	if err := os.MkdirAll(filepath.Dir(zipPath), 0o755); err != nil {
		return err
	}

	existing := map[string]struct{}{}
	if _, err := os.Stat(zipPath); err == nil {
		r, err := zip.OpenReader(zipPath)
		if err != nil {
			return err
		}
		for _, f := range r.File {
			existing[f.Name] = struct{}{}
		}
		// 读完再关，后面还要用 oldFiles 的内容，必须在 Close 前复制。
		copied, err := copyZipFiles(r)
		r.Close()
		if err != nil {
			return err
		}
		return writeZipReplacing(zipPath, copied, entries, existing)
	}

	return writeZipReplacing(zipPath, nil, entries, existing)
}

type copiedZipFile struct {
	Header zip.FileHeader
	Data   []byte
}

func copyZipFiles(r *zip.ReadCloser) ([]copiedZipFile, error) {
	out := make([]copiedZipFile, 0, len(r.File))
	for _, f := range r.File {
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, err
		}
		out = append(out, copiedZipFile{Header: f.FileHeader, Data: data})
	}
	return out, nil
}

func writeZipReplacing(zipPath string, old []copiedZipFile, entries []ZipEntry, existing map[string]struct{}) error {
	tmp := zipPath + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	w := zip.NewWriter(f)

	for _, oldFile := range old {
		hdr := oldFile.Header
		dst, err := w.CreateHeader(&hdr)
		if err != nil {
			w.Close()
			f.Close()
			os.Remove(tmp)
			return err
		}
		if _, err := dst.Write(oldFile.Data); err != nil {
			w.Close()
			f.Close()
			os.Remove(tmp)
			return err
		}
	}

	for _, e := range entries {
		if _, ok := existing[e.Name]; ok {
			continue
		}
		if err := addFileToZip(w, e); err != nil {
			w.Close()
			f.Close()
			os.Remove(tmp)
			return err
		}
		existing[e.Name] = struct{}{}
	}

	if err := w.Close(); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, zipPath); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

func addFileToZip(w *zip.Writer, e ZipEntry) error {
	src, err := os.Open(e.Path)
	if err != nil {
		return err
	}
	defer src.Close()
	info, err := src.Stat()
	if err != nil {
		return err
	}
	hdr, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	hdr.Name = e.Name
	hdr.Method = zip.Deflate
	dst, err := w.CreateHeader(hdr)
	if err != nil {
		return err
	}
	_, err = io.Copy(dst, src)
	return err
}

// VerifyZipContains 确认 zip 内包含全部给定条目名。
func VerifyZipContains(zipPath string, names []string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer r.Close()
	have := map[string]struct{}{}
	for _, f := range r.File {
		have[f.Name] = struct{}{}
	}
	for _, name := range names {
		if _, ok := have[name]; !ok {
			return fmt.Errorf("zip %s missing %s", zipPath, name)
		}
	}
	return nil
}

// ListZipNames 返回 zip 内文件名。
func ListZipNames(zipPath string) ([]string, error) {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	names := make([]string, 0, len(r.File))
	for _, f := range r.File {
		names = append(names, f.Name)
	}
	return names, nil
}
