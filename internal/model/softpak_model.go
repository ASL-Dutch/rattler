package model

type (
	SearchFileResult struct {
		// Type TAX_BILL, EXPORT_XML
		Type                string `json:"type"`
		SearchText          string `json:"searchText"`
		Filename            string `json:"filename"`
		Filepath            string `json:"filepath"`
		Archived            bool   `json:"archived,omitempty"`
		ArchiveDownloadPath string `json:"archiveDownloadPath,omitempty"`
	}

	// ExportFileListDTO Export 文件列表DTO
	ExportFileListDTO struct {
		// Type TAX_BILL, EXPORT_XML
		Filename string `json:"filename"`
		Filepath string `json:"filepath"`
		// 文件大小 bytes
		Size int64 `json:"size"`
		// 修改时间
		ModTime string `json:"modifiedTime"`
	}

	// TaxBillFileDTO 税金单文件DTO
	TaxBillFileDTO struct {
		// 文件名
		Filename string `json:"filename"`
		// 文件路径
		Filepath string `json:"filepath"`
		// 文件大小 bytes
		Size int64 `json:"size"`
		// 修改时间
		ModTime string `json:"modTime"`
	}

	// FileMoverParam 文件移动参数
	FileMoverParam struct {
		// 源文件路径
		SourceFile string `json:"sourceFile"`
		// 目标文件路径
		MoveTo string `json:"moveTo"`
		// 是否复制
		IsCopy bool `json:"isCopy"`
	}
)
