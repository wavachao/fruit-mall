package postgres

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"fruitmall/internal/domain"
	"fruitmall/internal/repository"
)

func buildRichStoreFixture(now time.Time) repository.StoreData {
	d := repository.StoreData{
		Store: domain.StoreProfile{
			Name:        "鲜果集",
			BossName:    "王店长",
			BossTitle:   "主理人",
			Contact:     "王店长",
			Phone:       "13800000001",
			WeChat:      "fruitmall_wx",
			Address:     "长沙市岳麓区梅溪湖路 1 号",
			Latitude:    "28.2000",
			Longitude:   "112.9000",
			Notice:      "每日现摘",
			Hours:       "08:30-21:30",
			Description: "社区鲜果门店",
			Views:       100,
			Likes:       20,
			Customized:  true,
		},
		Categories: []domain.Category{
			{ID: "cat-1", Name: "时令水果", Image: "orange", SelfOperated: true, SortOrder: 1},
			{ID: "cat-2", Name: "干货特产", Image: "mushroom", SelfOperated: true, SortOrder: 2},
		},
		Products: []domain.Product{
			{
				ID: "prod-1", Category: "cat-1", Name: "红颜草莓", Origin: "辽宁丹东", Tag: "当季",
				Image: "strawberry", Images: []string{"s1.jpg", "s2.jpg"}, Description: "香甜多汁",
				SKUs: []domain.SKU{
					{ID: "sku-1", Label: "500g", Price: 3990, OriginalPrice: 4990, CostPrice: 2500, SafetyDays: 15, Stock: 40},
				},
				Price: 3990, OriginalPrice: 4990, Sold: 12, RatingAvg: 4.9, ReviewCount: 1,
				OnSale: true, SelfOperated: true, Featured: true, Views: 50, SortOrder: 1,
			},
			{
				ID: "prod-2", Category: "cat-2", Name: "干香菇", Origin: "福建古田", Tag: "精选",
				Image: "mushroom", Description: "菌香浓郁",
				SKUs: []domain.SKU{
					{ID: "sku-2", Label: "150g", Price: 2590, Stock: 20},
				},
				Price: 2590, OnSale: true, SelfOperated: true, SortOrder: 2,
			},
		},
		Stock: map[string]int{
			"sku-1": 40,
			"sku-2": 20,
		},
		Campaigns: []domain.Campaign{
			{ID: "camp-1", Kind: "flash", ProductID: "prod-1", SKUID: "sku-1", Title: "草莓秒杀", Badge: "直降", Price: 2990, OriginalPrice: 3990, Active: true, EndsAt: "2026-12-31 23:59"},
			{ID: "camp-2", Kind: "group", ProductID: "prod-2", SKUID: "sku-2", Title: "香菇拼团", Badge: "2人团", Price: 2190, OriginalPrice: 2590, TargetSize: 2, Active: true, EndsAt: "2026-12-31 23:59"},
		},
		Rewards: []domain.Reward{
			{Coupon: domain.Coupon{ID: "rew-1", Title: "新人券", Amount: 500, Minimum: 5900}, Points: 0},
			{Coupon: domain.Coupon{ID: "rew-2", Title: "积分券", Amount: 1000, Minimum: 9900}, Points: 30},
		},
		Groups: []domain.GroupSession{
			{
				ID: "grp-1", CampaignID: "camp-2", ProductID: "prod-2", SKUID: "sku-2",
				ProductName: "干香菇", Image: "mushroom", Price: 2190, LeaderName: "张三",
				TargetSize: 2, Members: []string{"张三"}, MemberIDs: []string{"user-1"}, Status: "open", CreatedAt: now,
			},
			{
				ID: "grp-2", CampaignID: "camp-2", ProductID: "prod-2", SKUID: "sku-2",
				ProductName: "干香菇", Image: "mushroom", Price: 2190, LeaderName: "李四",
				TargetSize: 2, Members: []string{"李四"}, MemberIDs: []string{"user-2"}, Status: "open", CreatedAt: now,
			},
		},
		Merchants: []domain.MerchantAccount{
			{ID: "m-1", Username: "boss", Name: "店主", Role: "owner", PasswordHash: "hash-boss", BoundUserID: "user-1", Active: true, CreatedAt: now},
			{ID: "m-2", Username: "staff1", Name: "店员", Role: "staff", PasswordHash: "hash-staff", Active: true, CreatedAt: now},
		},
		MerchantSessions: map[string]domain.MerchantSession{
			"msess-1": {MerchantID: "m-1", Expires: now.Add(24 * time.Hour)},
			"msess-2": {MerchantID: "m-2", Expires: now.Add(24 * time.Hour)},
		},
		Users: map[string]*domain.User{
			"user-1": {
				ID: "user-1", Name: "张三", Phone: "13900001111", Avatar: "a1.png", AuthType: "wechat",
				Cart:      []domain.CartEntry{{SKU: "sku-1", Qty: 2}},
				Addresses: []domain.Address{{ID: "addr-1", Name: "张三", Phone: "13900001111", Region: "湖南省长沙市", Detail: "1号楼", Default: true}},
				Favorites: []string{"prod-1"},
				History:   []string{"prod-1"},
				Follow:    true,
				Points:    100,
				CheckIn:   "2026-04-10",
				Coupons:   []domain.Coupon{{ID: "rew-1", Title: "新人券", Amount: 500, Minimum: 5900}},
				Pass:      &domain.Pass{OrderID: "ord-pass", Balance: 2500, ExpiresAt: now.Add(365 * 24 * time.Hour), Records: []string{"开通"}},
				Prizes:    []domain.Prize{{Title: "积分+10", Day: "2026-04-10", Date: now, Slot: 2}},
			},
			"user-2": {
				ID: "user-2", Name: "李四", Phone: "13900002222", AuthType: "phone",
				Points: 50,
				Pass:   nil,
			},
			"user-3": {
				ID: "user-3", Name: "王五", Phone: "13900003333", AuthType: "phone",
				Points: 10,
			},
		},
		Credentials: map[string]string{
			"user-2": "pw-hash-2",
			"user-3": "pw-hash-3",
		},
		PhoneUsers: map[string]string{
			"13900001111": "user-1",
			"13900002222": "user-2",
			"13900003333": "user-3",
		},
		Sessions: map[string]domain.Session{
			"csess-1": {UserID: "user-1", Expires: now.Add(24 * time.Hour)},
			"csess-2": {UserID: "user-2", Expires: now.Add(24 * time.Hour)},
		},
		Orders: map[string]*domain.Order{
			"ord-1": {
				ID: "ord-1", UserID: "user-1", RequestID: "req-1", Status: domain.OrderCompleted, Kind: "normal",
				Items:    []domain.OrderLine{{CartEntry: domain.CartEntry{SKU: "sku-1", Qty: 1}, ProductID: "prod-1", Category: "cat-1", Name: "红颜草莓", Label: "500g", Price: 3990, CostPrice: 2500}},
				Address:  domain.Address{ID: "addr-1", Name: "张三", Phone: "13900001111", Region: "湖南省长沙市", Detail: "1号楼", Default: true},
				Subtotal: 3990, Freight: 800, Total: 4790, CreatedAt: now,
			},
			"ord-2": {
				ID: "ord-2", UserID: "user-2", RequestID: "req-2", Status: domain.OrderPaid, Kind: "normal",
				Subtotal: 2590, Freight: 800, Total: 3390, CreatedAt: now,
			},
		},
		Inquiries: []domain.Inquiry{
			{ID: "inq-1", UserID: "user-1", Type: "wholesale", Product: "红颜草莓", Name: "张三", Phone: "13900001111", Message: "团购询价", Created: now},
			{ID: "inq-2", UserID: "user-2", Type: "gift", Name: "李四", Phone: "13900002222", Message: "礼盒定制", Created: now},
		},
		Reviews: []domain.Review{
			{
				ID: "rev-1", ProductID: "prod-1", ProductName: "红颜草莓", SKUID: "sku-1", SKULabel: "500g",
				OrderID: "ord-1", UserID: "user-1", AuthorName: "张三", Rating: 5, Freshness: 5, Taste: 5, Packaging: 5,
				Tags: []string{"新鲜", "甜"}, Content: "非常好吃", Images: []string{"r1.jpg"},
				HelpfulUsers: []string{"user-2"}, HelpfulCount: 1, Featured: true, Status: domain.ReviewStatusVisible,
				Append:      &domain.ReviewAppend{Content: "第二天依然新鲜", Images: []string{"r2.jpg"}, CreatedAt: now.Add(24 * time.Hour), DaysAfter: 1},
				Reply:       &domain.ReviewReply{Content: "感谢认可", MerchantID: "m-1", MerchantName: "店主", RepliedAt: now.Add(2 * time.Hour)},
				PurchasedAt: now, CreatedAt: now,
			},
			{
				ID: "rev-2", ProductID: "prod-2", ProductName: "干香菇", SKUID: "sku-2", SKULabel: "150g",
				OrderID: "ord-2", UserID: "user-2", AuthorName: "李四", Rating: 4, Content: "不错",
				Status: domain.ReviewStatusVisible, PurchasedAt: now, CreatedAt: now,
			},
		},
		MonthlyNetProfit: map[string]int{
			"2026-03": 98000,
			"2026-04": 125000,
		},
	}
	repository.EnsureMaps(&d)
	return d
}

