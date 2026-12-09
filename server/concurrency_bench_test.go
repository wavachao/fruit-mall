package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func doReq(h http.Handler, token, method, path string, body any) (int, []byte, time.Duration) {
	var rawBody []byte
	if body != nil {
		var err error
		rawBody, err = json.Marshal(body)
		if err != nil {
			panic(err)
		}
	}
	w := httptest.NewRecorder()
	r := httptest.NewRequest(method, path, bytes.NewReader(rawBody))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	start := time.Now()
	h.ServeHTTP(w, r)
	return w.Code, w.Body.Bytes(), time.Since(start)
}

func percentile(durs []time.Duration, p float64) time.Duration {
	if len(durs) == 0 {
		return 0
	}
	cp := slices.Clone(durs)
	slices.Sort(cp)
	idx := int(float64(len(cp)-1) * p)
	return cp[idx]
}

func TestConcurrentPhoneLogins(t *testing.T) {
	path := filepath.Join(t.TempDir(), "phone-login-conc.json")
	s, err := openDemoStore(path)
	if err != nil {
		t.Fatal(err)
	}
	h := (&api{store: s, demo: true, adminKey: "staff-test", limiter: newAuthLimiter()}).routes()

	const numUsers = 10
	const totalLogins = 50
	type account struct {
		phone    string
		password string
		userID   string
	}
	accounts := make([]account, numUsers)

	// Register 10 accounts concurrently
	var regWG sync.WaitGroup
	for i := 0; i < numUsers; i++ {
		regWG.Add(1)
		go func(idx int) {
			defer regWG.Done()
			phone := fmt.Sprintf("1390000%04d", idx)
			pass := fmt.Sprintf("PassWord%02d!", idx)
			code, raw, _ := doReq(h, "", "POST", "/api/auth/register", map[string]string{
				"phone": phone, "password": pass, "name": fmt.Sprintf("果友%d", idx),
			})
			if code != 200 {
				t.Errorf("register %s failed: %d %s", phone, code, raw)
				return
			}
			var resp struct {
				Token string `json:"token"`
				User  user   `json:"user"`
			}
			if err := json.Unmarshal(raw, &resp); err != nil {
				t.Errorf("decode register %s: %v", phone, err)
				return
			}
			accounts[idx] = account{phone: phone, password: pass, userID: resp.User.ID}
		}(i)
	}
	regWG.Wait()
	if t.Failed() {
		t.FailNow()
	}

	// Launch 50 concurrent phone logins simultaneously
	start := make(chan struct{})
	latencies := make([]time.Duration, totalLogins)
	tokens := make([]string, totalLogins)
	var wg sync.WaitGroup

	wallStart := time.Now()
	for i := 0; i < totalLogins; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			acc := accounts[idx%numUsers]
			<-start
			code, raw, dur := doReq(h, "", "POST", "/api/auth/login", map[string]string{
				"phone": acc.phone, "password": acc.password,
			})
			latencies[idx] = dur
			if code != 200 {
				t.Errorf("login #%d (%s): status=%d body=%s", idx, acc.phone, code, raw)
				return
			}
			var resp struct {
				Token string `json:"token"`
				User  user   `json:"user"`
			}
			if err := json.Unmarshal(raw, &resp); err != nil {
				t.Errorf("decode login #%d: %v", idx, err)
				return
			}
			if resp.Token == "" || resp.User.ID != acc.userID || resp.User.Phone != acc.phone {
				t.Errorf("login #%d identity mismatch: got=%+v want=%+v", idx, resp.User, acc)
				return
			}
			tokens[idx] = resp.Token
		}(i)
	}
	close(start)
	wg.Wait()
	wallElapsed := time.Since(wallStart)

	if t.Failed() {
		t.FailNow()
	}

	// Verify all tokens are unique and resolve to matching users
	seen := make(map[string]bool, totalLogins)
	for i, tok := range tokens {
		if seen[tok] {
			t.Fatalf("duplicate session token at #%d", i)
		}
		seen[tok] = true
		me := call[user](t, h, tok, "GET", "/api/me", nil, 200)
		if me.ID != accounts[i%numUsers].userID {
			t.Fatalf("token #%d resolved to %s, want %s", i, me.ID, accounts[i%numUsers].userID)
		}
	}

	t.Logf("[50 Concurrent Phone Logins] total=%v throughput=%.1f req/s P50=%v P95=%v P99=%v",
		wallElapsed, float64(totalLogins)/wallElapsed.Seconds(),
		percentile(latencies, 0.50), percentile(latencies, 0.95), percentile(latencies, 0.99))
}

