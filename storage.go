package main

import (
	"encoding/json"
	"fmt"
	"time"

	bolt "go.etcd.io/bbolt"
)

// Storage wraps BoltDB operations for asset caching
type Storage struct {
	db *bolt.DB
}

const bucketName = "assets"

// OpenStorage opens a BoltDB database and ensures the bucket exists
func OpenStorage(dbPath string) (*Storage, error) {
	db, err := bolt.Open(dbPath, 0600, &bolt.Options{Timeout: 5 * time.Second})
	if err != nil {
		return nil, fmt.Errorf("failed to open BoltDB: %w", err)
	}

	err = db.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists([]byte(bucketName))
		return err
	})
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to create bucket: %w", err)
	}

	return &Storage{db: db}, nil
}

// Close closes the database
func (s *Storage) Close() error {
	return s.db.Close()
}

// SaveAsset stores an asset with PENDING status if not already present
func (s *Storage) SaveAsset(asset NexusAsset) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(bucketName))
		key := []byte(asset.Path)

		// If already exists and is DONE or PENDING, skip overwriting
		if existing := b.Get(key); existing != nil {
			var stored StoredAsset
			if err := json.Unmarshal(existing, &stored); err == nil {
				if stored.Status == StatusDone {
					return nil
				}
			}
		}

		stored := StoredAsset{
			ID:          asset.ID,
			Path:        asset.Path,
			DownloadURL: asset.DownloadURL,
			Repository:  asset.Repository,
			Format:      asset.Format,
			Sha1:        asset.Checksum.Sha1,
			Md5:         asset.Checksum.Md5,
			Status:      StatusPending,
		}

		data, err := json.Marshal(stored)
		if err != nil {
			return fmt.Errorf("failed to marshal asset: %w", err)
		}

		return b.Put(key, data)
	})
}

// GetPendingAssets returns all assets with PENDING status
func (s *Storage) GetPendingAssets() ([]StoredAsset, error) {
	var assets []StoredAsset

	err := s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(bucketName))
		c := b.Cursor()

		for k, v := c.First(); k != nil; k, v = c.Next() {
			var stored StoredAsset
			if err := json.Unmarshal(v, &stored); err != nil {
				continue
			}
			if stored.Status == StatusPending {
				assets = append(assets, stored)
			}
		}
		return nil
	})

	return assets, err
}

// GetFailedAssets returns all assets with FAILED status
func (s *Storage) GetFailedAssets() ([]StoredAsset, error) {
	var assets []StoredAsset

	err := s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(bucketName))
		c := b.Cursor()

		for k, v := c.First(); k != nil; k, v = c.Next() {
			var stored StoredAsset
			if err := json.Unmarshal(v, &stored); err != nil {
				continue
			}
			if stored.Status == StatusFailed {
				assets = append(assets, stored)
			}
		}
		return nil
	})

	return assets, err
}

// MarkAssetStatus updates the status of an asset
func (s *Storage) MarkAssetStatus(path string, status AssetStatus, errMsg string) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(bucketName))
		key := []byte(path)

		data := b.Get(key)
		if data == nil {
			return fmt.Errorf("asset not found: %s", path)
		}

		var stored StoredAsset
		if err := json.Unmarshal(data, &stored); err != nil {
			return fmt.Errorf("failed to unmarshal asset: %w", err)
		}

		stored.Status = status
		if errMsg != "" {
			stored.ErrorMessage = errMsg
		} else {
			stored.ErrorMessage = ""
		}

		updated, err := json.Marshal(stored)
		if err != nil {
			return fmt.Errorf("failed to marshal asset: %w", err)
		}

		return b.Put(key, updated)
	})
}

// ResetFailedToPending resets all FAILED assets back to PENDING for retry
func (s *Storage) ResetFailedToPending() (int, error) {
	count := 0
	err := s.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(bucketName))
		c := b.Cursor()

		for k, v := c.First(); k != nil; k, v = c.Next() {
			var stored StoredAsset
			if err := json.Unmarshal(v, &stored); err != nil {
				continue
			}
			if stored.Status == StatusFailed {
				stored.Status = StatusPending
				stored.ErrorMessage = ""
				updated, err := json.Marshal(stored)
				if err != nil {
					return err
				}
				if err := b.Put(k, updated); err != nil {
					return err
				}
				count++
			}
		}
		return nil
	})
	return count, err
}

// GetStatusReport returns a summary of asset statuses
func (s *Storage) GetStatusReport() (*StatusReport, error) {
	report := &StatusReport{}

	err := s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(bucketName))
		c := b.Cursor()

		for k, v := c.First(); k != nil; k, v = c.Next() {
			var stored StoredAsset
			if err := json.Unmarshal(v, &stored); err != nil {
				continue
			}

			report.Total++
			switch stored.Status {
			case StatusPending:
				report.Pending++
			case StatusDone:
				report.Done++
			case StatusFailed:
				report.Failed++
			}
		}
		return nil
	})

	return report, err
}

// GetAssetCount returns the total number of stored assets
func (s *Storage) GetAssetCount() (int, error) {
	count := 0
	err := s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(bucketName))
		stats := b.Stats()
		count = stats.KeyN
		return nil
	})
	return count, err
}
