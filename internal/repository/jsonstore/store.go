package jsonstore

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"fruitmall/internal/config"
	"fruitmall/internal/repository"
)

// OpenOptions configures initial store seeding behavior.
type OpenOptions struct {
	Demo     bool
	BossUser string
	BossPass string
}

// JSONStore implements repository.Store with copy-on-write atomic JSON persistence.
type JSONStore struct {
	mu   sync.Mutex
	path string
	data repository.StoreData
}

var _ repository.Store = (*JSONStore)(nil)

func Open(path string) (*JSONStore, error) {
	cfg := config.Load()
	return OpenWithOptions(path, OpenOptions{
		Demo:     cfg.Demo,
		BossUser: cfg.BossUser,
		BossPass: cfg.BossPass,
	})
}

func OpenWithOptions(path string, opts OpenOptions) (*JSONStore, error) {
	s := &JSONStore{path: path}
	raw, err := os.ReadFile(path)
	switch {
	case err == nil:
		if err = json.Unmarshal(raw, &s.data); err != nil {
			return nil, err
		}
	case !errors.Is(err, os.ErrNotExist):
		return nil, err
	}
	repository.EnsureMaps(&s.data)
	if len(s.data.Merchants) == 0 {
		bossUser := strings.ToLower(strings.TrimSpace(opts.BossUser))
		bossPass := strings.TrimSpace(opts.BossPass)
		if bossPass == "" && opts.Demo {
			bossPass = "Fruit2026!"
		}
		if bossPass != "" {
			if bossUser == "" {
				bossUser = "boss"
			}
			s.data.Merchants = append(s.data.Merchants, NewBossMerchant(bossUser, bossPass))
		}
	}
	if len(s.data.Categories) == 0 {
		s.data.Categories = DefaultCategories()
	}
	if len(s.data.Products) == 0 {
		s.data.Products = DefaultCatalog()
	}
	if len(s.data.Campaigns) == 0 {
		s.data.Campaigns = DefaultCampaigns()
	}
	if len(s.data.Rewards) == 0 {
		s.data.Rewards = DefaultRewards()
	}
	if s.data.Store.Name == "" {
		s.data.Store = DefaultStoreProfile()
	} else {
		s.data.Store.Customized = true
	}
	for i := range s.data.Products {
		s.data.Products[i] = repository.NormalizeProduct(s.data.Products[i])
		for _, sku := range s.data.Products[i].SKUs {
			if _, exists := s.data.Stock[sku.ID]; !exists {
				initial := sku.Stock
				if initial <= 0 && sku.Initial > 0 {
					initial = sku.Initial
				}
				s.data.Stock[sku.ID] = initial
			}
		}
	}
	return s, nil
}

func (s *JSONStore) UploadsDir() string {
	return filepath.Join(filepath.Dir(s.path), "uploads")
}

func (s *JSONStore) Run(write bool, fn func(*repository.StoreData) (any, error)) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !write {
		return fn(&s.data)
	}
	raw, err := json.Marshal(s.data)
	if err != nil {
		return nil, err
	}
	var next repository.StoreData
	if err := json.Unmarshal(raw, &next); err != nil {
		return nil, err
	}
	repository.EnsureMaps(&next)
	next.Store.Customized = s.data.Store.Customized
	result, err := fn(&next)
	if err != nil {
		return nil, err
	}
	if err := s.save(next); err != nil {
		return nil, err
	}
	s.data = next
	return result, nil
}

func (s *JSONStore) save(next repository.StoreData) error {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".mall-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	err = json.NewEncoder(file).Encode(next)
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(file.Name(), s.path)
}
