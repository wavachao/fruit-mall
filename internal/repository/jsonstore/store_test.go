package jsonstore

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"fruitmall/internal/domain"
	"fruitmall/internal/repository"
)

func buildFullStoreData() repository.StoreData {
	now := time.Date(2026, 4, 10, 12, 30, 0, 0, time.UTC)
	return repository.StoreData{
		Categories: []domain.Category{
			{ID: "fruit", Name: "时令水果", Image: "orange", SelfOperated: true, SortOrder: 1},
			{ID: "gift", Name: "礼品礼盒", Image: "gift", SelfOperated: true, SortOrder: 2},
		},
		Products: []domain.Product{
			{
				ID:            "strawberry",
				Category:      "fruit",
				Name:          "红颜草莓",
				Origin:        "辽宁丹东",
				Tag:           "热卖",
				Image:         "strawberry",
				Images:        []string{"img-1.jpg", "img-2.jpg"},
				Description:   "鲜甜多汁",
				Price:         3990,
				OriginalPrice: 4990,
				Sold:          12,
				RatingAvg:     4.9,
				ReviewCount:   3,
				OnSale:        true,
				SelfOperated:  true,
				Featured:      true,
				Views:         99,
				SortOrder:     1,
				SKUs: []domain.SKU{
					{
						ID:            "strawberry-1",
						Label:         "500g",
						Price:         3990,
						OriginalPrice: 4990,
						CostPrice:     2600,
						SafetyDays:    15,
						CostPriceSet:  true,
						SafetyDaysSet: true,
						Initial:       50,
						Stock:         45,
					},
				},
			},
		},
		Campaigns: []domain.Campaign{
			{
				ID:            "flash-1",
				Kind:          "flash",
				ProductID:     "strawberry",
				SKUID:         "strawberry-1",
				Title:         "草莓秒杀",
				Badge:         "直降",
				Price:         2990,
				OriginalPrice: 3990,
				TargetSize:    2,
				Active:        true,
				EndsAt:        "2026-12-31 23:59",
			},
		},
		Rewards: []domain.Reward{
			{
				Coupon: domain.Coupon{ID: "welcome", Title: "新人券", Amount: 500, Minimum: 5900, Used: false},
				Points: 10,
			},
		},
		Groups: []domain.GroupSession{
			{
				ID:          "grp-1",
				CampaignID:  "flash-1",
				ProductID:   "strawberry",
				SKUID:       "strawberry-1",
				ProductName: "红颜草莓",
				Image:       "strawberry",
				Price:       2990,
				LeaderName:  "果友A",
				TargetSize:  2,
				Members:     []string{"果友A"},
				MemberIDs:   []string{"u-1"},
				Status:      "open",
				CreatedAt:   now,
			},
		},
		Store: domain.StoreProfile{
			Name:        "鲜果集",
			BossName:    "王掌柜",
			BossTitle:   "主理人",
			Contact:     "王掌柜",
			Phone:       "13800001111",
			WeChat:      "fruit_boss",
			Address:     "深圳市南山区",
			Latitude:    "22.54",
			Longitude:   "113.93",
			Notice:      "满99包邮",
			Hours:       "08:00-22:00",
			Description: "严选鲜果",
			Views:       100,
			Likes:       20,
			Customized:  true,
		},
		Merchants: []domain.MerchantAccount{
			{
				ID:           "merchant-owner",
				Username:     "boss",
				Name:         "王掌柜",
				Role:         "owner",
				PasswordHash: "pbkdf2$hash",
				BoundUserID:  "u-1",
				Active:       true,
				CreatedAt:    now,
			},
		},
		MerchantSessions: map[string]domain.MerchantSession{
			"ms-1": {MerchantID: "merchant-owner", Expires: now.Add(24 * time.Hour)},
		},
		Users: map[string]*domain.User{
			"u-1": {
				ID:       "u-1",
				Name:     "张三",
				Phone:    "13800138000",
				Avatar:   "avatar.png",
				AuthType: "phone",
				Cart:     []domain.CartEntry{{SKU: "strawberry-1", Qty: 2}},
				Addresses: []domain.Address{
					{ID: "addr-1", Name: "张三", Phone: "13800138000", Region: "广东省 深圳市 南山区", Detail: "科技园1号", Default: true},
				},
				Favorites: []string{"strawberry"},
				History:   []string{"strawberry"},
				Follow:    true,
				Points:    120,
				CheckIn:   "2026-04-10",
				Coupons:   []domain.Coupon{{ID: "c-1", Title: "满59减5", Amount: 500, Minimum: 5900, Used: false}},
				Pass: &domain.Pass{
					OrderID:   "ord-pass-1",
					Balance:   2500,
					ExpiresAt: now.AddDate(1, 0, 0),
					Records:   []string{"特权卡已开通", "订单抵扣 ¥5.00"},
				},
				Prizes: []domain.Prize{{Title: "10 积分", Day: "2026-04-10", Date: now, Slot: 1}},
			},
			"u-nil": nil,
		},
		Credentials: map[string]string{
			"u-1": "pbkdf2$userhash",
		},
		PhoneUsers: map[string]string{
			"13800138000": "u-1",
		},
		Sessions: map[string]domain.Session{
			"sess-1": {UserID: "u-1", Expires: now.Add(24 * time.Hour)},
		},
		Stock: map[string]int{
			"strawberry-1": 45,
		},
		Orders: map[string]*domain.Order{
			"ord-1": {
				ID:         "ord-1",
				UserID:     "u-1",
				RequestID:  "req-1",
				Status:     domain.OrderPaid,
				Kind:       "goods",
				CampaignID: "flash-1",
				Items: []domain.OrderLine{
					{
						CartEntry: domain.CartEntry{SKU: "strawberry-1", Qty: 1},
						ProductID: "strawberry",
						Category:  "fruit",
						Name:      "红颜草莓",
						Label:     "500g",
						Image:     "strawberry",
						Price:     2990,
						CostPrice: 2600,
					},
				},
				Address:   domain.Address{ID: "addr-1", Name: "张三", Phone: "13800138000", Region: "广东省 深圳市", Detail: "科技园1号", Default: true},
				Note:      "尽快发货",
				Subtotal:  2990,
				Freight:   800,
				CouponID:  "c-1",
				Discount:  500,
				PassUsed:  500,
				Total:     2790,
				Tracking:  "SF12345",
				CreatedAt: now,
			},
			"ord-nil": nil,
		},
		Inquiries: []domain.Inquiry{
			{ID: "inq-1", UserID: "u-1", Type: "wholesale", Product: "strawberry", Name: "张三", Phone: "13800138000", Message: "团购询价", Resolved: false, Created: now},
		},
		Reviews: []domain.Review{
			{
				ID:           "rev-1",
				ProductID:    "strawberry",
				ProductName:  "红颜草莓",
				ProductImage: "strawberry",
				SKUID:        "strawberry-1",
				SKULabel:     "500g",
				OrderID:      "ord-1",
				UserID:       "u-1",
				AuthorName:   "张三",
				Rating:       5,
				Freshness:    5,
				Taste:        5,
				Packaging:    5,
				Tags:         []string{"新鲜多汁", "包装严实"},
				Content:      "非常好吃",
				Images:       []string{"rev-1.jpg"},
				HelpfulUsers: []string{"u-2"},
				HelpfulCount: 1,
				Featured:     true,
				Status:       domain.ReviewStatusVisible,
				Append: &domain.ReviewAppend{
					Content:   "回购依然很赞",
					Images:    []string{"append-1.jpg"},
					CreatedAt: now.Add(48 * time.Hour),
					DaysAfter: 2,
				},
				Reply: &domain.ReviewReply{
					Content:      "感谢支持！",
					MerchantID:   "merchant-owner",
					MerchantName: "王掌柜",
					RepliedAt:    now.Add(24 * time.Hour),
				},
				PurchasedAt: now,
				CreatedAt:   now.Add(time.Hour),
			},
		},
		MonthlyNetProfit: map[string]int{
			"2026-04": 188000,
		},
	}
}

