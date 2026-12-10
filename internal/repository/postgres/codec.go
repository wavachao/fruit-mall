package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fruitmall/internal/domain"
	"fruitmall/internal/repository"
)

// LoadAll reads the complete relational state across store_meta and all 15 data
// tables into a normalized StoreData snapshot along with the current revision.
func LoadAll(ctx context.Context, q ExecQuerier) (*repository.StoreData, int64, error) {
	if q == nil {
		return nil, 0, errors.New("postgres codec: nil executor")
	}

	d := &repository.StoreData{}

	revision, err := loadRevision(ctx, q)
	if err != nil {
		return nil, 0, err
	}

	if err := loadStoreProfile(ctx, q, d); err != nil {
		return nil, 0, err
	}
	if err := loadCategories(ctx, q, d); err != nil {
		return nil, 0, err
	}
	if err := loadProducts(ctx, q, d); err != nil {
		return nil, 0, err
	}
	if err := loadStock(ctx, q, d); err != nil {
		return nil, 0, err
	}
	if err := loadCampaigns(ctx, q, d); err != nil {
		return nil, 0, err
	}
	if err := loadRewards(ctx, q, d); err != nil {
		return nil, 0, err
	}
	if err := loadGroupSessions(ctx, q, d); err != nil {
		return nil, 0, err
	}
	if err := loadMerchants(ctx, q, d); err != nil {
		return nil, 0, err
	}
	if err := loadMerchantSessions(ctx, q, d); err != nil {
		return nil, 0, err
	}
	if err := loadUsers(ctx, q, d); err != nil {
		return nil, 0, err
	}
	if err := loadCustomerSessions(ctx, q, d); err != nil {
		return nil, 0, err
	}
	if err := loadOrders(ctx, q, d); err != nil {
		return nil, 0, err
	}
	if err := loadInquiries(ctx, q, d); err != nil {
		return nil, 0, err
	}
	if err := loadReviews(ctx, q, d); err != nil {
		return nil, 0, err
	}
	if err := loadMonthlyNetProfit(ctx, q, d); err != nil {
		return nil, 0, err
	}

	repository.EnsureMaps(d)
	return d, revision, nil
}

func loadRevision(ctx context.Context, q ExecQuerier) (int64, error) {
	rows, err := q.Query(ctx, `SELECT revision FROM store_meta WHERE id = 1`)
	if err != nil {
		return 0, fmt.Errorf("query store_meta: %w", err)
	}
	defer rows.Close()

	var rev int64
	if rows.Next() {
		if err := rows.Scan(&rev); err != nil {
			return 0, fmt.Errorf("scan store_meta revision: %w", err)
		}
	}
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("iterate store_meta: %w", err)
	}
	return rev, nil
}

func loadStoreProfile(ctx context.Context, q ExecQuerier, d *repository.StoreData) error {
	rows, err := q.Query(ctx, `
		SELECT name, boss_name, boss_title, contact, phone, wechat, address,
		       latitude, longitude, notice, hours, description, delivery_config, storefront_config, views, likes, customized
		FROM store_profile
		WHERE id = 1`)
	if err != nil {
		return fmt.Errorf("query store_profile: %w", err)
	}
	defer rows.Close()

	if rows.Next() {
		var (
			p                   domain.StoreProfile
			deliveryConfigRaw   []byte
			storefrontConfigRaw []byte
		)
		if err := rows.Scan(
			&p.Name, &p.BossName, &p.BossTitle, &p.Contact, &p.Phone, &p.WeChat, &p.Address,
			&p.Latitude, &p.Longitude, &p.Notice, &p.Hours, &p.Description, &deliveryConfigRaw, &storefrontConfigRaw, &p.Views, &p.Likes, &p.Customized,
		); err != nil {
			return fmt.Errorf("scan store_profile: %w", err)
		}
		if isPresentJSON(deliveryConfigRaw) {
			if err := json.Unmarshal(deliveryConfigRaw, &p.DeliveryConfig); err != nil {
				return fmt.Errorf("unmarshal store_profile delivery_config: %w", err)
			}
		}
		if isPresentJSON(storefrontConfigRaw) {
			if err := json.Unmarshal(storefrontConfigRaw, &p.Storefront); err != nil {
				return fmt.Errorf("unmarshal store_profile storefront_config: %w", err)
			}
		}
		p.DeliveryConfig = domain.NormalizeDeliveryConfig(p.DeliveryConfig)
		p.Storefront = domain.NormalizeStorefrontConfig(p.Storefront.PresetID, p.Storefront)
		d.Store = p
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate store_profile: %w", err)
	}
	return nil
}

func loadCategories(ctx context.Context, q ExecQuerier, d *repository.StoreData) error {
	rows, err := q.Query(ctx, `
		SELECT id, name, image, self_operated, sort_order
		FROM categories
		ORDER BY sort_order, id`)
	if err != nil {
		return fmt.Errorf("query categories: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var c domain.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Image, &c.SelfOperated, &c.SortOrder); err != nil {
			return fmt.Errorf("scan category: %w", err)
		}
		d.Categories = append(d.Categories, c)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate categories: %w", err)
	}
	return nil
}

func loadProducts(ctx context.Context, q ExecQuerier, d *repository.StoreData) error {
	rows, err := q.Query(ctx, `
		SELECT id, category, name, origin, tag, image, images, specs, description, skus,
		       price, original_price, sold, rating_avg, review_count,
		       on_sale, self_operated, featured, views, sort_order
		FROM products
		ORDER BY sort_order, id`)
	if err != nil {
		return fmt.Errorf("query products: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var (
			p         domain.Product
			imagesRaw []byte
			specsRaw  []byte
			skusRaw   []byte
		)
		if err := rows.Scan(
			&p.ID, &p.Category, &p.Name, &p.Origin, &p.Tag, &p.Image, &imagesRaw, &specsRaw, &p.Description, &skusRaw,
			&p.Price, &p.OriginalPrice, &p.Sold, &p.RatingAvg, &p.ReviewCount,
			&p.OnSale, &p.SelfOperated, &p.Featured, &p.Views, &p.SortOrder,
		); err != nil {
			return fmt.Errorf("scan product: %w", err)
		}
		if err := unmarshalJSONBytes(imagesRaw, &p.Images); err != nil {
			return fmt.Errorf("unmarshal product %s images: %w", p.ID, err)
		}
		if err := unmarshalJSONBytes(specsRaw, &p.Specs); err != nil {
			return fmt.Errorf("unmarshal product %s specs: %w", p.ID, err)
		}
		if err := unmarshalJSONBytes(skusRaw, &p.SKUs); err != nil {
			return fmt.Errorf("unmarshal product %s skus: %w", p.ID, err)
		}
		d.Products = append(d.Products, p)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate products: %w", err)
	}
	return nil
}