func TestConcurrentFlashSaleOrders(t *testing.T) {
	path := filepath.Join(t.TempDir(), "flash-sale.json")
	s, err := openDemoStore(path)
	if err != nil {
		t.Fatal(err)
	}
	const sku = "strawberry-1"
	const initialStock = 30
	const contenders = 300

	if _, err := s.run(true, func(d *data) (any, error) {
		d.Stock[sku] = initialStock
		return nil, nil
	}); err != nil {
		t.Fatal(err)
	}
	h := (&api{store: s, demo: true, adminKey: "staff-test", limiter: newAuthLimiter()}).routes()

	// Pre-create 300 customer sessions with addresses
	type buyer struct {
		token     string
		addressID string
	}
	buyers := make([]buyer, contenders)
	var setupWG sync.WaitGroup
	for i := 0; i < contenders; i++ {
		setupWG.Add(1)
		go func(idx int) {
			defer setupWG.Done()
			code, raw, _ := doReq(h, "", "POST", "/api/session", map[string]string{"code": "local-demo"})
			if code != 200 {
				t.Errorf("session %d: %d %s", idx, code, raw)
				return
			}
			var sess map[string]string
			_ = json.Unmarshal(raw, &sess)
			tok := sess["token"]

			code, raw, _ = doReq(h, tok, "PUT", "/api/addresses/new", address{
				Name: fmt.Sprintf("买家%d", idx), Phone: "13800000000", Region: "广东省 深圳市 南山区", Detail: "测试地址",
			})
			if code != 200 {
				t.Errorf("addr %d: %d %s", idx, code, raw)
				return
			}
			var addrs []address
			_ = json.Unmarshal(raw, &addrs)
			buyers[idx] = buyer{token: tok, addressID: addrs[0].ID}
		}(i)
	}
	setupWG.Wait()
	if t.Failed() {
		t.FailNow()
	}

	// Launch 300 concurrent flash-sale orders for 30 stock
	start := make(chan struct{})
	latencies := make([]time.Duration, contenders)
	var okCnt, conflictCnt, otherCnt atomic.Int64
	var wg sync.WaitGroup

	wallStart := time.Now()
	for i := 0; i < contenders; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			b := buyers[idx]
			req := orderRequest{
				RequestID:  fmt.Sprintf("flash-req-%04d", idx),
				Kind:       "goods",
				CampaignID: "flash-strawberry",
				Items:      []cartEntry{{SKU: sku, Qty: 1}},
				AddressID:  b.addressID,
			}
			<-start
			code, _, dur := doReq(h, b.token, "POST", "/api/orders", req)
			latencies[idx] = dur
			switch code {
			case 200:
				okCnt.Add(1)
			case 409:
				conflictCnt.Add(1)
			default:
				otherCnt.Add(1)
			}
		}(i)
	}
	close(start)
	wg.Wait()
	wallElapsed := time.Since(wallStart)

	if okCnt.Load() != initialStock || conflictCnt.Load() != contenders-initialStock || otherCnt.Load() != 0 {
		t.Fatalf("flash sale mismatch: ok=%d (want %d), conflict=%d (want %d), other=%d",
			okCnt.Load(), initialStock, conflictCnt.Load(), contenders-initialStock, otherCnt.Load())
	}

	// Verify stock == 0 and exact 30 orders persisted across reopen
	reopened, err := openDemoStore(path)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = reopened.run(false, func(d *data) (any, error) {
		if d.Stock[sku] != 0 {
			t.Fatalf("reopened stock=%d, want 0", d.Stock[sku])
		}
		if len(d.Orders) != initialStock {
			t.Fatalf("reopened orders=%d, want %d", len(d.Orders), initialStock)
		}
		return nil, nil
	})

	t.Logf("[300 Concurrent Flash-Sale Orders -> 30 Stock] total=%v throughput=%.1f req/s P50=%v P95=%v P99=%v",
		wallElapsed, float64(contenders)/wallElapsed.Seconds(),
		percentile(latencies, 0.50), percentile(latencies, 0.95), percentile(latencies, 0.99))
}

