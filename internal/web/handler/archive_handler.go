package handler

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
	"sysafari.com/softpak/rattler/internal/model"
	"sysafari.com/softpak/rattler/internal/service"
)

func apiFail(c echo.Context, status int, msg string) error {
	return c.JSON(status, &model.ResponseError{
		Status: model.FAIL,
		Errors: []string{msg},
	})
}

// ListArchives 按时间范围列出归档 zip
// @Summary      列出归档 zip
// @Description  按年月闭区间列出月度归档包。source 可选，如 tax-bill-nl、export-be
// @Tags         archive
// @Produce      json
// @Param        from    query  string  true   "起始年月 YYYY-MM"
// @Param        to      query  string  true   "结束年月 YYYY-MM"
// @Param        source  query  string  false  "归档来源 id"
// @Success      200 {array} service.ArchiveZipInfo
// @Failure      400 {object} model.ResponseError
// @Router       /api/archives [get]
func ListArchives(c echo.Context) error {
	from := strings.TrimSpace(c.QueryParam("from"))
	to := strings.TrimSpace(c.QueryParam("to"))
	source := strings.TrimSpace(c.QueryParam("source"))
	items, err := service.ListArchiveZips(from, to, source)
	if err != nil {
		return apiFail(c, http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, items)
}

// DownloadArchiveZip 下载月度归档 zip
// @Summary      下载归档 zip
// @Description  下载指定来源、年、月的整包 zip，不抽取单文件
// @Tags         archive
// @Produce      octet-stream
// @Param        source  path  string  true  "归档来源 id"
// @Param        year    path  string  true  "年 YYYY"
// @Param        month   path  string  true  "月 MM"
// @Success      200 {file} binary "zip 内容"
// @Failure      404 {object} model.ResponseError
// @Router       /api/archives/{source}/{year}/{month}/download [get]
func DownloadArchiveZip(c echo.Context) error {
	source := c.Param("source")
	year := c.Param("year")
	month := c.Param("month")
	path, err := service.ResolveArchiveZip(source, year, month)
	if err != nil {
		return apiFail(c, http.StatusNotFound, err.Error())
	}
	name := year + "-" + month + ".zip"
	if len(month) == 1 {
		name = year + "-0" + month + ".zip"
	}
	return c.Attachment(path, name)
}

// DownloadTaxBillAlias 规范别名：错误用 JSON
// @Summary      下载税金单（规范路径）
// @Tags         tax-bill
// @Produce      octet-stream
// @Param        country   path  string  true  "国家代码(NL|BE)"
// @Param        filename  path  string  true  "原始文件名"
// @Success      200 {file} binary "文件内容"
// @Failure      400 {object} model.ResponseError
// @Failure      404 {object} model.ResponseError
// @Router       /api/tax-bills/{country}/files/{filename} [get]
func DownloadTaxBillAlias(c echo.Context) error {
	country := strings.ToUpper(c.Param("country"))
	filename := c.Param("filename")
	if country != "NL" && country != "BE" {
		return apiFail(c, http.StatusBadRequest, "不支持的国家代码，只支持 NL 或 BE")
	}
	if filename == "" || strings.Contains(filename, "..") || strings.Contains(filename, "/") || strings.Contains(filename, "\\") {
		return apiFail(c, http.StatusBadRequest, "无效的文件名格式")
	}
	path, err := service.NewTaxBillService().FindTaxBillFile(filename, country)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{
			"status":              model.FAIL,
			"errors":              []string{err.Error()},
			"archiveDownloadPath": archivePathFromErr(err.Error()),
		})
	}
	return c.Attachment(path, filename)
}

func archivePathFromErr(msg string) string {
	const mark = "/api/archives/"
	if i := strings.Index(msg, mark); i >= 0 {
		return strings.TrimSpace(msg[i:])
	}
	return ""
}

// DownloadExportAlias 规范别名，复用 Export 下载逻辑
func DownloadExportAlias(c echo.Context) error {
	return DownloadExportXml(c)
}