func TestBuildDiffBatchEmpty(t *testing.T) {
	batch, count, err := BuildDiffBatch(nil)
	if err != nil {
		t.Fatalf("BuildDiffBatch(nil) error = %v", err)
	}
	if count != 0 || batch.Len() != 0 {
		t.Fatalf("BuildDiffBatch(nil) count=%d len=%d, want 0/0", count, batch.Len())
	}

	empty := repository.StoreDiff{}
	batch, count, err = BuildDiffBatch(&empty)
	if err != nil {
		t.Fatalf("BuildDiffBatch(empty) error = %v", err)
	}
	if count != 0 || batch.Len() != 0 {
		t.Fatalf("BuildDiffBatch(empty) count=%d len=%d, want 0/0", count, batch.Len())
	}
}

func TestBuildDiffBatchSingleUserUpdate(t *testing.T) {
	now := time.Date(2026, 4, 10, 12, 0, 0, 0, time.UTC)
	before := buildRichStoreFixture(now)
	after := before.Clone()
	after.Users["user-1"].Points += 15

	diff := repository.DiffStoreData(&before, &after)
	batch, count, err := BuildDiffBatch(&diff)
	if err != nil {
		t.Fatalf("BuildDiffBatch error = %v", err)
	}
	if count != 1 || batch.Len() != 1 {
		t.Fatalf("count=%d batch.Len()=%d, want 1/1", count, batch.Len())
	}

	sql := batch.QueuedQueries[0].SQL
	if !strings.Contains(sql, "INSERT INTO users") {
		t.Fatalf("expected single statement to upsert users, got:\n%s", sql)
	}
	if strings.Contains(sql, "UPDATE users SET phone") {
		t.Fatalf("single user update must not emit multi-user phone prelude")
	}
}