func TestConcurrentIdempotentOrderSubmit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "idempotent-order.json")
	s, err := openDemoStore(path)
	if err != nil {
		t.Fatal(err)
	}
	h := (&api{store: s, demo: true, adminKey: "staff-test", limiter: newAuthLimiter()}).routes()

	const sku = "strawberry-1"
	tok := call[map[string]string](t, h, "", "POST", "/api/session", map[string]string{"code": "local-demo"}, 200)["token"]
	addrs := call[[]address](t, h, tok, "PUT", "/api/addresses/new", address{
		Name: "幂等测试", Phone: "13800000000", Region: "广东省 深圳市 南山区", Detail: "测试路1号",
	}, 200)

	const workers = 128
	const qty = 2
	req := orderRequest{
		RequestID: "idem-order-128-concurrent",
		Kind:      "goods",
		Items:     []cartEntry{{SKU: sku, Qty: qty}},
		AddressID: addrs[0].ID,
	}

	start := make(chan struct{})
	orderIDs := make([]string, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			code, raw, _ := doReq(h, tok, "POST", "/api/orders", req)
			if code != 200 {
				t.Errorf("worker %d: status=%d body=%s", idx, code, raw)
				return
			}
			var o order
			if err := json.Unmarshal(raw, &o); err != nil {
				t.Errorf("decode %d: %v", idx, err)
				return
			}
			orderIDs[idx] = o.ID
		}(i)
	}
	close(start)
	wg.Wait()
	if t.Failed() {
		t.FailNow()
	}

	firstID := orderIDs[0]
	if firstID == "" {
		t.Fatal("empty order ID")
	}
	for i, id := range orderIDs {
		if id != firstID {
			t.Fatalf("worker %d got order ID %s, want %s", i, id, firstID)
		}
	}

	reopened, err := openDemoStore(path)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = reopened.run(false, func(d *data) (any, error) {
		if len(d.Orders) != 1 {
			t.Fatalf("persisted orders=%d, want 1", len(d.Orders))
		}
		if d.Stock[sku] != 50-qty {
			t.Fatalf("persisted stock=%d, want %d", d.Stock[sku], 50-qty)
		}
		return nil, nil
	})
}

func TestConcurrentCancelAndApproveRefund(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cancel-refund-conc.json")
	s, err := openDemoStore(path)
	if err != nil {
		t.Fatal(err)
	}
	h := (&api{store: s, demo: true, adminKey: "staff-test", limiter: newAuthLimiter()}).routes()

	const sku = "strawberry-1"
	tok := call[map[string]string](t, h, "", "POST", "/api/session", map[string]string{"code": "local-demo"}, 200)["token"]
	addrs := call[[]address](t, h, tok, "PUT", "/api/addresses/new", address{
		Name: "并发取消退款", Phone: "13800000000", Region: "广东省 深圳市 南山区", Detail: "测试路2号",
	}, 200)

	// Part A: 64 concurrent cancels -> exact single stock restoration
	o1 := call[order](t, h, tok, "POST", "/api/orders", orderRequest{
		RequestID: "cancel-conc-1", Kind: "goods", Items: []cartEntry{{SKU: sku, Qty: 3}}, AddressID: addrs[0].ID,
	}, 200)

	const workers = 64
	startCancel := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-startCancel
			code, raw, _ := doReq(h, tok, "POST", "/api/orders/"+o1.ID+"/cancel", nil)
			if code != 200 {
				t.Errorf("cancel %d: status=%d body=%s", idx, code, raw)
				return
			}
			var got order
			_ = json.Unmarshal(raw, &got)
			if got.Status != cancelled {
				t.Errorf("cancel %d: status=%s, want cancelled", idx, got.Status)
			}
		}(i)
	}
	close(startCancel)
	wg.Wait()
	if t.Failed() {
		t.FailNow()
	}

	p := call[product](t, h, "", "GET", "/api/products/strawberry", nil, 200)
	if p.SKUs[0].Stock != 50 {
		t.Fatalf("after 64 concurrent cancels: stock=%d, want 50", p.SKUs[0].Stock)
	}

	// Part B: 64 concurrent approve-refunds -> exact single stock restoration
	o2 := call[order](t, h, tok, "POST", "/api/orders", orderRequest{
		RequestID: "refund-conc-1", Kind: "goods", Items: []cartEntry{{SKU: sku, Qty: 4}}, AddressID: addrs[0].ID,
	}, 200)
	call[order](t, h, tok, "POST", "/api/orders/"+o2.ID+"/pay", nil, 200)
	call[order](t, h, tok, "POST", "/api/orders/"+o2.ID+"/refund", map[string]string{"reason": "并发退款测试"}, 200)

	startRefund := make(chan struct{})
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-startRefund
			code, raw, _ := doReq(h, "staff-test", "POST", "/api/admin/orders/"+o2.ID+"/approve-refund", nil)
			if code != 200 {
				t.Errorf("approve-refund %d: status=%d body=%s", idx, code, raw)
				return
			}
			var got order
			_ = json.Unmarshal(raw, &got)
			if got.Status != refunded {
				t.Errorf("approve-refund %d: status=%s, want refunded", idx, got.Status)
			}
		}(i)
	}
	close(startRefund)
	wg.Wait()
	if t.Failed() {
		t.FailNow()
	}

	reopened, err := openDemoStore(path)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = reopened.run(false, func(d *data) (any, error) {
		if d.Stock[sku] != 50 {
			t.Fatalf("after 64 concurrent approve-refunds + reopen: stock=%d, want 50", d.Stock[sku])
		}
		if d.Orders[o1.ID].Status != cancelled || d.Orders[o2.ID].Status != refunded {
			t.Fatalf("unexpected persisted statuses: o1=%s o2=%s", d.Orders[o1.ID].Status, d.Orders[o2.ID].Status)
		}
		return nil, nil
	})
}

func TestHighConcurrencyMixedReadWriteLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mixed-load.json")
	s, err := openDemoStore(path)
	if err != nil {
		t.Fatal(err)
	}
	const skuOrder = "strawberry-1"
	const skuCart = "orange-1"
	const initialStock = 1000

	if _, err := s.run(true, func(d *data) (any, error) {
		d.Stock[skuOrder] = initialStock
		d.Stock[skuCart] = initialStock
		return nil, nil
	}); err != nil {
		t.Fatal(err)
	}
	h := (&api{store: s, demo: true, adminKey: "staff-test", limiter: newAuthLimiter()}).routes()

	// Setup 40 customer accounts
	const numUsers = 40
	type actor struct {
		token     string
		addressID string
	}
	actors := make([]actor, numUsers)
	var setupWG sync.WaitGroup
	for i := 0; i < numUsers; i++ {
		setupWG.Add(1)
		go func(idx int) {
			defer setupWG.Done()
			code, raw, _ := doReq(h, "", "POST", "/api/session", map[string]string{"code": "local-demo"})
			if code != 200 {
				t.Errorf("setup session %d: %d", idx, code)
				return
			}
			var sess map[string]string
			_ = json.Unmarshal(raw, &sess)
			tok := sess["token"]

			code, raw, _ = doReq(h, tok, "PUT", "/api/addresses/new", address{
				Name: fmt.Sprintf("混压用户%d", idx), Phone: "13800000000", Region: "广东省 深圳市 南山区", Detail: "科技园",
			})
			if code != 200 {
				t.Errorf("setup addr %d: %d", idx, code)
				return
			}
			var addrs []address
			_ = json.Unmarshal(raw, &addrs)
			actors[idx] = actor{token: tok, addressID: addrs[0].ID}
		}(i)
	}
	setupWG.Wait()
	if t.Failed() {
		t.FailNow()
	}

	const readWorkers = 160
	const writeWorkers = 80
	const itersPerWorker = 5

	var (
		mu          sync.Mutex
		readDurs    = make([]time.Duration, 0, readWorkers*itersPerWorker)
		writeDurs   = make([]time.Duration, 0, writeWorkers*itersPerWorker)
		err5xx      atomic.Int64
		unexpected  atomic.Int64
		ordersOK    atomic.Int64
		orderedQty  atomic.Int64
	)

	start := make(chan struct{})
	var wg sync.WaitGroup
	wallStart := time.Now()

	// 160 concurrent read workers: product list, product detail, checkout quote, profile
	for i := 0; i < readWorkers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			a := actors[idx%numUsers]
			localDurs := make([]time.Duration, 0, itersPerWorker)
			<-start
			for iter := 0; iter < itersPerWorker; iter++ {
				var code int
				var dur time.Duration
				switch (idx + iter) % 4 {
				case 0:
					code, _, dur = doReq(h, "", "GET", "/api/products/strawberry", nil)
				case 1:
					code, _, dur = doReq(h, "", "GET", "/api/products?category=fruit", nil)
				case 2:
					code, _, dur = doReq(h, a.token, "POST", "/api/quote", orderRequest{
						Kind:      "goods",
						Items:     []cartEntry{{SKU: skuOrder, Qty: 1}},
						AddressID: a.addressID,
					})
				case 3:
					code, _, dur = doReq(h, a.token, "GET", "/api/me", nil)
				}
				localDurs = append(localDurs, dur)
				if code >= 500 {
					err5xx.Add(1)
				} else if code != 200 {
					unexpected.Add(1)
				}
			}
			mu.Lock()
			readDurs = append(readDurs, localDurs...)
			mu.Unlock()
		}(i)
	}

	// 80 concurrent write workers: cart writes + order creations + check-ins
	for i := 0; i < writeWorkers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			a := actors[idx%numUsers]
			localDurs := make([]time.Duration, 0, itersPerWorker)
			<-start
			for iter := 0; iter < itersPerWorker; iter++ {
				var code int
				var dur time.Duration
				switch iter % 3 {
				case 0:
					code, _, dur = doReq(h, a.token, "PUT", "/api/cart/"+skuCart, map[string]int{"delta": 1})
					if code >= 500 {
						err5xx.Add(1)
					} else if code != 200 {
						unexpected.Add(1)
					}
				case 1:
					qty := 1 + (idx % 2)
					code, _, dur = doReq(h, a.token, "POST", "/api/orders", orderRequest{
						RequestID: fmt.Sprintf("mix-ord-%03d-%02d", idx, iter),
						Kind:      "goods",
						Items:     []cartEntry{{SKU: skuOrder, Qty: qty}},
						AddressID: a.addressID,
					})
					if code == 200 {
						ordersOK.Add(1)
						orderedQty.Add(int64(qty))
					} else if code >= 500 {
						err5xx.Add(1)
					} else {
						unexpected.Add(1)
					}
				case 2:
					code, _, dur = doReq(h, a.token, "POST", "/api/check-in", nil)
					if code >= 500 {
						err5xx.Add(1)
					} else if code != 200 {
						unexpected.Add(1)
					}
				}
				localDurs = append(localDurs, dur)
			}
			mu.Lock()
			writeDurs = append(writeDurs, localDurs...)
			mu.Unlock()
		}(i)
	}

	close(start)
	wg.Wait()
	wallElapsed := time.Since(wallStart)

	if err5xx.Load() != 0 || unexpected.Load() != 0 {
		t.Fatalf("mixed load errors: 5xx=%d unexpected=%d", err5xx.Load(), unexpected.Load())
	}

	// Reopen from disk and reconcile persisted orders & stock
	reopened, err := openDemoStore(path)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	_, _ = reopened.run(false, func(d *data) (any, error) {
		if int64(len(d.Orders)) != ordersOK.Load() {
			t.Fatalf("persisted orders=%d, want %d", len(d.Orders), ordersOK.Load())
		}
		var sumQty int64
		for _, o := range d.Orders {
			for _, line := range o.Items {
				if line.SKU == skuOrder {
					sumQty += int64(line.Qty)
				}
			}
		}
		if sumQty != orderedQty.Load() {
			t.Fatalf("summed persisted order qty=%d, want %d", sumQty, orderedQty.Load())
		}
		expectedStock := initialStock - int(sumQty)
		if d.Stock[skuOrder] != expectedStock {
			t.Fatalf("reconciled stock=%d, want %d (initial=%d sold=%d)", d.Stock[skuOrder], expectedStock, initialStock, sumQty)
		}
		return nil, nil
	})

	totalReqs := len(readDurs) + len(writeDurs)
	t.Logf("[240-Goroutine Mixed Load: %d reqs (%dR/%dW)] total=%v throughput=%.1f req/s | Read P50=%v P95=%v P99=%v | Write P50=%v P95=%v P99=%v | Orders=%d",
		totalReqs, len(readDurs), len(writeDurs), wallElapsed, float64(totalReqs)/wallElapsed.Seconds(),
		percentile(readDurs, 0.50), percentile(readDurs, 0.95), percentile(readDurs, 0.99),
		percentile(writeDurs, 0.50), percentile(writeDurs, 0.95), percentile(writeDurs, 0.99),
		ordersOK.Load())
}