func TestStoreDataCloneDeepIsolation(t *testing.T) {
	orig := buildFullStoreData()
	origJSON, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("marshal original: %v", err)
	}

	cloned := orig.Clone()
	if !cloned.Store.Customized {
		t.Fatal("expected Store.Customized to be preserved on clone")
	}

	preMutateJSON, err := json.Marshal(cloned)
	if err != nil {
		t.Fatalf("marshal clone: %v", err)
	}
	if !bytes.Equal(origJSON, preMutateJSON) {
		t.Fatalf("pre-mutation clone JSON differs from original:\norig:  %s\nclone: %s", origJSON, preMutateJSON)
	}

	// Mutate EVERY slice, nested slice, map, and pointer in the clone.
	cloned.Categories[0].Name = "MUTATED"
	cloned.Products[0].Name = "MUTATED"
	cloned.Products[0].Images[0] = "MUTATED"
	cloned.Products[0].SKUs[0].Label = "MUTATED"
	cloned.Products[0].SKUs[0].CostPriceSet = false
	cloned.Campaigns[0].Title = "MUTATED"
	cloned.Rewards[0].Title = "MUTATED"
	cloned.Groups[0].Members[0] = "MUTATED"
	cloned.Groups[0].MemberIDs[0] = "MUTATED"
	cloned.Store.Name = "MUTATED"
	cloned.Store.Customized = false
	cloned.Merchants[0].Name = "MUTATED"
	cloned.MerchantSessions["ms-1"] = domain.MerchantSession{MerchantID: "MUTATED"}
	cloned.MerchantSessions["ms-new"] = domain.MerchantSession{MerchantID: "NEW"}

	u := cloned.Users["u-1"]
	u.Name = "MUTATED"
	u.Cart[0].Qty = 999
	u.Addresses[0].Detail = "MUTATED"
	u.Favorites[0] = "MUTATED"
	u.History[0] = "MUTATED"
	u.Coupons[0].Used = true
	u.Pass.Balance = 0
	u.Pass.Records[0] = "MUTATED"
	u.Prizes[0].Title = "MUTATED"
	cloned.Users["u-new"] = &domain.User{ID: "u-new"}

	cloned.Credentials["u-1"] = "MUTATED"
	cloned.PhoneUsers["13800138000"] = "MUTATED"
	cloned.Sessions["sess-1"] = domain.Session{UserID: "MUTATED"}
	cloned.Stock["strawberry-1"] = 999
	cloned.Orders["ord-1"].Status = "MUTATED"
	cloned.Orders["ord-1"].Items[0].Name = "MUTATED"
	cloned.Orders["ord-new"] = &domain.Order{ID: "ord-new"}
	cloned.Inquiries[0].Message = "MUTATED"
	cloned.Reviews[0].Content = "MUTATED"
	cloned.Reviews[0].Tags[0] = "MUTATED"
	cloned.Reviews[0].Images[0] = "MUTATED"
	cloned.Reviews[0].HelpfulUsers[0] = "MUTATED"
	cloned.Reviews[0].Append.Content = "MUTATED"
	cloned.Reviews[0].Append.Images[0] = "MUTATED"
	cloned.Reviews[0].Reply.Content = "MUTATED"
	cloned.MonthlyNetProfit["2026-04"] = 999

	afterJSON, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("marshal original after mutations: %v", err)
	}
	if !bytes.Equal(origJSON, afterJSON) {
		t.Fatalf("mutating clone leaked into original!\nbefore: %s\nafter:  %s", origJSON, afterJSON)
	}
	if !orig.Store.Customized || !orig.Products[0].SKUs[0].CostPriceSet {
		t.Fatal("mutating clone leaked into non-JSON fields of original")
	}

	// Nil receiver safety
	var nilData *repository.StoreData
	empty := nilData.Clone()
	if empty.Users == nil || empty.Orders == nil || empty.Stock == nil || empty.Sessions == nil ||
		empty.MerchantSessions == nil || empty.Credentials == nil || empty.PhoneUsers == nil || empty.MonthlyNetProfit == nil {
		t.Fatal("nil StoreData.Clone() must initialize all maps")
	}
}

