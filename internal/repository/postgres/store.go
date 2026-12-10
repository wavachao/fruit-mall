package postgres

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"fruitmall/internal/repository"
)

const (
	maxWriteBatchSize = 64

	defaultMaxConns        int32 = 20
	defaultMinConns        int32 = 2
	defaultMaxConnLifetime       = 30 * time.Minute
	defaultMaxConnIdleTime       = 5 * time.Minute
	defaultHealthCheck           = 30 * time.Second
	defaultPingTimeout           = 10 * time.Second
	defaultWriteTxTimeout        = 30 * time.Second
)

// OpenOptions configures PGStore connection pooling, initial seeding, and uploads directory.
type OpenOptions struct {
	Demo       bool
	BossUser   string
	BossPass   string
	PresetID   string
	StoreName  string
	UploadsDir string
	MaxConns   int32
	MinConns   int32
}

type writeReq struct {
	fn       func(*repository.StoreData) (any, error)
	res      any
	err      error
	panicVal any
	done     chan struct{}
}

// PGStore implements repository.Store backed by PostgreSQL with lock-free immutable
// snapshot reads and leader-follower group-committed minimal relational diffs.
type PGStore struct {
	pool     *pgxpool.Pool
	ownsPool bool

	closeOnce sync.Once

	dataMu   sync.RWMutex
	data     *repository.StoreData
	revision int64

	queueMu sync.Mutex
	writing bool
	queue   []*writeReq

	uploadsDir string
}

var (
	_ repository.Store = (*PGStore)(nil)
	_ io.Closer        = (*PGStore)(nil)
)

// Open parses dsn, configures a pgxpool connection pool, verifies connectivity,
// runs schema migrations, seeds missing defaults, and returns a ready PGStore.
func Open(ctx context.Context, dsn string, opts OpenOptions) (*PGStore, error) {
	if strings.TrimSpace(dsn) == "" {
		return nil, errors.New("postgres store: empty DSN")
	}
	poolCfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse postgres DSN: %w", err)
	}

	maxConns := opts.MaxConns
	if maxConns <= 0 {
		maxConns = defaultMaxConns
	}
	minConns := opts.MinConns
	if minConns < 0 {
		minConns = 0
	} else if minConns == 0 && opts.MaxConns == 0 {
		minConns = defaultMinConns
	}
	if minConns > maxConns {
		minConns = maxConns
	}

	poolCfg.MaxConns = maxConns
	poolCfg.MinConns = minConns
	poolCfg.MaxConnLifetime = defaultMaxConnLifetime
	poolCfg.MaxConnIdleTime = defaultMaxConnIdleTime
	poolCfg.HealthCheckPeriod = defaultHealthCheck

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("create postgres pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, defaultPingTimeout)
	err = pool.Ping(pingCtx)
	cancel()
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	store, err := OpenWithPool(ctx, pool, opts, true)
	if err != nil {
		pool.Close()
		return nil, err
	}
	return store, nil
}

