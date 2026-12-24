// Package config provides configuration management for the application.
// It centralizes all configuration parameters and provides a unified interface
// for accessing them without direct coupling to viper.
package config

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"sysafari.com/softpak/rattler/internal/component"
	"sysafari.com/softpak/rattler/internal/model"
	"sysafari.com/softpak/rattler/internal/util"
)

// Global configuration instance and removers
var (
	GlobalConfig *AppConfig

	// FileMoverQueue 全局文件移动队列
	FileMoverQueue *component.CustomQueue
)

// Apponfig represents the root application configuration
type AppConfig struct {
	// Port is the HTTP server port
	Port int `mapstructure:"port"`

	// Log contains logging configuration
	Log LogConfig `mapstructure:"log"`

	// Storage contains service directories for different countries
	Storage ServiceDirs `mapstructure:"storage"`

	// Import contains import configuration
	Import ImportConfig `mapstructure:"import"`

	// Watchers configuration for monitoring files
	Watchers WatchersConfig `mapstructure:"watchers"`

	// TempDir is the directory for temporary files
	TempDir string `mapstructure:"tmp-dir"`

	// FileMover configuration for file mover
	FileMover FileMoverConfig `mapstructure:"file-mover"`

	// RabbitMQ configuration
	RabbitMQ RabbitMQConfig `mapstructure:"rabbitmq"`

	// Archive 历史文件压缩归档
	Archive ArchiveConfig `mapstructure:"archive"`
}

// ArchiveConfig 归档进程与查询共用配置
type ArchiveConfig struct {
	Enabled     bool            `mapstructure:"enabled"`
	RootDir     string          `mapstructure:"root-dir"`
	ActiveYears int             `mapstructure:"active-years"`
	WindowStart string          `mapstructure:"window-start"`
	WindowEnd   string          `mapstructure:"window-end"`
	Sources     []ArchiveSource `mapstructure:"sources"`
}

// ArchiveSource 一个归档来源
type ArchiveSource struct {
	ID      string `mapstructure:"id"`
	Kind    string `mapstructure:"kind"`
	Country string `mapstructure:"country"`
}

// LogConfig contains logging configuration
type LogConfig struct {
	// Level is the logging level (debug, info, warn, error)
	Level string `mapstructure:"level"`

	// Directory is the directory where log files are stored
	Directory string `mapstructure:"directory"`
}

// CountryDirs contains directory configuration for a specific country
type CountryDirs struct {
	// TaxBillOriginal is the flat directory for historical / pre-backup tax bill PDFs (Web 下载原路径).
	TaxBillOriginal string `mapstructure:"tax-bill-original"`

	// TaxBillBackup is the root of dated tax bill backups (Web 下载备份路径，结构 backup/yyyy/mm/).
	TaxBillBackup string `mapstructure:"tax-bill-backup"`

	// TaxBill is deprecated; use tax-bill-backup when only this field is set (兼容旧配置).
	TaxBill string `mapstructure:"tax-bill"`

	// Export is the directory for export backup files
	Export string `mapstructure:"export"`
}

func (d CountryDirs) resolvedTaxBillOriginal() string {
	return strings.TrimSpace(d.TaxBillOriginal)
}

func (d CountryDirs) resolvedTaxBillBackup() string {
	if b := strings.TrimSpace(d.TaxBillBackup); b != "" {
		return b
	}
	return strings.TrimSpace(d.TaxBill)
}

// ServiceDirs contains service directories for different countries
type ServiceDirs struct {
	// NL contains directory configuration for Netherlands
	NL CountryDirs `mapstructure:"nl"`

	// BE contains directory configuration for Belgium
	BE CountryDirs `mapstructure:"be"`
}

// ImportConfig contains import configuration
type ImportConfig struct {
	// XMLDir is the directory for imported XML files
	XMLDir string `mapstructure:"xml-dir"`
}

// CountryWatchConfig contains watch configuration for a specific country
type CountryWatchConfig struct {
	// Enabled indicates whether watching is enabled for this country
	Enabled bool `mapstructure:"enabled"`

	// KeepOriginal indicates whether to keep the original file
	KeepOriginal bool `mapstructure:"keep-original"`

	// WatchDir is the directory to watch for new files
	WatchDir string `mapstructure:"watch-dir"`

	// BackupDir is the directory for backups of processed files
	BackupDir string `mapstructure:"backup-dir"`
}

