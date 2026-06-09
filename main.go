package main

import (
	"fmt"
	"log"
	"os"
	"videoBackend/internal/bootstrap"
	"videoBackend/internal/database"
	"videoBackend/internal/http/router"
	"videoBackend/internal/maintenance"
	"videoBackend/internal/migration/localmedia"
	"videoBackend/internal/migration/sqlite2mysql"
)

func main() {
	basePath, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}

	app, err := bootstrap.New(basePath)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if app.Logger != nil {
			_ = app.Logger.Sync()
		}
	}()

	command := "serve"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}

	switch command {
	case "serve":
		engine := router.New(app)
		if err := engine.Run(app.Config.Server.Port); err != nil {
			log.Fatal(err)
		}
	case "migrate-schema":
		if err := database.AutoMigrate(app.DB); err != nil {
			log.Fatal(err)
		}
		fmt.Println("schema migrated")
	case "prune-schema-plan":
		report, err := database.PruneUnusedTablesPlan(app.DB)
		if err != nil {
			log.Fatal(err)
		}
		printPruneReport("schema prune plan", report)
	case "prune-schema":
		report, err := database.PruneUnusedTables(app.DB)
		if err != nil {
			log.Fatal(err)
		}
		printPruneReport("schema pruned", report)
	case "backfill-project-video":
		if len(os.Args) < 4 {
			log.Fatal("usage: videoBackend backfill-project-video <project_id> <storage/video relative path>")
		}
		report, err := maintenance.BackfillProjectVideo(app.DB, app.Config, os.Args[2], os.Args[3])
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("project video backfilled: project_id=%s stage_id=%s generated_video_id=%s created_video_row=%t video_url=%s storage_path=%s file_size=%d\n",
			report.ProjectID,
			report.StageID,
			report.GeneratedVideoID,
			report.CreatedVideoRow,
			report.VideoURL,
			report.StoragePath,
			report.FileSize,
		)
	case "migration-plan":
		fmt.Print(sqlite2mysql.PlanReport())
	case "import-dump":
		if len(os.Args) < 3 {
			log.Fatal("usage: videoBackend import-dump <dump.json>")
		}
		if err := sqlite2mysql.ImportDumpFile(app.DB, os.Args[2]); err != nil {
			log.Fatal(err)
		}
		fmt.Println("dump imported")
	case "verify-dump":
		if len(os.Args) < 3 {
			log.Fatal("usage: videoBackend verify-dump <dump.json>")
		}
		report, err := sqlite2mysql.VerifyDumpFile(app.DB, os.Args[2])
		fmt.Print(report)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("dump verified")
	case "repair-video-urls":
		report, err := localmedia.RepairVideoStageURLs(app.DB, app.Config)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("video urls repaired: stages_scanned=%d stages_updated=%d videos_updated=%d\n",
			report.StagesScanned,
			report.StagesUpdated,
			report.VideosUpdated,
		)
	default:
		log.Fatalf("unknown command: %s", command)
	}
}

func printPruneReport(title string, report *database.PruneReport) {
	if report == nil {
		fmt.Printf("%s: kept=0 dropped=0\n", title)
		return
	}
	fmt.Printf("%s: kept=%d dropped=%d\n", title, len(report.KeptTables), len(report.DroppedTables))
	if len(report.KeptTables) > 0 {
		fmt.Println("kept tables:")
		for _, table := range report.KeptTables {
			fmt.Printf("- %s\n", table)
		}
	}
	if len(report.DroppedTables) > 0 {
		fmt.Println("dropped tables:")
		for _, table := range report.DroppedTables {
			fmt.Printf("- %s\n", table)
		}
	}
}