func TestBuildDiffBatchAllEntities(t *testing.T) {
	now := time.Date(2026, 4, 10, 12, 0, 0, 0, time.UTC)
	before := buildRichStoreFixture(now)
	after := before.Clone()

	// 1. StoreProfile update
	after.Store.Views++

	// 2. Categories: delete cat-2, update cat-1, insert cat-3
	after.Categories = []domain.Category{
		{ID: "cat-1", Name: "精品鲜果", Image: "orange", SelfOperated: true, SortOrder: 1},
		{ID: "cat-3", Name: "鲜花绿植", Image: "", SelfOperated: false, SortOrder: 3},
	}

	// 3. Products: delete prod-2, update prod-1, insert prod-3
	after.Products = []domain.Product{
		after.Products[0],
		{ID: "prod-3", Category: "cat-1", Name: "赣南脐橙", Price: 2390, OnSale: true, SortOrder: 3},
	}
	after.Products[0].Views += 5

	// 4. Stock: delete sku-2, update sku-1, insert sku-3
	delete(after.Stock, "sku-2")
	after.Stock["sku-1"] = 35
	after.Stock["sku-3"] = 50

	// 5. Campaigns: delete camp-2, update camp-1
	after.Campaigns = []domain.Campaign{after.Campaigns[0]}
	after.Campaigns[0].Badge = "限时特惠"

	// 6. Rewards: delete rew-2, update rew-1
	after.Rewards = []domain.Reward{after.Rewards[0]}
	after.Rewards[0].Amount = 600

	// 7. Groups: delete grp-2, update grp-1
	after.Groups = []domain.GroupSession{after.Groups[0]}
	after.Groups[0].Status = "completed"

	// 8. Merchants: delete m-2, update m-1, insert m-3 reusing username "staff1"
	after.Merchants = []domain.MerchantAccount{
		after.Merchants[0],
		{ID: "m-3", Username: "staff1", Name: "新店员", Role: "staff", PasswordHash: "hash-new", Active: true, CreatedAt: now},
	}
	after.Merchants[0].Name = "主理人王老板"

	// 9. MerchantSessions: delete msess-2, insert msess-3
	delete(after.MerchantSessions, "msess-2")
	after.MerchantSessions["msess-3"] = domain.MerchantSession{MerchantID: "m-3", Expires: now.Add(48 * time.Hour)}

	// 10. Users: delete user-3, swap phones between user-1 and user-2 (tests prelude!)
	delete(after.Users, "user-3")
	delete(after.Credentials, "user-3")
	after.Users["user-1"].Phone = "13900002222"
	after.Users["user-2"].Phone = "13900001111"

	// 11. CustomerSessions: delete csess-2, insert csess-3
	delete(after.Sessions, "csess-2")
	after.Sessions["csess-3"] = domain.Session{UserID: "user-1", Expires: now.Add(48 * time.Hour)}

	// 12. Orders: delete ord-2, update ord-1
	delete(after.Orders, "ord-2")
	after.Orders["ord-1"].Note = "放门口"

	// 13. Inquiries: delete inq-2, update inq-1
	after.Inquiries = []domain.Inquiry{after.Inquiries[0]}
	after.Inquiries[0].Resolved = true

	// 14. Reviews: delete rev-2, update rev-1 (clear Reply to test nil JSONB)
	after.Reviews = []domain.Review{after.Reviews[0]}
	after.Reviews[0].Reply = nil

	// 15. MonthlyNetProfit: delete 2026-03, update 2026-04, insert 2026-05
	delete(after.MonthlyNetProfit, "2026-03")
	after.MonthlyNetProfit["2026-04"] = 130000
	after.MonthlyNetProfit["2026-05"] = 140000

	diff := repository.DiffStoreData(&before, &after)
	batch, count, err := BuildDiffBatch(&diff)
	if err != nil {
		t.Fatalf("BuildDiffBatch error = %v", err)
	}

	// Expected statement count:
	// 1 store_profile
	// + 1 del + 2 ups categories = 3
	// + 1 del + 2 ups products = 3
	// + 1 del + 2 ups sku_stock = 3
	// + 1 del + 1 ups campaigns = 2
	// + 1 del + 1 ups rewards = 2
	// + 1 del + 1 ups group_sessions = 2
	// + 1 del + 2 ups merchants = 3
	// + 1 del + 1 ups merchant_sessions = 2
	// + 1 del + 1 phone-prelude + 2 ups users = 4
	// + 1 del + 1 ups customer_sessions = 2
	// + 1 del + 1 ups orders = 2
	// + 1 del + 1 ups inquiries = 2
	// + 1 del + 1 ups reviews = 2
	// + 1 del + 2 ups monthly_net_profit = 3
	// Total = 1 + 3 + 3 + 3 + 2 + 2 + 2 + 3 + 2 + 4 + 2 + 2 + 2 + 2 + 3 = 36
	const wantCount = 36
	if count != wantCount || batch.Len() != wantCount {
		t.Fatalf("stmtCount=%d batch.Len()=%d, want %d", count, batch.Len(), wantCount)
	}

	// Verify delete-before-upsert ordering for every deletable table.
	tables := []string{
		"categories", "products", "sku_stock", "campaigns", "rewards",
		"group_sessions", "merchants", "merchant_sessions", "users",
		"customer_sessions", "orders", "inquiries", "reviews", "monthly_net_profit",
	}
	for _, tbl := range tables {
		delIdx := -1
		upsertIdx := -1
		for i, qq := range batch.QueuedQueries {
			if strings.Contains(qq.SQL, "DELETE FROM "+tbl) && delIdx < 0 {
				delIdx = i
			}
			if strings.Contains(qq.SQL, "INSERT INTO "+tbl) && upsertIdx < 0 {
				upsertIdx = i
			}
		}
		if delIdx < 0 {
			t.Errorf("missing DELETE statement for table %s", tbl)
		}
		if upsertIdx < 0 {
			t.Errorf("missing INSERT/UPSERT statement for table %s", tbl)
		}
		if delIdx >= 0 && upsertIdx >= 0 && delIdx >= upsertIdx {
			t.Errorf("table %s: DELETE index (%d) must precede INSERT index (%d)", tbl, delIdx, upsertIdx)
		}
	}

	// Verify multi-user phone swap prelude is ordered between DELETE FROM users and INSERT INTO users.
	delUserIdx, preludeIdx, firstUpsertUserIdx := -1, -1, -1
	for i, qq := range batch.QueuedQueries {
		switch {
		case strings.Contains(qq.SQL, "DELETE FROM users") && delUserIdx < 0:
			delUserIdx = i
		case strings.Contains(qq.SQL, "UPDATE users SET phone = ''") && preludeIdx < 0:
			preludeIdx = i
		case strings.Contains(qq.SQL, "INSERT INTO users") && firstUpsertUserIdx < 0:
			firstUpsertUserIdx = i
		}
	}
	if preludeIdx < 0 {
		t.Fatal("missing multi-user phone clear prelude UPDATE users SET phone = ''")
	}
	if !(delUserIdx < preludeIdx && preludeIdx < firstUpsertUserIdx) {
		t.Fatalf("expected delete(%d) < prelude(%d) < upsert(%d) for users", delUserIdx, preludeIdx, firstUpsertUserIdx)
	}
}