// ExportWatchConfig contains Export (XML) watch configuration
type ExportWatchConfig struct {
	// Enabled indicates whether Export watching is enabled
	Enabled bool `mapstructure:"enabled"`

	// XMLReadiness contains readiness-check config for export XML file reads
	XMLReadiness ExportXMLReadinessConfig `mapstructure:"xml-readiness"`

	// NL contains watch configuration for Netherlands
	NL CountryWatchConfig `mapstructure:"nl"`

	// BE contains watch configuration for Belgium
	BE CountryWatchConfig `mapstructure:"be"`
}

// ExportXMLReadinessConfig contains readiness parameters for reading export XML files safely
type ExportXMLReadinessConfig struct {
	// MaxAttempts is the max retry count when waiting file readiness
	MaxAttempts int `mapstructure:"max-attempts"`

	// CheckIntervalMs is the interval in milliseconds between retries
	CheckIntervalMs int `mapstructure:"check-interval-ms"`

	// MinContentSize is the minimal content size(bytes) to consider as potentially valid
	MinContentSize int64 `mapstructure:"min-content-size"`
}

// PdfWatchConfig contains PDF watch configuration
type PdfWatchConfig struct {
	// Enabled indicates whether PDF watching is enabled
	Enabled bool `mapstructure:"enabled"`

	// TaxInfoPublish contains tax-bill parse and publish configuration
	TaxInfoPublish TaxInfoPublishConfig `mapstructure:"tax-info-publish"`

	// NL contains watch configuration for Netherlands
	NL CountryWatchConfig `mapstructure:"nl"`

	// BE contains watch configuration for Belgium
	BE CountryWatchConfig `mapstructure:"be"`
}

// TaxInfoPublishConfig contains readiness and publish parameters for tax-bill PDF info
type TaxInfoPublishConfig struct {
	// Enabled indicates whether publishing parsed tax-bill info is enabled
	Enabled bool `mapstructure:"enabled"`

	// MaxAttempts is max retry count when waiting file readiness and parse success
	MaxAttempts int `mapstructure:"max-attempts"`

	// CheckIntervalMs is retry interval in milliseconds
	CheckIntervalMs int `mapstructure:"check-interval-ms"`

	// MinContentSize is minimal file size(bytes) to consider as potentially ready
	MinContentSize int64 `mapstructure:"min-content-size"`
}

// FileReadinessConfig 文件监听层「写入完成」检测参数（FileProcessor 在入队后、业务处理前使用）
type FileReadinessConfig struct {
	// MaxAttempts 轮询次数上限（默认 40）
	MaxAttempts int `mapstructure:"max-attempts"`

	// PollIntervalMs 每次 stat 间隔（毫秒，默认 500）
	PollIntervalMs int `mapstructure:"poll-interval-ms"`

	// StabilityRequiredHits 连续多少次文件大小相同视为写入稳定（默认 2）
	StabilityRequiredHits int `mapstructure:"stability-required-hits"`
}

// WatchersConfig contains all watchers configuration
type WatchersConfig struct {
	// WatchSubdirs 是否递归监听子目录；默认 false，仅监听目标目录本身，避免递归风险
	WatchSubdirs bool `mapstructure:"watch-subdirs"`

	// FileReadiness 监听层文件就绪检测（与业务层 xml-readiness / tax-info-publish 互补）
	FileReadiness FileReadinessConfig `mapstructure:"file-readiness"`

	// Export contains Export (XML) watch configuration
	Export ExportWatchConfig `mapstructure:"export"`

	// Pdf contains PDF watch configuration
	Pdf PdfWatchConfig `mapstructure:"pdf"`
}

// FileMoverConfig contains file mover configuration
type FileMoverConfig struct {
	// Enabled indicates whether file mover is enabled
	Enabled bool `mapstructure:"enabled"`

	// QueueSize is the size of the file removal queue
	QueueSize int `mapstructure:"queue-size"`

	// QueueName is the name of the file removal queue
	QueueName string `mapstructure:"queue-name"`

	// WorkerCount 工作线程数量，最大不超过5
	WorkerCount int `mapstructure:"worker-count"`
}