// OpenWithPool initializes a PGStore on an existing pgxpool.Pool.
// When ownsPool is true, Close() will close the underlying pool.
func OpenWithPool(ctx context.Context, pool *pgxpool.Pool, opts OpenOptions, ownsPool bool) (*PGStore, error) {
	if pool == nil {
		return nil, errors.New("postgres store: nil pool")
	}

	if _, err := MigratePool(ctx, pool); err != nil {
		return nil, fmt.Errorf("migrate postgres schema: %w", err)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin init transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	if _, err := tx.Exec(ctx, `INSERT INTO store_meta (id, revision) VALUES (1, 0) ON CONFLICT (id) DO NOTHING`); err != nil {
		return nil, fmt.Errorf("ensure store_meta row: %w", err)
	}

	var rev int64
	if err := tx.QueryRow(ctx, `SELECT revision FROM store_meta WHERE id = 1 FOR UPDATE`).Scan(&rev); err != nil {
		return nil, fmt.Errorf("lock store_meta row: %w", err)
	}

	loaded, _, err := LoadAll(ctx, tx)
	if err != nil {
		return nil, fmt.Errorf("load initial store data: %w", err)
	}

	before := loaded.Clone()
	seeded := repository.SeedDefaults(loaded, repository.SeedOptions{
		Demo:      opts.Demo,
		BossUser:  opts.BossUser,
		BossPass:  opts.BossPass,
		PresetID:  opts.PresetID,
		StoreName: opts.StoreName,
	})
	if seeded {
		diff := repository.DiffStoreData(&before, loaded)
		if diff.HasChanges() {
			if err := ApplyDiff(ctx, tx, &diff); err != nil {
				return nil, fmt.Errorf("persist seeded defaults: %w", err)
			}
			if err := tx.QueryRow(ctx, `UPDATE store_meta SET revision = revision + 1, updated_at = NOW() WHERE id = 1 RETURNING revision`).Scan(&rev); err != nil {
				return nil, fmt.Errorf("increment store_meta revision after seeding: %w", err)
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit init transaction: %w", err)
	}

	uploadsDir := strings.TrimSpace(opts.UploadsDir)
	if uploadsDir == "" {
		uploadsDir = filepath.Join("data", "uploads")
	}

	return &PGStore{
		pool:       pool,
		ownsPool:   ownsPool,
		data:       loaded,
		revision:   rev,
		uploadsDir: uploadsDir,
	}, nil
}

// UploadsDir returns the local directory where uploaded media assets are stored.
func (s *PGStore) UploadsDir() string {
	return s.uploadsDir
}

// Close releases the underlying pgxpool.Pool if owned by this store.
func (s *PGStore) Close() error {
	s.closeOnce.Do(func() {
		if s.ownsPool && s.pool != nil {
			s.pool.Close()
		}
	})
	return nil
}

// Run executes fn against either a lock-free immutable snapshot (write=false)
// or a leader-follower group-committed PostgreSQL transaction (write=true).
func (s *PGStore) Run(write bool, fn func(*repository.StoreData) (any, error)) (any, error) {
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

func (s *PGStore) drainWriteQueue() {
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

func (s *PGStore) commitBatch(batch []*writeReq) {
	defer func() {
		for _, req := range batch {
			close(req.done)
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), defaultWriteTxTimeout)
	defer cancel()

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		failReqs(batch, fmt.Errorf("begin postgres write transaction: %w", err))
		return
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	var dbRev int64
	if err := tx.QueryRow(ctx, `SELECT revision FROM store_meta WHERE id = 1 FOR UPDATE`).Scan(&dbRev); err != nil {
		failReqs(batch, fmt.Errorf("lock store_meta row: %w", err))
		return
	}

	s.dataMu.RLock()
	localData := s.data
	localRev := s.revision
	s.dataMu.RUnlock()

	base := localData
	reloaded := false
	if dbRev != localRev {
		fresh, _, loadErr := LoadAll(ctx, tx)
		if loadErr != nil {
			failReqs(batch, fmt.Errorf("reload store data at revision %d: %w", dbRev, loadErr))
			return
		}
		base = fresh
		reloaded = true
	}

	committed := base
	succeeded := make([]*writeReq, 0, len(batch))
	mutated := false

	for _, req := range batch {
		candidate := committed.Clone()
		res, fnErr, panicVal := runWriteTx(req.fn, &candidate)
		if panicVal != nil {
			req.panicVal = panicVal
			continue
		}
		if fnErr != nil {
			req.err = fnErr
			continue
		}
		req.res = res
		succeeded = append(succeeded, req)
		committed = &candidate
		mutated = true
	}

	if mutated {
		diff := repository.DiffStoreData(base, committed)
		newRev := dbRev
		if diff.HasChanges() {
			if err := ApplyDiff(ctx, tx, &diff); err != nil {
				failReqs(succeeded, fmt.Errorf("apply postgres diff: %w", err))
				return
			}
			if err := tx.QueryRow(ctx, `UPDATE store_meta SET revision = revision + 1, updated_at = NOW() WHERE id = 1 RETURNING revision`).Scan(&newRev); err != nil {
				failReqs(succeeded, fmt.Errorf("increment store_meta revision: %w", err))
				return
			}
		}
		if err := tx.Commit(ctx); err != nil {
			failReqs(succeeded, fmt.Errorf("commit postgres transaction: %w", err))
			return
		}
		s.dataMu.Lock()
		s.data = committed
		s.revision = newRev
		s.dataMu.Unlock()
		return
	}

	if reloaded {
		s.dataMu.Lock()
		s.data = base
		s.revision = dbRev
		s.dataMu.Unlock()
	}
}

func failReqs(reqs []*writeReq, err error) {
	for _, req := range reqs {
		req.res = nil
		req.err = err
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