func TestJSONStoreGroupCommitConcurrency(t *testing.T) {
	path := filepath.Join(t.TempDir(), "conc.json")
	s, err := OpenWithOptions(path, OpenOptions{Demo: true})
	if err != nil {
		t.Fatalf("open store: %v", err)
	}

	const writers = 100
	const readers = 100
	start := make(chan struct{})
	var wg sync.WaitGroup
	var errCount atomic.Int64

	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			<-start
			uid := fmt.Sprintf("u-%03d", id)
			oid := fmt.Sprintf("o-%03d", id)
			res, err := s.Run(true, func(d *repository.StoreData) (any, error) {
				d.Stock["conc-sku"]++
				d.Users[uid] = &domain.User{ID: uid, Name: uid}
				d.Orders[oid] = &domain.Order{ID: oid, UserID: uid, Status: domain.OrderPaid}
				return d.Stock["conc-sku"], nil
			})
			if err != nil || res.(int) <= 0 {
				errCount.Add(1)
			}
		}(i)
	}

	for i := 0; i < readers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < 10; j++ {
				_, err := s.Run(false, func(d *repository.StoreData) (any, error) {
					cnt := d.Stock["conc-sku"]
					if cnt < 0 || cnt > writers {
						return nil, fmt.Errorf("out-of-range stock %d", cnt)
					}
					if len(d.Users) != cnt || len(d.Orders) != cnt {
						return nil, fmt.Errorf("inconsistent snapshot: stock=%d users=%d orders=%d", cnt, len(d.Users), len(d.Orders))
					}
					return cnt, nil
				})
				if err != nil {
					errCount.Add(1)
				}
			}
		}()
	}

	close(start)
	wg.Wait()

	if errCount.Load() != 0 {
		t.Fatalf("observed %d errors during concurrent group commit", errCount.Load())
	}

	// Verify in-memory and persisted state after reopen
	reopened, err := OpenWithOptions(path, OpenOptions{Demo: true})
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	for name, st := range map[string]*JSONStore{"memory": s, "disk": reopened} {
		_, err := st.Run(false, func(d *repository.StoreData) (any, error) {
			if d.Stock["conc-sku"] != writers {
				t.Errorf("%s: stock=%d, want %d", name, d.Stock["conc-sku"], writers)
			}
			if len(d.Users) != writers {
				t.Errorf("%s: users=%d, want %d", name, len(d.Users), writers)
			}
			if len(d.Orders) != writers {
				t.Errorf("%s: orders=%d, want %d", name, len(d.Orders), writers)
			}
			return nil, nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestJSONStorePartialBatchFailureIsolation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "partial.json")
	s, err := OpenWithOptions(path, OpenOptions{Demo: true})
	if err != nil {
		t.Fatalf("open store: %v", err)
	}

	errBoom := errors.New("intentional domain error")
	const pairs = 30
	const panickers = 2
	start := make(chan struct{})
	var wg sync.WaitGroup
	var okCnt, failCnt, panicCnt atomic.Int64

	for i := 0; i < pairs*2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			_, err := s.Run(true, func(d *repository.StoreData) (any, error) {
				if idx%2 == 0 {
					d.Stock["ok-count"]++
					return "ok", nil
				}
				d.Stock["ok-count"] += 1000
				d.Stock["poison"] = 1
				return nil, errBoom
			})
			if idx%2 == 0 {
				if err != nil {
					t.Errorf("even tx %d unexpected err: %v", idx, err)
					return
				}
				okCnt.Add(1)
			} else {
				if !errors.Is(err, errBoom) {
					t.Errorf("odd tx %d expected errBoom, got %v", idx, err)
					return
				}
				failCnt.Add(1)
			}
		}(i)
	}

	for i := 0; i < panickers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() {
				if r := recover(); r == "tx-panic" {
					panicCnt.Add(1)
				} else if r != nil {
					t.Errorf("unexpected panic value: %v", r)
				}
			}()
			<-start
			_, _ = s.Run(true, func(d *repository.StoreData) (any, error) {
				d.Stock["panic-poison"] = 1
				panic("tx-panic")
			})
		}()
	}

	close(start)
	wg.Wait()

	if okCnt.Load() != pairs || failCnt.Load() != pairs || panicCnt.Load() != panickers {
		t.Fatalf("counts mismatch: ok=%d fail=%d panic=%d", okCnt.Load(), failCnt.Load(), panicCnt.Load())
	}

	reopened, err := OpenWithOptions(path, OpenOptions{Demo: true})
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	for name, st := range map[string]*JSONStore{"memory": s, "disk": reopened} {
		_, _ = st.Run(false, func(d *repository.StoreData) (any, error) {
			if d.Stock["ok-count"] != pairs {
				t.Errorf("%s: ok-count=%d, want %d", name, d.Stock["ok-count"], pairs)
			}
			if d.Stock["poison"] != 0 {
				t.Errorf("%s: poison=%d, want 0", name, d.Stock["poison"])
			}
			if d.Stock["panic-poison"] != 0 {
				t.Errorf("%s: panic-poison=%d, want 0", name, d.Stock["panic-poison"])
			}
			return nil, nil
		})
	}
}