// RabbitMQConfig contains RabbitMQ configuration
type RabbitMQConfig struct {
	// URL is the RabbitMQ server URL
	URL string `mapstructure:"url"`

	// Heartbeat is the heartbeat interval
	Heartbeat string `mapstructure:"heartbeat"`

	// ConnectionTimeout is the connection timeout
	ConnectionTimeout string `mapstructure:"connection-timeout"`

	// MaxConnections is the maximum number of connections
	MaxConnections int `mapstructure:"max-connections"`

	// MaxChannelsPerConn is the maximum number of channels per connection
	MaxChannelsPerConn int `mapstructure:"max-channels-per-conn"`

	// AutoReconnect indicates whether to reconnect automatically
	AutoReconnect bool `mapstructure:"auto-reconnect"`

	// ReconnectInterval is the interval between reconnection attempts
	ReconnectInterval string `mapstructure:"reconnect-interval"`

	// PrefetchCount is the prefetch count for consumers
	PrefetchCount int `mapstructure:"prefetch-count"`

	// AutoAck indicates whether to auto-acknowledge messages
	AutoAck bool `mapstructure:"auto-ack"`

	// Import contains RabbitMQ configuration for importing
	Import RabbitMQImportConfig `mapstructure:"import"`

	// Export contains RabbitMQ configuration for exporting
	Export RabbitMQExportConfig `mapstructure:"export"`
}

// RabbitMQImportConfig contains RabbitMQ configuration for importing
type RabbitMQImportConfig struct {
	// Consumer is the consumer name
	Consumer string `mapstructure:"consumer"`

	// Exchange is the exchange name
	Exchange string `mapstructure:"exchange"`

	// ExchangeType is the exchange type
	ExchangeType string `mapstructure:"exchange-type"`

	// Queue is the queue name
	Queue string `mapstructure:"queue"`
}

// RabbitMQExportConfig contains RabbitMQ configuration for exporting
type RabbitMQExportConfig struct {
	// Exchange is the exchange name
	Exchange string `mapstructure:"exchange"`

	// ExchangeType is the exchange type
	ExchangeType string `mapstructure:"exchange-type"`

	// Queue is the queue name prefix
	Queue string `mapstructure:"queue"`
}

// LoadConfig 只加载配置，不启动文件移动队列。归档进程使用。
func LoadConfig() error {
	config := &AppConfig{}
	if err := viper.Unmarshal(config); err != nil {
		return fmt.Errorf("unable to decode configuration: %v", err)
	}
	applyArchiveDefaults(config)
	GlobalConfig = config
	log.Infof("Configuration loaded successfully")
	return nil
}

func applyArchiveDefaults(c *AppConfig) {
	if c.Archive.ActiveYears <= 0 {
		c.Archive.ActiveYears = 3
	}
	if strings.TrimSpace(c.Archive.WindowStart) == "" {
		c.Archive.WindowStart = "05:00"
	}
	if strings.TrimSpace(c.Archive.WindowEnd) == "" {
		c.Archive.WindowEnd = "09:00"
	}
	if len(c.Archive.Sources) == 0 {
		c.Archive.Sources = defaultArchiveSources(c)
	}
}

// defaultArchiveSources 在未手写 sources 时，按已启用的监听国家生成。
// sources 不是路径清单：目录一律取自 storage。
func defaultArchiveSources(c *AppConfig) []ArchiveSource {
	var out []ArchiveSource
	add := func(kind, country string, enabled bool, hasPath bool) {
		if !enabled || !hasPath {
			return
		}
		cc := strings.ToUpper(country)
		out = append(out, ArchiveSource{
			ID:      kind + "-" + strings.ToLower(cc),
			Kind:    kind,
			Country: cc,
		})
	}
	nlTax := c.GetStorageTaxBillOriginalDir("NL") != "" || c.GetStorageTaxBillBackupDir("NL") != ""
	beTax := c.GetStorageTaxBillOriginalDir("BE") != "" || c.GetStorageTaxBillBackupDir("BE") != ""
	add("tax-bill", "NL", c.Watchers.Pdf.Enabled && c.Watchers.Pdf.NL.Enabled, nlTax)
	add("tax-bill", "BE", c.Watchers.Pdf.Enabled && c.Watchers.Pdf.BE.Enabled, beTax)
	add("export", "NL", c.Watchers.Export.Enabled && c.Watchers.Export.NL.Enabled, c.GetStorageExportDir("NL") != "")
	add("export", "BE", c.Watchers.Export.Enabled && c.Watchers.Export.BE.Enabled, c.GetStorageExportDir("BE") != "")
	return out
}

