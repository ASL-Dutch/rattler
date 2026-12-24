package cmd

import (
	"os"
	"os/signal"
	"syscall"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"sysafari.com/softpak/rattler/internal/archive"
	"sysafari.com/softpak/rattler/internal/config"
)

var archiveCmd = &cobra.Command{
	Use:   "archive",
	Short: "Archive overdue SoftPak files into monthly zip packages",
	Run: func(cmd *cobra.Command, args []string) {
		if err := config.LoadConfig(); err != nil {
			log.Fatalf("Failed to initialize configuration: %v", err)
		}
		if !config.GlobalConfig.Archive.Enabled {
			log.Fatal("archive.enabled is false")
		}
		if config.GlobalConfig.Archive.RootDir == "" {
			log.Fatal("archive.root-dir is empty")
		}

		opts := archive.Options{
			RootDir:     config.GlobalConfig.Archive.RootDir,
			ActiveYears: config.GlobalConfig.Archive.ActiveYears,
			WindowStart: config.GlobalConfig.Archive.WindowStart,
			WindowEnd:   config.GlobalConfig.Archive.WindowEnd,
		}
		for _, src := range config.GlobalConfig.ResolveArchiveSources() {
			opts.Sources = append(opts.Sources, archive.Source{
				ID:         src.ID,
				Dirs:       src.Dirs(),
				BackupRoot: src.BackupDir,
			})
		}
		if len(opts.Sources) == 0 {
			log.Fatal("no archive sources resolved; enable watchers or set archive.sources")
		}

		stop := make(chan struct{})
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
		go func() {
			<-sig
			close(stop)
		}()

		log.Infof("archive service started root=%s sources=%d window=%s-%s",
			opts.RootDir, len(opts.Sources), opts.WindowStart, opts.WindowEnd)
		archive.Loop(opts, stop)
		log.Info("archive service stopped")
	},
}

func init() {
	rootCmd.AddCommand(archiveCmd)
}
