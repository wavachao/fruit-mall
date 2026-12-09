package jsonstore

import (
	"fruitmall/internal/domain"
	"fruitmall/internal/repository"
)

// NewBossMerchant creates an initial owner merchant account with explicit credentials.
func NewBossMerchant(username, password string) domain.MerchantAccount {
	return repository.NewBossMerchant(username, password)
}

// DefaultBossMerchant creates the preset owner merchant account for local demo mode only.
func DefaultBossMerchant() domain.MerchantAccount {
	return repository.DefaultBossMerchant()
}

func DefaultCategories() []domain.Category {
	return repository.DefaultCategories()
}

func DefaultCatalog() []domain.Product {
	return repository.DefaultCatalog()
}

func DefaultCampaigns() []domain.Campaign {
	return repository.DefaultCampaigns()
}

func DefaultRewards() []domain.Reward {
	return repository.DefaultRewards()
}

func DefaultStoreProfile() domain.StoreProfile {
	return repository.DefaultStoreProfile()
}