// ArchiveSourceID 返回某类文件在归档目录中的 source id。
func (c *AppConfig) ArchiveSourceID(kind, country string) string {
	kind = strings.ToLower(strings.TrimSpace(kind))
	country = strings.ToUpper(strings.TrimSpace(country))
	for _, src := range c.ResolveArchiveSources() {
		if src.Kind == kind && src.Country == country && src.ID != "" {
			return src.ID
		}
	}
	if kind == "" || country == "" {
		return ""
	}
	return kind + "-" + strings.ToLower(country)
}

// InitConfig initializes the global configuration from viper
func InitConfig() error {
	if err := LoadConfig(); err != nil {
		return err
	}

	// 开启文件移动处理
	// 考虑到：
	// 1. 文件移动属于文件系统操作，可能在系统繁忙时，文件移动处理会阻塞，因此考虑异步处理
	// 2. 也就是所有涉及到文件系统中文件修改路径的操作，都应该放入此队列中交由异步队列处理
	InitFileMover()
	return nil
}

// ResolveArchiveSources 把配置中的 source 解析成实际目录。
func (c *AppConfig) ResolveArchiveSources() []ArchiveResolvedSource {
	var out []ArchiveResolvedSource
	for _, src := range c.Archive.Sources {
		id := strings.TrimSpace(src.ID)
		kind := strings.ToLower(strings.TrimSpace(src.Kind))
		country := strings.ToUpper(strings.TrimSpace(src.Country))
		if id == "" || country == "" {
			continue
		}
		item := ArchiveResolvedSource{ID: id, Kind: kind, Country: country}
		switch kind {
		case "tax-bill":
			item.OriginalDir = c.GetStorageTaxBillOriginalDir(country)
			item.BackupDir = c.GetStorageTaxBillBackupDir(country)
		case "export":
			item.BackupDir = c.GetStorageExportDir(country)
		default:
			continue
		}
		if item.OriginalDir == "" && item.BackupDir == "" {
			continue
		}
		out = append(out, item)
	}
	return out
}

// ArchiveResolvedSource 已解析路径的归档来源
type ArchiveResolvedSource struct {
	ID          string
	Kind        string
	Country     string
	OriginalDir string
	BackupDir   string
}

func (s ArchiveResolvedSource) Dirs() []string {
	var dirs []string
	if strings.TrimSpace(s.OriginalDir) != "" {
		dirs = append(dirs, s.OriginalDir)
	}
	if strings.TrimSpace(s.BackupDir) != "" && s.BackupDir != s.OriginalDir {
		dirs = append(dirs, s.BackupDir)
	}
	return dirs
}