func TestJSONStoreSaveFailureAtomicRollback(t *testing.T) {
	dir := t.TempDir()
	goodPath := filepath.Join(dir, "mall.json")
	s, err := OpenWithOptions(goodPath, OpenOptions{Demo: true})
	if err != nil {
		t.Fatalf("open store: %v", err)
	}

	// Commit baseline state
	if _, err := s.Run(true, func(d *repository.StoreData) (any, error) {
		d.Stock["marker"] = 1
		return nil, nil
	}); err != nil {
		t.Fatalf("baseline write: %v", err)
	}

	// Point path under an existing regular file so save() fails reliably on all OSes (Windows & Linux)
	blocker := filepath.Join(dir, "not-a-dir")
	if err := os.WriteFile(blocker, []byte("block"), 0600); err != nil {
		t.Fatalf("write blocker: %v", err)
	}
	s.path = filepath.Join(blocker, "mall.json")

	errDomain := errors.New("domain validation failed")
	start := make(chan struct{})
	var wg sync.WaitGroup
	var saveErrCount, domainErrCount atomic.Int64

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			_, err := s.Run(true, func(d *repository.StoreData) (any, error) {
				if idx%2 == 1 {
					return nil, errDomain
				}
				d.Stock["marker"] += 100
				return "would-commit", nil
			})
			if idx%2 == 1 {
				if errors.Is(err, errDomain) {
					domainErrCount.Add(1)
				} else {
					t.Errorf("tx %d expected errDomain, got %v", idx, err)
				}
			} else {
				if err != nil && !errors.Is(err, errDomain) {
					saveErrCount.Add(1)
				} else {
					t.Errorf("tx %d expected save error, got %v", idx, err)
				}
			}
		}(i)
	}
	close(start)
	wg.Wait()

	if saveErrCount.Load() != 5 || domainErrCount.Load() != 5 {
		t.Fatalf("unexpected error counts: saveErr=%d domainErr=%d", saveErrCount.Load(), domainErrCount.Load())
	}

	// Verify in-memory snapshot was NOT mutated/swapped
	_, _ = s.Run(false, func(d *repository.StoreData) (any, error) {
		if d.Stock["marker"] != 1 {
			t.Fatalf("in-memory state corrupted after failed save: marker=%d, want 1", d.Stock["marker"])
		}
		return nil, nil
	})

	// Restore valid path and verify store recovers cleanly
	s.path = goodPath
	if _, err := s.Run(true, func(d *repository.StoreData) (any, error) {
		d.Stock["marker"] = 2
		return nil, nil
	}); err != nil {
		t.Fatalf("recovery write failed: %v", err)
	}
	_, _ = s.Run(false, func(d *repository.StoreData) (any, error) {
		if d.Stock["marker"] != 2 {
			t.Fatalf("marker=%d, want 2", d.Stock["marker"])
		}
		return nil, nil
	})
}

func BenchmarkStoreDataClone(b *testing.B) {
	data := buildFullStoreData()
	for i := 0; i < 100; i++ {
		uid := fmt.Sprintf("bench-u-%03d", i)
		oid := fmt.Sprintf("bench-o-%03d", i)
		data.Users[uid] = &domain.User{
			ID:        uid,
			Name:      "压测用户",
			Phone:     fmt.Sprintf("138%08d", i),
			Cart:      []domain.CartEntry{{SKU: "strawberry-1", Qty: 1}},
			Addresses: []domain.Address{{ID: "a1", Name: "收货人", Phone: "13800000000", Region: "深圳", Detail: "1号", Default: true}},
		}
		data.Orders[oid] = &domain.Order{
			ID:     oid,
			UserID: uid,
			Status: domain.OrderPaid,
			Items:  []domain.OrderLine{{CartEntry: domain.CartEntry{SKU: "strawberry-1", Qty: 1}, Price: 3990}},
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = data.Clone()
	}
}
