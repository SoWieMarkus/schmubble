package repository

type EmbedAssetRepository struct{}

func NewEmbedAssetRepository() *EmbedAssetRepository {
	return &EmbedAssetRepository{}
}

// --- Implementation of AssetRepository interface ---
