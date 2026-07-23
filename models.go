package main

// AssetStatus represents the migration status of an asset
type AssetStatus string

const (
	StatusPending AssetStatus = "PENDING"
	StatusDone    AssetStatus = "DONE"
	StatusFailed  AssetStatus = "FAILED"
)

// NexusAsset represents an asset item from Nexus REST API
type NexusAsset struct {
	ID           string          `json:"id"`
	Path         string          `json:"path"`
	DownloadURL  string          `json:"downloadUrl"`
	Repository   string          `json:"repository"`
	Format       string          `json:"format"`
	Checksum     NexusChecksum   `json:"checksum"`
}

// NexusChecksum holds checksum values
type NexusChecksum struct {
	Sha1 string `json:"sha1"`
	Md5  string `json:"md5"`
}

// NexusAssetsResponse is the paginated response from /service/rest/v1/assets
type NexusAssetsResponse struct {
	Items             []NexusAsset `json:"items"`
	ContinuationToken string       `json:"continuationToken"`
}

// StoredAsset is the serialized asset record stored in BoltDB
type StoredAsset struct {
	ID           string      `json:"id"`
	Path         string      `json:"path"`
	DownloadURL  string      `json:"downloadUrl"`
	Repository   string      `json:"repository"`
	Format       string      `json:"format"`
	Sha1         string      `json:"sha1"`
	Md5          string      `json:"md5"`
	Status       AssetStatus `json:"status"`
	ErrorMessage string      `json:"errorMessage,omitempty"`
}

// StatusReport holds counts for each status
type StatusReport struct {
	Total   int `json:"total"`
	Pending int `json:"pending"`
	Done    int `json:"done"`
	Failed  int `json:"failed"`
}