// handleFileMover 文件移动处理函数
func handleFileMover(param string) error {
	log.Infof("[%s] 开始处理文件移动任务: %s", FileMoverQueue.Name, param)

	// 解析文件移动参数
	var fileMoverParam model.FileMoverParam
	if err := json.Unmarshal([]byte(param), &fileMoverParam); err != nil {
		log.Errorf("[%s] 解析文件移动参数失败: %v", FileMoverQueue.Name, err)
		return err
	}

	// 确保源文件和目标目录使用绝对路径
	sourceFile := fileMoverParam.SourceFile
	if !filepath.IsAbs(sourceFile) && util.IsExists(sourceFile) {
		sourceFile, _ = filepath.Abs(sourceFile)
	}

	// 确保目标目录是绝对路径
	moveTo := fileMoverParam.MoveTo
	if !filepath.IsAbs(moveTo) {
		absMoveTo, _ := filepath.Abs(moveTo)
		moveTo = absMoveTo
	}

	if fileMoverParam.IsCopy {
		// 复制文件
		if err := util.CopyFile(sourceFile, moveTo); err != nil {
			log.Errorf("[%s] 复制文件失败: %v", FileMoverQueue.Name, err)
			return err
		}
	} else {
		// 移动文件, 如果目标目录不存在则创建
		if err := util.MoveFile(sourceFile, moveTo, true); err != nil {
			log.Errorf("[%s] 移动文件失败: %v", FileMoverQueue.Name, err)
			return err
		}
	}

	log.Infof("[%s] 成功移动文件: %s -> %s", FileMoverQueue.Name, sourceFile, moveTo)

	return nil
}

// InitFileMover initializes file removal queues based on configuration
func InitFileMover() {
	// Initialize NL remover if enabled
	if GlobalConfig.FileMover.Enabled {
		queueSize := GlobalConfig.FileMover.QueueSize

		if queueSize <= 0 {
			queueSize = 500
		}

		queueName := GlobalConfig.FileMover.QueueName
		if queueName == "" {
			queueName = "global_async_file_mover"
		}

		workerCount := GlobalConfig.FileMover.WorkerCount
		if workerCount <= 0 {
			workerCount = 2 // 默认2个工作线程
		}

		FileMoverQueue = component.NewCustomQueue(queueSize, queueName, workerCount)

		log.Infof("启动文件移动队列 %s，缓冲大小: %d，工作线程数: %d", queueName, queueSize, workerCount)

		// 启动消费者处理函数
		FileMoverQueue.StartConsumer(handleFileMover)

		// 注意：这里不要调用Wait方法，否则会阻塞主线程
		// FileMoverQueue.Wait() - 不应在这里调用
	}
}

// PublishFileMover 发布文件移动消息
func PublishFileMover(param model.FileMoverParam) {
	msg, err := json.Marshal(param)
	if err != nil {
		log.Errorf("序列化文件移动参数失败: %v", err)
	}

	FileMoverQueue.Publish(string(msg))

}

// GetPort returns the HTTP server port with a default if not set
func (c *AppConfig) GetPort() string {
	if c.Port <= 0 {
		return "7003" // Default port
	}
	return fmt.Sprintf("%d", c.Port)
}

// GetLogLevel returns the log level with a default if not set
func (c *AppConfig) GetLogLevel() string {
	if c.Log.Level == "" {
		return "info" // Default log level
	}
	return c.Log.Level
}

// GetLogDirectory returns the log directory with a default if not set
func (c *AppConfig) GetLogDirectory() string {
	if c.Log.Directory == "" {
		return "tmp/logs/" // Default log directory
	}
	return c.Log.Directory
}

// GetTempDir returns the temporary directory with a default if not set
func (c *AppConfig) GetTempDir() string {
	if c.TempDir == "" {
		return "tmp/run" // Default temporary directory
	}
	return c.TempDir
}

// GetExportWatchDir returns the Export watch directory for a specific country
func (c *AppConfig) GetExportWatchDir(country string) string {
	country = normalizeCountry(country)

	if country == "NL" {
		return c.Watchers.Export.NL.WatchDir
	} else if country == "BE" {
		return c.Watchers.Export.BE.WatchDir
	} else {
		return ""
	}
}

// GetExportBackupDir returns the Export backup directory for a specific country
func (c *AppConfig) GetExportBackupDir(country string) string {
	country = normalizeCountry(country)

	if country == "NL" {
		return c.Watchers.Export.NL.BackupDir
	} else if country == "BE" {
		return c.Watchers.Export.BE.BackupDir
	} else {
		return ""
	}
}

// GetPdfWatchDir returns the PDF watch directory for a specific country
func (c *AppConfig) GetPdfWatchDir(country string) string {
	country = normalizeCountry(country)

	if country == "NL" {
		return c.Watchers.Pdf.NL.WatchDir
	} else if country == "BE" {
		return c.Watchers.Pdf.BE.WatchDir
	} else {
		return ""
	}
}