func loadStock(ctx context.Context, q ExecQuerier, d *repository.StoreData) error {
	rows, err := q.Query(ctx, `SELECT sku_id, stock FROM sku_stock`)
	if err != nil {
		return fmt.Errorf("query sku_stock: %w", err)
	}
	defer rows.Close()

	d.Stock = make(map[string]int)
	for rows.Next() {
		var skuID string
		var stock int
		if err := rows.Scan(&skuID, &stock); err != nil {
			return fmt.Errorf("scan sku_stock: %w", err)
		}
		d.Stock[skuID] = stock
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate sku_stock: %w", err)
	}
	return nil
}

func loadCampaigns(ctx context.Context, q ExecQuerier, d *repository.StoreData) error {
	rows, err := q.Query(ctx, `
		SELECT id, kind, product_id, sku_id, title, badge, price, original_price, target_size, active, ends_at
		FROM campaigns
		ORDER BY id`)
	if err != nil {
		return fmt.Errorf("query campaigns: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var c domain.Campaign
		if err := rows.Scan(
			&c.ID, &c.Kind, &c.ProductID, &c.SKUID, &c.Title, &c.Badge,
			&c.Price, &c.OriginalPrice, &c.TargetSize, &c.Active, &c.EndsAt,
		); err != nil {
			return fmt.Errorf("scan campaign: %w", err)
		}
		d.Campaigns = append(d.Campaigns, c)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate campaigns: %w", err)
	}
	return nil
}

func loadRewards(ctx context.Context, q ExecQuerier, d *repository.StoreData) error {
	rows, err := q.Query(ctx, `
		SELECT id, title, amount, minimum, used, points
		FROM rewards
		ORDER BY sort_pos, id`)
	if err != nil {
		return fmt.Errorf("query rewards: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var r domain.Reward
		if err := rows.Scan(&r.ID, &r.Title, &r.Amount, &r.Minimum, &r.Used, &r.Points); err != nil {
			return fmt.Errorf("scan reward: %w", err)
		}
		d.Rewards = append(d.Rewards, r)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate rewards: %w", err)
	}
	return nil
}

func loadGroupSessions(ctx context.Context, q ExecQuerier, d *repository.StoreData) error {
	rows, err := q.Query(ctx, `
		SELECT id, campaign_id, product_id, sku_id, product_name, image, price,
		       leader_name, target_size, members, member_ids, status, created_at
		FROM group_sessions
		ORDER BY created_at, id`)
	if err != nil {
		return fmt.Errorf("query group_sessions: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var (
			g            domain.GroupSession
			membersRaw   []byte
			memberIDsRaw []byte
		)
		if err := rows.Scan(
			&g.ID, &g.CampaignID, &g.ProductID, &g.SKUID, &g.ProductName, &g.Image, &g.Price,
			&g.LeaderName, &g.TargetSize, &membersRaw, &memberIDsRaw, &g.Status, &g.CreatedAt,
		); err != nil {
			return fmt.Errorf("scan group_session: %w", err)
		}
		if err := unmarshalJSONBytes(membersRaw, &g.Members); err != nil {
			return fmt.Errorf("unmarshal group_session %s members: %w", g.ID, err)
		}
		if err := unmarshalJSONBytes(memberIDsRaw, &g.MemberIDs); err != nil {
			return fmt.Errorf("unmarshal group_session %s member_ids: %w", g.ID, err)
		}
		d.Groups = append(d.Groups, g)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate group_sessions: %w", err)
	}
	return nil
}

func loadMerchants(ctx context.Context, q ExecQuerier, d *repository.StoreData) error {
	rows, err := q.Query(ctx, `
		SELECT id, username, name, role, password_hash, bound_user_id, active, created_at
		FROM merchants
		ORDER BY created_at, id`)
	if err != nil {
		return fmt.Errorf("query merchants: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var m domain.MerchantAccount
		if err := rows.Scan(
			&m.ID, &m.Username, &m.Name, &m.Role, &m.PasswordHash, &m.BoundUserID, &m.Active, &m.CreatedAt,
		); err != nil {
			return fmt.Errorf("scan merchant: %w", err)
		}
		d.Merchants = append(d.Merchants, m)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate merchants: %w", err)
	}
	return nil
}

func loadMerchantSessions(ctx context.Context, q ExecQuerier, d *repository.StoreData) error {
	rows, err := q.Query(ctx, `SELECT token, merchant_id, expires_at FROM merchant_sessions`)
	if err != nil {
		return fmt.Errorf("query merchant_sessions: %w", err)
	}
	defer rows.Close()

	d.MerchantSessions = make(map[string]domain.MerchantSession)
	for rows.Next() {
		var (
			token string
			sess  domain.MerchantSession
		)
		if err := rows.Scan(&token, &sess.MerchantID, &sess.Expires); err != nil {
			return fmt.Errorf("scan merchant_session: %w", err)
		}
		d.MerchantSessions[token] = sess
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate merchant_sessions: %w", err)
	}
	return nil
}

func loadUsers(ctx context.Context, q ExecQuerier, d *repository.StoreData) error {
	rows, err := q.Query(ctx, `
		SELECT id, name, phone, avatar, auth_type, wechat_openid, password_hash,
		       cart, addresses, favorites, history, follow, points, check_in,
		       coupons, pass, prizes
		FROM users`)
	if err != nil {
		return fmt.Errorf("query users: %w", err)
	}
	defer rows.Close()

	d.Users = make(map[string]*domain.User)
	d.Credentials = make(map[string]string)
	d.PhoneUsers = make(map[string]string)

	for rows.Next() {
		var (
			u            domain.User
			passwordHash string
			cartRaw      []byte
			addressesRaw []byte
			favoritesRaw []byte
			historyRaw   []byte
			couponsRaw   []byte
			passRaw      []byte
			prizesRaw    []byte
		)
		if err := rows.Scan(
			&u.ID, &u.Name, &u.Phone, &u.Avatar, &u.AuthType, &u.WeChatOpenID, &passwordHash,
			&cartRaw, &addressesRaw, &favoritesRaw, &historyRaw, &u.Follow, &u.Points, &u.CheckIn,
			&couponsRaw, &passRaw, &prizesRaw,
		); err != nil {
			return fmt.Errorf("scan user: %w", err)
		}
		if err := unmarshalJSONBytes(cartRaw, &u.Cart); err != nil {
			return fmt.Errorf("unmarshal user %s cart: %w", u.ID, err)
		}
		if err := unmarshalJSONBytes(addressesRaw, &u.Addresses); err != nil {
			return fmt.Errorf("unmarshal user %s addresses: %w", u.ID, err)
		}
		if err := unmarshalJSONBytes(favoritesRaw, &u.Favorites); err != nil {
			return fmt.Errorf("unmarshal user %s favorites: %w", u.ID, err)
		}
		if err := unmarshalJSONBytes(historyRaw, &u.History); err != nil {
			return fmt.Errorf("unmarshal user %s history: %w", u.ID, err)
		}
		if err := unmarshalJSONBytes(couponsRaw, &u.Coupons); err != nil {
			return fmt.Errorf("unmarshal user %s coupons: %w", u.ID, err)
		}
		if isPresentJSON(passRaw) {
			var p domain.Pass
			if err := json.Unmarshal(passRaw, &p); err != nil {
				return fmt.Errorf("unmarshal user %s pass: %w", u.ID, err)
			}
			u.Pass = &p
		}
		if err := unmarshalJSONBytes(prizesRaw, &u.Prizes); err != nil {
			return fmt.Errorf("unmarshal user %s prizes: %w", u.ID, err)
		}

		userCopy := u
		d.Users[u.ID] = &userCopy
		if passwordHash != "" {
			d.Credentials[u.ID] = passwordHash
		}
		if u.Phone != "" {
			d.PhoneUsers[u.Phone] = u.ID
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate users: %w", err)
	}
	return nil
}

func loadCustomerSessions(ctx context.Context, q ExecQuerier, d *repository.StoreData) error {
	rows, err := q.Query(ctx, `SELECT token, user_id, expires_at FROM customer_sessions`)
	if err != nil {
		return fmt.Errorf("query customer_sessions: %w", err)
	}
	defer rows.Close()

	d.Sessions = make(map[string]domain.Session)
	for rows.Next() {
		var (
			token string
			sess  domain.Session
		)
		if err := rows.Scan(&token, &sess.UserID, &sess.Expires); err != nil {
			return fmt.Errorf("scan customer_session: %w", err)
		}
		d.Sessions[token] = sess
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate customer_sessions: %w", err)
	}
	return nil
}

func loadOrders(ctx context.Context, q ExecQuerier, d *repository.StoreData) error {
	rows, err := q.Query(ctx, `
		SELECT id, user_id, request_id, status, kind, campaign_id, items, address, note,
		       subtotal, freight, coupon_id, discount, pass_used, applied_pass, total,
		       tracking, delivery, refund_reason, previous_state, created_at
		FROM orders`)
	if err != nil {
		return fmt.Errorf("query orders: %w", err)
	}
	defer rows.Close()

	d.Orders = make(map[string]*domain.Order)
	for rows.Next() {
		var (
			o           domain.Order
			itemsRaw    []byte
			addressRaw  []byte
			deliveryRaw []byte
		)
		if err := rows.Scan(
			&o.ID, &o.UserID, &o.RequestID, &o.Status, &o.Kind, &o.CampaignID, &itemsRaw, &addressRaw, &o.Note,
			&o.Subtotal, &o.Freight, &o.CouponID, &o.Discount, &o.PassUsed, &o.AppliedPass, &o.Total,
			&o.Tracking, &deliveryRaw, &o.RefundReason, &o.PreviousState, &o.CreatedAt,
		); err != nil {
			return fmt.Errorf("scan order: %w", err)
		}
		if err := unmarshalJSONBytes(itemsRaw, &o.Items); err != nil {
			return fmt.Errorf("unmarshal order %s items: %w", o.ID, err)
		}
		if isPresentJSON(addressRaw) {
			if err := json.Unmarshal(addressRaw, &o.Address); err != nil {
				return fmt.Errorf("unmarshal order %s address: %w", o.ID, err)
			}
		}
		if isPresentJSON(deliveryRaw) {
			var del domain.DeliveryInfo
			if err := json.Unmarshal(deliveryRaw, &del); err != nil {
				return fmt.Errorf("unmarshal order %s delivery: %w", o.ID, err)
			}
			o.Delivery = &del
		}
		orderCopy := o
		d.Orders[o.ID] = &orderCopy
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate orders: %w", err)
	}
	return nil
}

func loadInquiries(ctx context.Context, q ExecQuerier, d *repository.StoreData) error {
	rows, err := q.Query(ctx, `
		SELECT id, user_id, type, product, name, phone, message, resolved, created_at
		FROM inquiries
		ORDER BY created_at, id`)
	if err != nil {
		return fmt.Errorf("query inquiries: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var inq domain.Inquiry
		if err := rows.Scan(
			&inq.ID, &inq.UserID, &inq.Type, &inq.Product, &inq.Name, &inq.Phone, &inq.Message, &inq.Resolved, &inq.Created,
		); err != nil {
			return fmt.Errorf("scan inquiry: %w", err)
		}
		d.Inquiries = append(d.Inquiries, inq)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate inquiries: %w", err)
	}
	return nil
}

func loadReviews(ctx context.Context, q ExecQuerier, d *repository.StoreData) error {
	rows, err := q.Query(ctx, `
		SELECT id, product_id, product_name, product_image, sku_id, sku_label,
		       order_id, user_id, author_name, author_avatar, is_anonymous,
		       rating, freshness, taste, packaging, tags, content, images,
		       helpful_users, helpful_count, featured, status, hide_reason,
		       append_review, merchant_reply, purchased_at, created_at
		FROM reviews
		ORDER BY created_at, id`)
	if err != nil {
		return fmt.Errorf("query reviews: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var (
			r               domain.Review
			tagsRaw         []byte
			imagesRaw       []byte
			helpfulUsersRaw []byte
			appendRaw       []byte
			replyRaw        []byte
		)
		if err := rows.Scan(
			&r.ID, &r.ProductID, &r.ProductName, &r.ProductImage, &r.SKUID, &r.SKULabel,
			&r.OrderID, &r.UserID, &r.AuthorName, &r.AuthorAvatar, &r.IsAnonymous,
			&r.Rating, &r.Freshness, &r.Taste, &r.Packaging, &tagsRaw, &r.Content, &imagesRaw,
			&helpfulUsersRaw, &r.HelpfulCount, &r.Featured, &r.Status, &r.HideReason,
			&appendRaw, &replyRaw, &r.PurchasedAt, &r.CreatedAt,
		); err != nil {
			return fmt.Errorf("scan review: %w", err)
		}
		if err := unmarshalJSONBytes(tagsRaw, &r.Tags); err != nil {
			return fmt.Errorf("unmarshal review %s tags: %w", r.ID, err)
		}
		if err := unmarshalJSONBytes(imagesRaw, &r.Images); err != nil {
			return fmt.Errorf("unmarshal review %s images: %w", r.ID, err)
		}
		if err := unmarshalJSONBytes(helpfulUsersRaw, &r.HelpfulUsers); err != nil {
			return fmt.Errorf("unmarshal review %s helpful_users: %w", r.ID, err)
		}
		if isPresentJSON(appendRaw) {
			var ap domain.ReviewAppend
			if err := json.Unmarshal(appendRaw, &ap); err != nil {
				return fmt.Errorf("unmarshal review %s append_review: %w", r.ID, err)
			}
			r.Append = &ap
		}
		if isPresentJSON(replyRaw) {
			var rp domain.ReviewReply
			if err := json.Unmarshal(replyRaw, &rp); err != nil {
				return fmt.Errorf("unmarshal review %s merchant_reply: %w", r.ID, err)
			}
			r.Reply = &rp
		}
		d.Reviews = append(d.Reviews, r)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate reviews: %w", err)
	}
	return nil
}

func loadMonthlyNetProfit(ctx context.Context, q ExecQuerier, d *repository.StoreData) error {
	rows, err := q.Query(ctx, `SELECT month, amount FROM monthly_net_profit`)
	if err != nil {
		return fmt.Errorf("query monthly_net_profit: %w", err)
	}
	defer rows.Close()

	d.MonthlyNetProfit = make(map[string]int)
	for rows.Next() {
		var month string
		var amount int
		if err := rows.Scan(&month, &amount); err != nil {
			return fmt.Errorf("scan monthly_net_profit: %w", err)
		}
		d.MonthlyNetProfit[month] = amount
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate monthly_net_profit: %w", err)
	}
	return nil
}

// BuildDiffBatch converts a minimal StoreDiff into an ordered pgx.Batch containing
// only SQL statements for changed rows across all 15 data tables.
// Deletes are queued before upserts per table to prevent unique constraint violations.
func BuildDiffBatch(diff *repository.StoreDiff) (*pgx.Batch, int, error) {
	batch := &pgx.Batch{}
	if diff == nil || !diff.HasChanges() {
		return batch, 0, nil
	}

	// 1. StoreProfile
	if diff.StoreProfileChanged {
		p := diff.StoreProfile
		deliveryCfgJSON, err := json.Marshal(domain.NormalizeDeliveryConfig(p.DeliveryConfig))
		if err != nil {
			return nil, 0, fmt.Errorf("marshal store_profile delivery_config: %w", err)
		}
		storefrontCfgJSON, err := json.Marshal(domain.NormalizeStorefrontConfig(p.Storefront.PresetID, p.Storefront))
		if err != nil {
			return nil, 0, fmt.Errorf("marshal store_profile storefront_config: %w", err)
		}
		batch.Queue(`
			INSERT INTO store_profile (
				id, name, boss_name, boss_title, contact, phone, wechat, address,
				latitude, longitude, notice, hours, description, delivery_config, storefront_config, views, likes, customized
			) VALUES (
				1, $1, $2, $3, $4, $5, $6, $7,
				$8, $9, $10, $11, $12, $13, $14, $15, $16, $17
			)
			ON CONFLICT (id) DO UPDATE SET
				name = EXCLUDED.name,
				boss_name = EXCLUDED.boss_name,
				boss_title = EXCLUDED.boss_title,
				contact = EXCLUDED.contact,
				phone = EXCLUDED.phone,
				wechat = EXCLUDED.wechat,
				address = EXCLUDED.address,
				latitude = EXCLUDED.latitude,
				longitude = EXCLUDED.longitude,
				notice = EXCLUDED.notice,
				hours = EXCLUDED.hours,
				description = EXCLUDED.description,
				delivery_config = EXCLUDED.delivery_config,
				storefront_config = EXCLUDED.storefront_config,
				views = EXCLUDED.views,
				likes = EXCLUDED.likes,
				customized = EXCLUDED.customized`,
			p.Name, p.BossName, p.BossTitle, p.Contact, p.Phone, p.WeChat, p.Address,
			p.Latitude, p.Longitude, p.Notice, p.Hours, p.Description, deliveryCfgJSON, storefrontCfgJSON, p.Views, p.Likes, p.Customized,
		)
	}

	// 2. Categories
	if len(diff.DeleteCategories) > 0 {
		batch.Queue(`DELETE FROM categories WHERE id = ANY($1)`, diff.DeleteCategories)
	}
	for _, c := range diff.UpsertCategories {
		batch.Queue(`
			INSERT INTO categories (id, name, image, self_operated, sort_order)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (id) DO UPDATE SET
				name = EXCLUDED.name,
				image = EXCLUDED.image,
				self_operated = EXCLUDED.self_operated,
				sort_order = EXCLUDED.sort_order`,
			c.ID, c.Name, c.Image, c.SelfOperated, c.SortOrder,
		)
	}

	// 3. Products
	if len(diff.DeleteProducts) > 0 {
		batch.Queue(`DELETE FROM products WHERE id = ANY($1)`, diff.DeleteProducts)
	}
	for _, p := range diff.UpsertProducts {
		imagesJSON, err := marshalJSONArray(p.Images)
		if err != nil {
			return nil, 0, fmt.Errorf("marshal product %s images: %w", p.ID, err)
		}
		specsJSON, err := marshalJSONArray(p.Specs)
		if err != nil {
			return nil, 0, fmt.Errorf("marshal product %s specs: %w", p.ID, err)
		}
		skusJSON, err := marshalJSONArray(p.SKUs)
		if err != nil {
			return nil, 0, fmt.Errorf("marshal product %s skus: %w", p.ID, err)
		}
		batch.Queue(`
			INSERT INTO products (
				id, category, name, origin, tag, image, images, specs, description, skus,
				price, original_price, sold, rating_avg, review_count,
				on_sale, self_operated, featured, views, sort_order
			) VALUES (
				$1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
				$11, $12, $13, $14, $15,
				$16, $17, $18, $19, $20
			)
			ON CONFLICT (id) DO UPDATE SET
				category = EXCLUDED.category,
				name = EXCLUDED.name,
				origin = EXCLUDED.origin,
				tag = EXCLUDED.tag,
				image = EXCLUDED.image,
				images = EXCLUDED.images,
				specs = EXCLUDED.specs,
				description = EXCLUDED.description,
				skus = EXCLUDED.skus,
				price = EXCLUDED.price,
				original_price = EXCLUDED.original_price,
				sold = EXCLUDED.sold,
				rating_avg = EXCLUDED.rating_avg,
				review_count = EXCLUDED.review_count,
				on_sale = EXCLUDED.on_sale,
				self_operated = EXCLUDED.self_operated,
				featured = EXCLUDED.featured,
				views = EXCLUDED.views,
				sort_order = EXCLUDED.sort_order`,
			p.ID, p.Category, p.Name, p.Origin, p.Tag, p.Image, imagesJSON, specsJSON, p.Description, skusJSON,
			p.Price, p.OriginalPrice, p.Sold, p.RatingAvg, p.ReviewCount,
			p.OnSale, p.SelfOperated, p.Featured, p.Views, p.SortOrder,
		)
	}

	// 4. SKU Stock
	if len(diff.DeleteStock) > 0 {
		batch.Queue(`DELETE FROM sku_stock WHERE sku_id = ANY($1)`, diff.DeleteStock)
	}
	if len(diff.UpsertStock) > 0 {
		for _, skuID := range sortedMapKeys(diff.UpsertStock) {
			batch.Queue(`
				INSERT INTO sku_stock (sku_id, stock)
				VALUES ($1, $2)
				ON CONFLICT (sku_id) DO UPDATE SET
					stock = EXCLUDED.stock`,
				skuID, diff.UpsertStock[skuID],
			)
		}
	}

	// 5. Campaigns
	if len(diff.DeleteCampaigns) > 0 {
		batch.Queue(`DELETE FROM campaigns WHERE id = ANY($1)`, diff.DeleteCampaigns)
	}
	for _, c := range diff.UpsertCampaigns {
		batch.Queue(`
			INSERT INTO campaigns (
				id, kind, product_id, sku_id, title, badge,
				price, original_price, target_size, active, ends_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
			ON CONFLICT (id) DO UPDATE SET
				kind = EXCLUDED.kind,
				product_id = EXCLUDED.product_id,
				sku_id = EXCLUDED.sku_id,
				title = EXCLUDED.title,
				badge = EXCLUDED.badge,
				price = EXCLUDED.price,
				original_price = EXCLUDED.original_price,
				target_size = EXCLUDED.target_size,
				active = EXCLUDED.active,
				ends_at = EXCLUDED.ends_at`,
			c.ID, c.Kind, c.ProductID, c.SKUID, c.Title, c.Badge,
			c.Price, c.OriginalPrice, c.TargetSize, c.Active, c.EndsAt,
		)
	}

	// 6. Rewards
	if len(diff.DeleteRewards) > 0 {
		batch.Queue(`DELETE FROM rewards WHERE id = ANY($1)`, diff.DeleteRewards)
	}
	for _, ir := range diff.UpsertRewards {
		r := ir.Reward
		batch.Queue(`
			INSERT INTO rewards (id, title, amount, minimum, used, points, sort_pos)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (id) DO UPDATE SET
				title = EXCLUDED.title,
				amount = EXCLUDED.amount,
				minimum = EXCLUDED.minimum,
				used = EXCLUDED.used,
				points = EXCLUDED.points,
				sort_pos = EXCLUDED.sort_pos`,
			r.ID, r.Title, r.Amount, r.Minimum, r.Used, r.Points, ir.SortPos,
		)
	}

	// 7. Group Sessions
	if len(diff.DeleteGroups) > 0 {
		batch.Queue(`DELETE FROM group_sessions WHERE id = ANY($1)`, diff.DeleteGroups)
	}
	for _, g := range diff.UpsertGroups {
		membersJSON, err := marshalJSONArray(g.Members)
		if err != nil {
			return nil, 0, fmt.Errorf("marshal group_session %s members: %w", g.ID, err)
		}
		memberIDsJSON, err := marshalJSONArray(g.MemberIDs)
		if err != nil {
			return nil, 0, fmt.Errorf("marshal group_session %s member_ids: %w", g.ID, err)
		}
		batch.Queue(`
			INSERT INTO group_sessions (
				id, campaign_id, product_id, sku_id, product_name, image, price,
				leader_name, target_size, members, member_ids, status, created_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
			ON CONFLICT (id) DO UPDATE SET
				campaign_id = EXCLUDED.campaign_id,
				product_id = EXCLUDED.product_id,
				sku_id = EXCLUDED.sku_id,
				product_name = EXCLUDED.product_name,
				image = EXCLUDED.image,
				price = EXCLUDED.price,
				leader_name = EXCLUDED.leader_name,
				target_size = EXCLUDED.target_size,
				members = EXCLUDED.members,
				member_ids = EXCLUDED.member_ids,
				status = EXCLUDED.status,
				created_at = EXCLUDED.created_at`,
			g.ID, g.CampaignID, g.ProductID, g.SKUID, g.ProductName, g.Image, g.Price,
			g.LeaderName, g.TargetSize, membersJSON, memberIDsJSON, g.Status, g.CreatedAt,
		)
	}

	// 8. Merchants (deletes queued before upserts to safely reuse deleted usernames)
	if len(diff.DeleteMerchants) > 0 {
		batch.Queue(`DELETE FROM merchants WHERE id = ANY($1)`, diff.DeleteMerchants)
	}
	for _, m := range diff.UpsertMerchants {
		batch.Queue(`
			INSERT INTO merchants (
				id, username, name, role, password_hash, bound_user_id, active, created_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (id) DO UPDATE SET
				username = EXCLUDED.username,
				name = EXCLUDED.name,
				role = EXCLUDED.role,
				password_hash = EXCLUDED.password_hash,
				bound_user_id = EXCLUDED.bound_user_id,
				active = EXCLUDED.active,
				created_at = EXCLUDED.created_at`,
			m.ID, m.Username, m.Name, m.Role, m.PasswordHash, m.BoundUserID, m.Active, m.CreatedAt,
		)
	}

	// 9. Merchant Sessions
	if len(diff.DeleteMerchantSessions) > 0 {
		batch.Queue(`DELETE FROM merchant_sessions WHERE token = ANY($1)`, diff.DeleteMerchantSessions)
	}
	if len(diff.UpsertMerchantSessions) > 0 {
		for _, token := range sortedMapKeys(diff.UpsertMerchantSessions) {
			sess := diff.UpsertMerchantSessions[token]
			batch.Queue(`
				INSERT INTO merchant_sessions (token, merchant_id, expires_at)
				VALUES ($1, $2, $3)
				ON CONFLICT (token) DO UPDATE SET
					merchant_id = EXCLUDED.merchant_id,
					expires_at = EXCLUDED.expires_at`,
				token, sess.MerchantID, sess.Expires,
			)
		}
	}

	// 10. Users (deletes first, then clear phones for multi-user batches to avoid transient idx_users_phone_unique collisions)
	if len(diff.DeleteUsers) > 0 {
		batch.Queue(`DELETE FROM users WHERE id = ANY($1)`, diff.DeleteUsers)
	}
	if len(diff.UpsertUsers) > 1 {
		userIDs := make([]string, len(diff.UpsertUsers))
		for i, row := range diff.UpsertUsers {
			userIDs[i] = row.User.ID
		}
		batch.Queue(`UPDATE users SET phone = '' WHERE id = ANY($1)`, userIDs)
	}
	for _, row := range diff.UpsertUsers {
		u := row.User
		cartJSON, err := marshalJSONArray(u.Cart)
		if err != nil {
			return nil, 0, fmt.Errorf("marshal user %s cart: %w", u.ID, err)
		}
		addressesJSON, err := marshalJSONArray(u.Addresses)
		if err != nil {
			return nil, 0, fmt.Errorf("marshal user %s addresses: %w", u.ID, err)
		}
		favoritesJSON, err := marshalJSONArray(u.Favorites)
		if err != nil {
			return nil, 0, fmt.Errorf("marshal user %s favorites: %w", u.ID, err)
		}
		historyJSON, err := marshalJSONArray(u.History)
		if err != nil {
			return nil, 0, fmt.Errorf("marshal user %s history: %w", u.ID, err)
		}
		couponsJSON, err := marshalJSONArray(u.Coupons)
		if err != nil {
			return nil, 0, fmt.Errorf("marshal user %s coupons: %w", u.ID, err)
		}
		passJSON, err := marshalNullableJSON(u.Pass)
		if err != nil {
			return nil, 0, fmt.Errorf("marshal user %s pass: %w", u.ID, err)
		}
		prizesJSON, err := marshalJSONArray(u.Prizes)
		if err != nil {
			return nil, 0, fmt.Errorf("marshal user %s prizes: %w", u.ID, err)
		}
		batch.Queue(`
			INSERT INTO users (
				id, name, phone, avatar, auth_type, wechat_openid, password_hash,
				cart, addresses, favorites, history, follow, points, check_in,
				coupons, pass, prizes
			) VALUES (
				$1, $2, $3, $4, $5, $6, $7,
				$8, $9, $10, $11, $12, $13, $14,
				$15, $16, $17
			)
			ON CONFLICT (id) DO UPDATE SET
				name = EXCLUDED.name,
				phone = EXCLUDED.phone,
				avatar = EXCLUDED.avatar,
				auth_type = EXCLUDED.auth_type,
				wechat_openid = EXCLUDED.wechat_openid,
				password_hash = EXCLUDED.password_hash,
				cart = EXCLUDED.cart,
				addresses = EXCLUDED.addresses,
				favorites = EXCLUDED.favorites,
				history = EXCLUDED.history,
				follow = EXCLUDED.follow,
				points = EXCLUDED.points,
				check_in = EXCLUDED.check_in,
				coupons = EXCLUDED.coupons,
				pass = EXCLUDED.pass,
				prizes = EXCLUDED.prizes`,
			u.ID, u.Name, u.Phone, u.Avatar, u.AuthType, u.WeChatOpenID, row.PasswordHash,
			cartJSON, addressesJSON, favoritesJSON, historyJSON, u.Follow, u.Points, u.CheckIn,
			couponsJSON, passJSON, prizesJSON,
		)
	}

	// 11. Customer Sessions
	if len(diff.DeleteCustomerSessions) > 0 {
		batch.Queue(`DELETE FROM customer_sessions WHERE token = ANY($1)`, diff.DeleteCustomerSessions)
	}
	if len(diff.UpsertCustomerSessions) > 0 {
		for _, token := range sortedMapKeys(diff.UpsertCustomerSessions) {
			sess := diff.UpsertCustomerSessions[token]
			batch.Queue(`
				INSERT INTO customer_sessions (token, user_id, expires_at)
				VALUES ($1, $2, $3)
				ON CONFLICT (token) DO UPDATE SET
					user_id = EXCLUDED.user_id,
					expires_at = EXCLUDED.expires_at`,
				token, sess.UserID, sess.Expires,
			)
		}
	}

	// 12. Orders
	if len(diff.DeleteOrders) > 0 {
		batch.Queue(`DELETE FROM orders WHERE id = ANY($1)`, diff.DeleteOrders)
	}
	for _, o := range diff.UpsertOrders {
		if o == nil {
			continue
		}
		itemsJSON, err := marshalJSONArray(o.Items)
		if err != nil {
			return nil, 0, fmt.Errorf("marshal order %s items: %w", o.ID, err)
		}
		addressJSON, err := json.Marshal(o.Address)
		if err != nil {
			return nil, 0, fmt.Errorf("marshal order %s address: %w", o.ID, err)
		}
		deliveryJSON, err := marshalNullableJSON(o.Delivery)
		if err != nil {
			return nil, 0, fmt.Errorf("marshal order %s delivery: %w", o.ID, err)
		}
		batch.Queue(`
			INSERT INTO orders (
				id, user_id, request_id, status, kind, campaign_id, items, address, note,
				subtotal, freight, coupon_id, discount, pass_used, applied_pass, total,
				tracking, delivery, refund_reason, previous_state, created_at
			) VALUES (
				$1, $2, $3, $4, $5, $6, $7, $8, $9,
				$10, $11, $12, $13, $14, $15, $16,
				$17, $18, $19, $20, $21
			)
			ON CONFLICT (id) DO UPDATE SET
				user_id = EXCLUDED.user_id,
				request_id = EXCLUDED.request_id,
				status = EXCLUDED.status,
				kind = EXCLUDED.kind,
				campaign_id = EXCLUDED.campaign_id,
				items = EXCLUDED.items,
				address = EXCLUDED.address,
				note = EXCLUDED.note,
				subtotal = EXCLUDED.subtotal,
				freight = EXCLUDED.freight,
				coupon_id = EXCLUDED.coupon_id,
				discount = EXCLUDED.discount,
				pass_used = EXCLUDED.pass_used,
				applied_pass = EXCLUDED.applied_pass,
				total = EXCLUDED.total,
				tracking = EXCLUDED.tracking,
				delivery = EXCLUDED.delivery,
				refund_reason = EXCLUDED.refund_reason,
				previous_state = EXCLUDED.previous_state,
				created_at = EXCLUDED.created_at`,
			o.ID, o.UserID, o.RequestID, o.Status, o.Kind, o.CampaignID, itemsJSON, addressJSON, o.Note,
			o.Subtotal, o.Freight, o.CouponID, o.Discount, o.PassUsed, o.AppliedPass, o.Total,
			o.Tracking, deliveryJSON, o.RefundReason, o.PreviousState, o.CreatedAt,
		)
	}

	// 13. Inquiries
	if len(diff.DeleteInquiries) > 0 {
		batch.Queue(`DELETE FROM inquiries WHERE id = ANY($1)`, diff.DeleteInquiries)
	}
	for _, inq := range diff.UpsertInquiries {
		batch.Queue(`
			INSERT INTO inquiries (
				id, user_id, type, product, name, phone, message, resolved, created_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			ON CONFLICT (id) DO UPDATE SET
				user_id = EXCLUDED.user_id,
				type = EXCLUDED.type,
				product = EXCLUDED.product,
				name = EXCLUDED.name,
				phone = EXCLUDED.phone,
				message = EXCLUDED.message,
				resolved = EXCLUDED.resolved,
				created_at = EXCLUDED.created_at`,
			inq.ID, inq.UserID, inq.Type, inq.Product, inq.Name, inq.Phone, inq.Message, inq.Resolved, inq.Created,
		)
	}

	// 14. Reviews
	if len(diff.DeleteReviews) > 0 {
		batch.Queue(`DELETE FROM reviews WHERE id = ANY($1)`, diff.DeleteReviews)
	}
	for _, r := range diff.UpsertReviews {
		tagsJSON, err := marshalJSONArray(r.Tags)
		if err != nil {
			return nil, 0, fmt.Errorf("marshal review %s tags: %w", r.ID, err)
		}
		imagesJSON, err := marshalJSONArray(r.Images)
		if err != nil {
			return nil, 0, fmt.Errorf("marshal review %s images: %w", r.ID, err)
		}
		helpfulUsersJSON, err := marshalJSONArray(r.HelpfulUsers)
		if err != nil {
			return nil, 0, fmt.Errorf("marshal review %s helpful_users: %w", r.ID, err)
		}
		appendJSON, err := marshalNullableJSON(r.Append)
		if err != nil {
			return nil, 0, fmt.Errorf("marshal review %s append_review: %w", r.ID, err)
		}
		replyJSON, err := marshalNullableJSON(r.Reply)
		if err != nil {
			return nil, 0, fmt.Errorf("marshal review %s merchant_reply: %w", r.ID, err)
		}
		batch.Queue(`
			INSERT INTO reviews (
				id, product_id, product_name, product_image, sku_id, sku_label,
				order_id, user_id, author_name, author_avatar, is_anonymous,
				rating, freshness, taste, packaging, tags, content, images,
				helpful_users, helpful_count, featured, status, hide_reason,
				append_review, merchant_reply, purchased_at, created_at
			) VALUES (
				$1, $2, $3, $4, $5, $6,
				$7, $8, $9, $10, $11,
				$12, $13, $14, $15, $16, $17, $18,
				$19, $20, $21, $22, $23,
				$24, $25, $26, $27
			)
			ON CONFLICT (id) DO UPDATE SET
				product_id = EXCLUDED.product_id,
				product_name = EXCLUDED.product_name,
				product_image = EXCLUDED.product_image,
				sku_id = EXCLUDED.sku_id,
				sku_label = EXCLUDED.sku_label,
				order_id = EXCLUDED.order_id,
				user_id = EXCLUDED.user_id,
				author_name = EXCLUDED.author_name,
				author_avatar = EXCLUDED.author_avatar,
				is_anonymous = EXCLUDED.is_anonymous,
				rating = EXCLUDED.rating,
				freshness = EXCLUDED.freshness,
				taste = EXCLUDED.taste,
				packaging = EXCLUDED.packaging,
				tags = EXCLUDED.tags,
				content = EXCLUDED.content,
				images = EXCLUDED.images,
				helpful_users = EXCLUDED.helpful_users,
				helpful_count = EXCLUDED.helpful_count,
				featured = EXCLUDED.featured,
				status = EXCLUDED.status,
				hide_reason = EXCLUDED.hide_reason,
				append_review = EXCLUDED.append_review,
				merchant_reply = EXCLUDED.merchant_reply,
				purchased_at = EXCLUDED.purchased_at,
				created_at = EXCLUDED.created_at`,
			r.ID, r.ProductID, r.ProductName, r.ProductImage, r.SKUID, r.SKULabel,
			r.OrderID, r.UserID, r.AuthorName, r.AuthorAvatar, r.IsAnonymous,
			r.Rating, r.Freshness, r.Taste, r.Packaging, tagsJSON, r.Content, imagesJSON,
			helpfulUsersJSON, r.HelpfulCount, r.Featured, r.Status, r.HideReason,
			appendJSON, replyJSON, r.PurchasedAt, r.CreatedAt,
		)
	}

	// 15. Monthly Net Profit
	if len(diff.DeleteMonthlyNetProfit) > 0 {
		batch.Queue(`DELETE FROM monthly_net_profit WHERE month = ANY($1)`, diff.DeleteMonthlyNetProfit)
	}
	if len(diff.UpsertMonthlyNetProfit) > 0 {
		for _, month := range sortedMapKeys(diff.UpsertMonthlyNetProfit) {
			batch.Queue(`
				INSERT INTO monthly_net_profit (month, amount)
				VALUES ($1, $2)
				ON CONFLICT (month) DO UPDATE SET
					amount = EXCLUDED.amount`,
				month, diff.UpsertMonthlyNetProfit[month],
			)
		}
	}

	return batch, batch.Len(), nil
}

// ApplyDiff executes all statements in diff within the provided transaction using pgx batching.
func ApplyDiff(ctx context.Context, tx pgx.Tx, diff *repository.StoreDiff) error {
	if tx == nil {
		return errors.New("postgres codec: nil tx")
	}
	batch, stmtCount, err := BuildDiffBatch(diff)
	if err != nil {
		return err
	}
	if stmtCount == 0 {
		return nil
	}
	br := tx.SendBatch(ctx, batch)
	var firstErr error
	for i := 0; i < stmtCount; i++ {
		if _, execErr := br.Exec(); execErr != nil && firstErr == nil {
			firstErr = fmt.Errorf("apply diff batch statement %d/%d: %w", i+1, stmtCount, execErr)
		}
	}
	if closeErr := br.Close(); closeErr != nil && firstErr == nil {
		firstErr = fmt.Errorf("close diff batch: %w", closeErr)
	}
	return firstErr
}

// ImportStoreData migrates the database schema and atomically replaces the relational
// state with data. Unless force is true, it refuses to overwrite a database that
// already contains users, orders, products, or merchants.
func ImportStoreData(ctx context.Context, pool *pgxpool.Pool, data *repository.StoreData, force bool) (repository.StoreSummary, error) {
	if pool == nil {
		return repository.StoreSummary{}, errors.New("import store data: nil pool")
	}
	if data == nil {
		return repository.StoreSummary{}, errors.New("import store data: nil store data")
	}
	if _, err := MigratePool(ctx, pool); err != nil {
		return repository.StoreSummary{}, fmt.Errorf("run migrations before import: %w", err)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return repository.StoreSummary{}, fmt.Errorf("begin import transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	if _, err := tx.Exec(ctx, `INSERT INTO store_meta (id, revision) VALUES (1, 0) ON CONFLICT (id) DO NOTHING`); err != nil {
		return repository.StoreSummary{}, fmt.Errorf("ensure store_meta row: %w", err)
	}
	var currentRev int64
	if err := tx.QueryRow(ctx, `SELECT revision FROM store_meta WHERE id = 1 FOR UPDATE`).Scan(&currentRev); err != nil {
		return repository.StoreSummary{}, fmt.Errorf("lock store_meta row: %w", err)
	}

	existing, _, err := LoadAll(ctx, tx)
	if err != nil {
		return repository.StoreSummary{}, fmt.Errorf("load existing database state: %w", err)
	}

	if !force && (len(existing.Users) > 0 || len(existing.Orders) > 0 || len(existing.Products) > 0 || len(existing.Merchants) > 0) {
		return repository.StoreSummary{}, fmt.Errorf(
			"target PostgreSQL database is not empty (users=%d, orders=%d, products=%d, merchants=%d); re-run with -force to overwrite",
			len(existing.Users), len(existing.Orders), len(existing.Products), len(existing.Merchants),
		)
	}

	target := data.Clone()
	diff := repository.DiffStoreData(existing, &target)
	if diff.HasChanges() {
		if err := ApplyDiff(ctx, tx, &diff); err != nil {
			return repository.StoreSummary{}, err
		}
		if _, err := tx.Exec(ctx, `UPDATE store_meta SET revision = revision + 1, updated_at = NOW() WHERE id = 1`); err != nil {
			return repository.StoreSummary{}, fmt.Errorf("increment store_meta revision: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return repository.StoreSummary{}, fmt.Errorf("commit import transaction: %w", err)
	}
	return repository.CountSummary(&target), nil
}

func marshalJSONArray[T any](items []T) ([]byte, error) {
	if len(items) == 0 {
		return []byte("[]"), nil
	}
	return json.Marshal(items)
}

func marshalNullableJSON[T any](ptr *T) (any, error) {
	if ptr == nil {
		return nil, nil
	}
	raw, err := json.Marshal(ptr)
	if err != nil {
		return nil, err
	}
	return raw, nil
}

func isPresentJSON(raw []byte) bool {
	if len(raw) == 0 {
		return false
	}
	return string(raw) != "null"
}

func unmarshalJSONBytes(raw []byte, dst any) error {
	if !isPresentJSON(raw) {
		return nil
	}
	return json.Unmarshal(raw, dst)
}

func sortedMapKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
