package jsonstore

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"fruitmall/internal/config"
	"fruitmall/internal/repository"
)

const maxWriteBatchSize = 64

// OpenOptions configures initial store seeding behavior.
type OpenOptions struct {
	Demo     bool
	BossUser string
	BossPass string
}

type writeReq struct {
	fn       func(*repository.StoreData) (any, error)
	res      any
	err      error
	panicVal any
	done     chan struct{}
}

// JSONStore implements repository.Store with immutable-snapshot concurrent reads
// and leader-follower group-committed atomic JSON persistence.
type JSONStore struct {
	dataMu sync.RWMutex
	data   *repository.StoreData

	queueMu sync.Mutex
	writing bool
	queue   []*writeReq

	path string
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
	initial := &repository.StoreData{}
	raw, err := os.ReadFile(path)
	switch {
	case err == nil:
		if err = json.Unmarshal(raw, initial); err != nil {
			return nil, err
		}
	case !errors.Is(err, os.ErrNotExist):
		return nil, err
	}
	repository.EnsureMaps(initial)
	if len(initial.Merchants) == 0 {
		bossUser := strings.ToLower(strings.TrimSpace(opts.BossUser))
		bossPass := strings.TrimSpace(opts.BossPass)
		if bossPass == "" && opts.Demo {
			bossPass = "Fruit2026!"
		}
		if bossPass != "" {
			if bossUser == "" {
				bossUser = "boss"
			}
			initial.Merchants = append(initial.Merchants, NewBossMerchant(bossUser, bossPass))
		}
	}
	if len(initial.Categories) == 0 {
		initial.Categories = DefaultCategories()
	}
	if len(initial.Products) == 0 {
		initial.Products = DefaultCatalog()
	}
	if len(initial.Campaigns) == 0 {
		initial.Campaigns = DefaultCampaigns()
	}
	if len(initial.Rewards) == 0 {
		initial.Rewards = DefaultRewards()
	}
	if initial.Store.Name == "" {
		initial.Store = DefaultStoreProfile()
	} else {
		initial.Store.Customized = true
	}
	for i := range initial.Products {
		initial.Products[i] = repository.NormalizeProduct(initial.Products[i])
		for _, sku := range initial.Products[i].SKUs {
			if _, exists := initial.Stock[sku.ID]; !exists {
				stock := sku.Stock
				if stock <= 0 && sku.Initial > 0 {
					stock = sku.Initial
				}
				initial.Stock[sku.ID] = stock
			}
		}
	}
	return &JSONStore{
		path: path,
		data: initial,
	}, nil
}

func (s *JSONStore) UploadsDir() string {
	return filepath.Join(filepath.Dir(s.path), "uploads")
}

func (s *JSONStore) Run(write bool, fn func(*repository.StoreData) (any, error)) (any, error) {
	if !write {
		s.dataMu.RLock()
		snap := s.data
		s.dataMu.RUnlock()
		return fn(snap)
	}

	req := &writeReq{
		fn:   fn,
		done: make(chan struct{}),
	}

	s.queueMu.Lock()
	s.queue = append(s.queue, req)
	if s.writing {
		s.queueMu.Unlock()
		<-req.done
		if req.panicVal != nil {
			panic(req.panicVal)
		}
		return req.res, req.err
	}
	s.writing = true
	s.queueMu.Unlock()

	s.drainWriteQueue()
	if req.panicVal != nil {
		panic(req.panicVal)
	}
	return req.res, req.err
}

func (s *JSONStore) drainWriteQueue() {
	var currentBatch []*writeReq
	defer func() {
		if r := recover(); r != nil {
			for _, req := range currentBatch {
				select {
				case <-req.done:
				default:
					req.panicVal = r
					close(req.done)
				}
			}
			s.queueMu.Lock()
			rem := s.queue
			s.queue = nil
			s.writing = false
			s.queueMu.Unlock()
			for _, req := range rem {
				req.panicVal = r
				close(req.done)
			}
			panic(r)
		}
	}()

	for {
		s.queueMu.Lock()
		if len(s.queue) == 0 {
			s.writing = false
			s.queueMu.Unlock()
			return
		}
		n := min(len(s.queue), maxWriteBatchSize)
		batch := make([]*writeReq, n)
		copy(batch, s.queue[:n])
		clear(s.queue[:n])
		s.queue = s.queue[n:]
		if len(s.queue) == 0 {
			s.queue = s.queue[:0]
		}
		s.queueMu.Unlock()

		currentBatch = batch
		s.commitBatch(batch)
		currentBatch = nil
	}
}

func (s *JSONStore) commitBatch(batch []*writeReq) {
	s.dataMu.RLock()
	committed := s.data
	s.dataMu.RUnlock()

	succeeded := make([]*writeReq, 0, len(batch))
	mutated := false

	for _, req := range batch {
		candidate := committed.Clone()
		res, err, panicVal := runWriteTx(req.fn, &candidate)
		if panicVal != nil {
			req.panicVal = panicVal
			continue
		}
		if err != nil {
			req.err = err
			continue
		}
		req.res = res
		succeeded = append(succeeded, req)
		committed = &candidate
		mutated = true
	}

	if mutated {
		if err := s.save(committed); err != nil {
			for _, req := range succeeded {
				req.res = nil
				req.err = err
			}
		} else {
			s.dataMu.Lock()
			s.data = committed
			s.dataMu.Unlock()
		}
	}

	for _, req := range batch {
		close(req.done)
	}
}

func runWriteTx(fn func(*repository.StoreData) (any, error), d *repository.StoreData) (res any, err error, panicVal any) {
	defer func() {
		if r := recover(); r != nil {
			panicVal = r
		}
	}()
	res, err = fn(d)
	return res, err, nil
}

func (s *JSONStore) save(next *repository.StoreData) error {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".mall-*")
	if err != nil {
		return err
	}
	tmpPath := file.Name()
	defer os.Remove(tmpPath)

	bw := bufio.NewWriterSize(file, 64*1024)
	err = json.NewEncoder(bw).Encode(next)
	if err == nil {
		err = bw.Flush()
	}
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmpPath, s.path)
}