// GetPdfBackupDir returns the PDF backup directory for a specific country
func (c *AppConfig) GetPdfBackupDir(country string) string {
	country = normalizeCountry(country)

	if country == "NL" {
		return c.Watchers.Pdf.NL.BackupDir
	} else if country == "BE" {
		return c.Watchers.Pdf.BE.BackupDir
	} else {
		return ""
	}
}

// IsExportWatcherEnabled checks if Export watcher is enabled for a specific country
func (c *AppConfig) IsExportWatcherEnabled(country string) bool {
	if !c.Watchers.Export.Enabled {
		return false
	}

	country = normalizeCountry(country)

	if country == "NL" {
		return c.Watchers.Export.NL.Enabled
	} else if country == "BE" {
		return c.Watchers.Export.BE.Enabled
	} else {
		return false
	}
}

// IsPdfWatcherEnabled checks if PDF watcher is enabled for a specific country
func (c *AppConfig) IsPdfWatcherEnabled(country string) bool {
	if !c.Watchers.Pdf.Enabled {
		return false
	}

	country = normalizeCountry(country)

	if country == "NL" {
		return c.Watchers.Pdf.NL.Enabled
	} else if country == "BE" {
		return c.Watchers.Pdf.BE.Enabled
	} else {
		return false
	}
}

// IsTaxInfoPublishEnabled checks whether tax-bill parsed info publish is enabled
func (c *AppConfig) IsTaxInfoPublishEnabled() bool {
	return c.Watchers.Pdf.Enabled && c.Watchers.Pdf.TaxInfoPublish.Enabled
}

// IsKeepOriginalEnabled checks if keep original is enabled for a specific country
func (c *AppConfig) IsKeepOriginalEnabled(country string) bool {
	if !c.Watchers.Pdf.Enabled {
		return false
	}

	country = normalizeCountry(country)

	if country == "NL" {
		return c.Watchers.Pdf.NL.KeepOriginal
	} else if country == "BE" {
		return c.Watchers.Pdf.BE.KeepOriginal
	} else {
		return false
	}

}

// GetTaxBillDir returns the tax bill directory for a specific country
func (c *AppConfig) GetTaxBillDir(country string) string {
	country = normalizeCountry(country)

	if country == "NL" {
		return c.Watchers.Pdf.NL.BackupDir
	} else if country == "BE" {
		return c.Watchers.Pdf.BE.BackupDir
	} else {
		return ""
	}
}

// GetStorageTaxBillOriginalDir returns the flat original tax bill directory for Web download.
func (c *AppConfig) GetStorageTaxBillOriginalDir(country string) string {
	country = normalizeCountry(country)
	switch country {
	case "NL":
		return c.Storage.NL.resolvedTaxBillOriginal()
	case "BE":
		return c.Storage.BE.resolvedTaxBillOriginal()
	default:
		return ""
	}
}

// GetStorageTaxBillBackupDir returns the dated backup root for Web download.
func (c *AppConfig) GetStorageTaxBillBackupDir(country string) string {
	country = normalizeCountry(country)
	switch country {
	case "NL":
		return c.Storage.NL.resolvedTaxBillBackup()
	case "BE":
		return c.Storage.BE.resolvedTaxBillBackup()
	default:
		return ""
	}
}

// GetStorageTaxBillDir returns the backup tax bill directory (兼容旧调用，等同 GetStorageTaxBillBackupDir).
func (c *AppConfig) GetStorageTaxBillDir(country string) string {
	return c.GetStorageTaxBillBackupDir(country)
}

// GetStorageExportDir returns the storage export directory for a specific country
func (c *AppConfig) GetStorageExportDir(country string) string {
	country = normalizeCountry(country)

	if country == "NL" {
		return c.Storage.NL.Export
	} else if country == "BE" {
		return c.Storage.BE.Export
	} else {
		return ""
	}
}

// GetImportXMLDir returns the import XML directory
func (c *AppConfig) GetImportXMLDir() string {
	return c.Import.XMLDir
}

// normalizeCountry normalizes country code to uppercase
func normalizeCountry(country string) string {
	return strings.ToUpper(country)
}