func TestPGStoreLiveIntegration(t *testing.T) {
	dsn := strings.TrimSpace(os.Getenv("MALL_TEST_PG_URL"))
	if dsn == "" {
		t.Skip("set MALL_TEST_PG_URL to run live PostgreSQL integration tests")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// Ensure schema exists and start with a clean database.
	resetPool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect reset pool: %v", err)
	}
	defer resetPool.Close()

	if _, err := MigratePool(ctx, resetPool); err != nil {
		t.Fatalf("MigratePool: %v", err)
	}
	if _, err := resetPool.Exec(ctx, `
		TRUNCATE TABLE
			store_profile, categories, products, sku_stock, campaigns,
			rewards, group_sessions, merchants, merchant_sessions,
			users, customer_sessions, orders, inquiries, reviews, monthly_net_profit;
		UPDATE store_meta SET revision = 0, updated_at = NOW() WHERE id = 1;
	`); err != nil {
		t.Fatalf("reset tables: %v", err)
	}

	uploadsDir := t.TempDir()
	store, err := Open(ctx, dsn, OpenOptions{
		Demo:       true,
		BossUser:   "boss",
		BossPass:   "TestBoss2026!",
		UploadsDir: uploadsDir,
		MaxConns:   10,
		MinConns:   1,
	})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	if store.UploadsDir() != uploadsDir {
		t.Fatalf("UploadsDir() = %q, want %q", store.UploadsDir(), uploadsDir)
	}

	now := time.Now().UTC().Truncate(time.Microsecond)

	// 1. Full commerce, auth, phone-swap, review, and BI CRUD.
	_, err = store.Run(true, func(d *repository.StoreData) (any, error) {
		d.Users["u-alice"] = &domain.User{
			ID: "u-alice", Name: "Alice", Phone: "13811110001", AuthType: "phone",
			Points: 88,
			Pass:   &domain.Pass{OrderID: "ord-p1", Balance: 1500, ExpiresAt: now.Add(30 * 24 * time.Hour), Records: []string{"init"}},
		}
		d.Credentials["u-alice"] = "hash-alice"
		d.PhoneUsers["13811110001"] = "u-alice"

		d.Users["u-bob"] = &domain.User{
			ID: "u-bob", Name: "Bob", Phone: "13811110002", AuthType: "phone",
			Points: 20,
		}
		d.Credentials["u-bob"] = "hash-bob"
		d.PhoneUsers["13811110002"] = "u-bob"

		d.Sessions["tok-alice"] = domain.Session{UserID: "u-alice", Expires: now.Add(24 * time.Hour)}
		d.Orders["ord-live-1"] = &domain.Order{
			ID: "ord-live-1", UserID: "u-alice", RequestID: "req-live-1",
			Status: domain.OrderCompleted, Kind: "normal",
			Items:     []domain.OrderLine{{CartEntry: domain.CartEntry{SKU: "strawberry-1", Qty: 1}, ProductID: "strawberry", Name: "红颜草莓", Label: "500g", Price: 3990}},
			Address:   domain.Address{ID: "a1", Name: "Alice", Phone: "13811110001", Region: "湖南长沙", Detail: "101"},
			Subtotal:  3990, Freight: 800, Total: 4790, CreatedAt: now,
		}
		d.Reviews = append(d.Reviews, domain.Review{
			ID: "rev-live-1", ProductID: "strawberry", ProductName: "红颜草莓", SKUID: "strawberry-1", SKULabel: "500g",
			OrderID: "ord-live-1", UserID: "u-alice", AuthorName: "Alice", Rating: 5, Freshness: 5, Taste: 5, Packaging: 5,
			Tags: []string{"新鲜"}, Content: "超甜", Status: domain.ReviewStatusVisible,
			Append:      &domain.ReviewAppend{Content: "追评依然很甜", CreatedAt: now.Add(time.Hour), DaysAfter: 1},
			Reply:       &domain.ReviewReply{Content: "谢谢支持", MerchantID: "merchant-owner", MerchantName: "店主", RepliedAt: now.Add(2 * time.Hour)},
			PurchasedAt: now, CreatedAt: now,
		})
		d.MonthlyNetProfit["2026-04"] = 256000
		d.Stock["hot-sku"] = 10
		return nil, nil
	})
	if err != nil {
		t.Fatalf("CRUD write tx failed: %v", err)
	}

	// Swap phones between Alice and Bob in a single transaction (tests idx_users_phone_unique prelude).
	_, err = store.Run(true, func(d *repository.StoreData) (any, error) {
		d.Users["u-alice"].Phone = "13811110002"
		d.Users["u-bob"].Phone = "13811110001"
		d.PhoneUsers["13811110002"] = "u-alice"
		d.PhoneUsers["13811110001"] = "u-bob"
		return nil, nil
	})
	if err != nil {
		t.Fatalf("phone swap write tx failed: %v", err)
	}

	// 2. 100-goroutine concurrent stock contention on hot-sku (initial stock = 10).
	const goroutines = 100
	var succeeded atomic.Int32
	var outOfStock atomic.Int32
	errOutOfStock := errors.New("out of stock")

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func(idx int) {
			defer wg.Done()
			_, runErr := store.Run(true, func(d *repository.StoreData) (any, error) {
				if d.Stock["hot-sku"] <= 0 {
					return nil, errOutOfStock
				}
				d.Stock["hot-sku"]--
				oid := fmt.Sprintf("ord-race-%03d", idx)
				d.Orders[oid] = &domain.Order{
					ID: oid, UserID: "u-alice", Status: domain.OrderPaid, Kind: "normal",
					Total: 1000, CreatedAt: now,
				}
				return oid, nil
			})
			switch {
			case runErr == nil:
				succeeded.Add(1)
			case errors.Is(runErr, errOutOfStock):
				outOfStock.Add(1)
			default:
				t.Errorf("goroutine %d unexpected error: %v", idx, runErr)
			}
		}(i)
	}
	wg.Wait()

	if succeeded.Load() != 10 || outOfStock.Load() != 90 {
		t.Fatalf("concurrency stock contention: succeeded=%d outOfStock=%d, want 10/90", succeeded.Load(), outOfStock.Load())
	}

	// 3. Close and reopen PGStore to verify full persistence.
	if err := store.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened, err := Open(ctx, dsn, OpenOptions{Demo: true, UploadsDir: uploadsDir})
	if err != nil {
		t.Fatalf("reopen PGStore: %v", err)
	}
	defer reopened.Close()

	_, err = reopened.Run(false, func(d *repository.StoreData) (any, error) {
		if d.Stock["hot-sku"] != 0 {
			return nil, fmt.Errorf("reopened hot-sku stock = %d, want 0", d.Stock["hot-sku"])
		}
		if d.Users["u-alice"] == nil || d.Users["u-alice"].Phone != "13811110002" {
			return nil, fmt.Errorf("reopened u-alice phone mismatch: %+v", d.Users["u-alice"])
		}
		if d.PhoneUsers["13811110002"] != "u-alice" || d.PhoneUsers["13811110001"] != "u-bob" {
			return nil, fmt.Errorf("reopened PhoneUsers map mismatch: %+v", d.PhoneUsers)
		}
		if d.Credentials["u-alice"] != "hash-alice" {
			return nil, fmt.Errorf("reopened credentials mismatch: %+v", d.Credentials)
		}
		if d.Users["u-alice"].Pass == nil || d.Users["u-alice"].Pass.Balance != 1500 {
			return nil, fmt.Errorf("reopened pass mismatch: %+v", d.Users["u-alice"].Pass)
		}
		if d.Users["u-bob"].Pass != nil {
			return nil, fmt.Errorf("expected nil pass for u-bob, got %+v", d.Users["u-bob"].Pass)
		}
		if len(d.Orders) != 11 { // ord-live-1 + 10 race orders
			return nil, fmt.Errorf("reopened order count = %d, want 11", len(d.Orders))
		}
		if len(d.Reviews) != 1 || d.Reviews[0].Append == nil || d.Reviews[0].Reply == nil {
			return nil, fmt.Errorf("reopened reviews mismatch: %+v", d.Reviews)
		}
		if d.MonthlyNetProfit["2026-04"] != 256000 {
			return nil, fmt.Errorf("reopened MonthlyNetProfit mismatch: %+v", d.MonthlyNetProfit)
		}
		return nil, nil
	})
	if err != nil {
		t.Fatalf("reopened verification failed: %v", err)
	}

	// 4. ImportStoreData round-trip check (non-force refused, force succeeds).
	fixture := buildRichStoreFixture(now)
	if _, err := ImportStoreData(ctx, resetPool, &fixture, false); err == nil {
		t.Fatal("ImportStoreData(force=false) expected refusal on non-empty DB")
	}
	summary, err := ImportStoreData(ctx, resetPool, &fixture, true)
	if err != nil {
		t.Fatalf("ImportStoreData(force=true) error = %v", err)
	}
	if summary.Users != 3 || summary.Orders != 2 || summary.Reviews != 2 {
		t.Fatalf("ImportStoreData summary unexpected: %+v", summary)
	}

	loaded, _, err := LoadAll(ctx, resetPool)
	if err != nil {
		t.Fatalf("LoadAll after ImportStoreData: %v", err)
	}
	if len(loaded.Users) != 3 || len(loaded.Orders) != 2 || len(loaded.Reviews) != 2 {
		t.Fatalf("LoadAll after import counts mismatch: users=%d orders=%d reviews=%d", len(loaded.Users), len(loaded.Orders), len(loaded.Reviews))
	}
}
