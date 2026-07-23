package main

import (
	"fmt"
	"os"
)

// runFetch fetches asset metadata from Nexus and stores it in BoltDB
func runFetch(cfg Config) error {
	fmt.Printf("[Fetch] Target Repository: %s\n", cfg.NexusRepo)
	fmt.Printf("[Fetch] Nexus URL: %s\n", cfg.NexusURL)
	fmt.Printf("[Fetch] Caching into DB: %s\n", cfg.DBPath)

	storage, err := OpenStorage(cfg.DBPath)
	if err != nil {
		return fmt.Errorf("failed to open storage: %w", err)
	}
	defer storage.Close()

	nexus := NewNexusClient(cfg.NexusURL, cfg.NexusUser, cfg.NexusPass)

	fmt.Println("[Fetch] Retrieving assets...")
	err = nexus.FetchAllAssets(cfg.NexusRepo, storage, func(fetched, total int) {
		fmt.Printf("\r[Fetch] Fetched %d assets", fetched)
	})
	if err != nil {
		return fmt.Errorf("fetch failed: %w", err)
	}

	// Print final count
	count, err := storage.GetAssetCount()
	if err != nil {
		return fmt.Errorf("failed to count assets: %w", err)
	}
	fmt.Printf("\n[Fetch] Completed: %d assets cached\n", count)

	return nil
}

// runMigrate reads from BoltDB and uploads assets to Reposilite
func runMigrate(cfg Config) error {
	fmt.Printf("[Migrate] Source Repo (Nexus): %s\n", cfg.NexusRepo)
	fmt.Printf("[Migrate] Destination Repo (Reposilite): %s\n", cfg.ReposiliteRepo)
	fmt.Printf("[Migrate] Reading from DB: %s\n", cfg.DBPath)

	storage, err := OpenStorage(cfg.DBPath)
	if err != nil {
		return fmt.Errorf("failed to open storage: %w", err)
	}
	defer storage.Close()

	nexus := NewNexusClient(cfg.NexusURL, cfg.NexusUser, cfg.NexusPass)
	reposilite := NewReposiliteClient(cfg.ReposiliteURL, cfg.ReposiliteUser, cfg.ReposilitePass)

	// Reset previously failed assets so they get retried
	resetCount, err := storage.ResetFailedToPending()
	if err != nil {
		return fmt.Errorf("failed to reset failed assets: %w", err)
	}
	if resetCount > 0 {
		fmt.Printf("[Migrate] Resetting %d previously failed assets for retry\n", resetCount)
	}

	// Get pending assets
	assets, err := storage.GetPendingAssets()
	if err != nil {
		return fmt.Errorf("failed to get pending assets: %w", err)
	}

	fmt.Printf("[Migrate] %d assets to migrate\n", len(assets))

	successCount := 0
	failCount := 0
	skipCount := 0

	for i, asset := range assets {
		fmt.Printf("\r[Migrate] [%d/%d] %s", i+1, len(assets), asset.Path)

		// Download from Nexus
		data, err := nexus.DownloadAsset(asset.DownloadURL)
		if err != nil {
			fmt.Printf("\n[Migrate] ERROR downloading %s: %v\n", asset.Path, err)
			if markErr := storage.MarkAssetStatus(asset.Path, StatusFailed, err.Error()); markErr != nil {
				fmt.Printf("[Migrate] Failed to update status: %v\n", markErr)
			}
			failCount++
			continue
		}

		// Upload to Reposilite
		err = reposilite.UploadAsset(cfg.ReposiliteRepo, asset.Path, data)
		if err != nil {
			fmt.Printf("\n[Migrate] ERROR uploading %s: %v\n", asset.Path, err)
			if markErr := storage.MarkAssetStatus(asset.Path, StatusFailed, err.Error()); markErr != nil {
				fmt.Printf("[Migrate] Failed to update status: %v\n", markErr)
			}
			failCount++

			// Check for permission-related errors and advise early exit
			if os.IsPermission(err) {
				fmt.Println("[Migrate] Permission error detected — stopping migration. Fix permissions and re-run to resume.")
				break
			}
			continue
		}

		// Mark as done
		if markErr := storage.MarkAssetStatus(asset.Path, StatusDone, ""); markErr != nil {
			fmt.Printf("\n[Migrate] Failed to update status for %s: %v\n", asset.Path, markErr)
			skipCount++
			continue
		}
		successCount++
	}

	fmt.Printf("\n[Migrate] Completed: %d success, %d failed, %d skipped\n", successCount, failCount, skipCount)

	if failCount > 0 {
		return fmt.Errorf("migration completed with %d failures — re-run to retry", failCount)
	}

	return nil
}

// showStatus displays the current migration status from BoltDB
func showStatus(cfg Config) error {
	fmt.Printf("[Status] Target Repository: %s\n", cfg.NexusRepo)
	fmt.Printf("[Status] DB: %s\n", cfg.DBPath)

	storage, err := OpenStorage(cfg.DBPath)
	if err != nil {
		return fmt.Errorf("failed to open storage: %w", err)
	}
	defer storage.Close()

	report, err := storage.GetStatusReport()
	if err != nil {
		return fmt.Errorf("failed to get status report: %w", err)
	}

	fmt.Println()
	fmt.Printf("  Total:   %d\n", report.Total)
	fmt.Printf("  Pending: %d\n", report.Pending)
	fmt.Printf("  Done:    %d\n", report.Done)
	fmt.Printf("  Failed:  %d\n", report.Failed)

	if report.Failed > 0 {
		fmt.Println("\n[Status] Failed assets:")
		failed, err := storage.GetFailedAssets()
		if err != nil {
			return fmt.Errorf("failed to list failed assets: %w", err)
		}
		for _, f := range failed {
			fmt.Printf("  - %s: %s\n", f.Path, f.ErrorMessage)
		}
	}

	return nil
}
