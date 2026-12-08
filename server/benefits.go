package main

import (
	"crypto/sha256"
	"net/http"
	"slices"
	"strings"
	"time"
)

type prize struct {
	Title string    `json:"title"`
	Day   string    `json:"day,omitempty"`
	Date  time.Time `json:"date"`
	Slot  int       `json:"slot,omitempty"`
}

type drawResult struct {
	prize
	AlreadyDrawn bool  `json:"alreadyDrawn"`
	Prize        prize `json:"prize"`
}

func (a *api) draw(u *user, _ *data, _ http.ResponseWriter, _ *http.Request) (any, error) {
	day := today()
	cst := time.FixedZone("CST", 8*60*60)
	for _, existing := range u.Prizes {
		if existing.Day == day || existing.Date.In(cst).Format("2006-01-02") == day {
			return drawResult{prize: existing, AlreadyDrawn: true, Prize: existing}, nil
		}
	}
	if !a.demo {
		return nil, conflict("当前没有开放的抽奖活动")
	}
	sum := sha256.Sum256([]byte(u.ID + ":" + day))
	slot := int(sum[0]) % 6
	now := time.Now()
	var won prize
	switch slot {
	case 0:
		won = prize{Title: "每日幸运奖 · 10 积分", Day: day, Date: now, Slot: 0}
		u.Points += 10
	case 1:
		won = prize{Title: "新人礼券 · 满59减5", Day: day, Date: now, Slot: 1}
		u.Coupons = append(u.Coupons, coupon{ID: "draw-" + day + "-500", Title: "抽奖礼券 · 满59减5", Amount: 500, Minimum: 5900})
	case 2:
		won = prize{Title: "果粉福利 · 20 积分", Day: day, Date: now, Slot: 2}
		u.Points += 20
	case 3:
		won = prize{Title: "鲜果满减 · 满99减10", Day: day, Date: now, Slot: 3}
		u.Coupons = append(u.Coupons, coupon{ID: "draw-" + day + "-1000", Title: "抽奖礼券 · 满99减10", Amount: 1000, Minimum: 9900})
	case 4:
		won = prize{Title: "超级好运 · 30 积分", Day: day, Date: now, Slot: 4}
		u.Points += 30
	default:
		won = prize{Title: "会员专享 · 满59减5", Day: day, Date: now, Slot: 5}
		u.Coupons = append(u.Coupons, coupon{ID: "draw-" + day + "-vip", Title: "会员专享 · 满59减5", Amount: 500, Minimum: 5900})
	}
	u.Prizes = append(u.Prizes, won)
	return drawResult{prize: won, AlreadyDrawn: false, Prize: won}, nil
}

func campaignExpired(endsAt string, now time.Time) bool {
	s := strings.TrimSpace(endsAt)
	if s == "" {
		return false
	}
	cst := time.FixedZone("CST", 8*60*60)
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return now.After(t)
	}
	if t, err := time.ParseInLocation("2006-01-02 15:04:05", s, cst); err == nil {
		return now.After(t)
	}
	if t, err := time.ParseInLocation("2006-01-02 15:04", s, cst); err == nil {
		return now.After(t)
	}
	if t, err := time.ParseInLocation("2006-01-02", s, cst); err == nil {
		return !now.Before(t.Add(24 * time.Hour))
	}
	return false
}

func (a *api) rewardList(_ http.ResponseWriter, _ *http.Request) (any, error) {
	return a.store.run(false, func(d *data) (any, error) {
		return slices.Clone(d.Rewards), nil
	})
}

type campaignView struct {
	campaign
	ProductName string `json:"productName"`
	Image       string `json:"image"`
	Origin      string `json:"origin"`
	SKULabel    string `json:"skuLabel"`
	Stock       int    `json:"stock"`
}

func (a *api) listCampaigns(_ http.ResponseWriter, r *http.Request) (any, error) {
	kind := r.URL.Query().Get("kind")
	return a.store.run(false, func(d *data) (any, error) {
		now := time.Now()
		out := make([]campaignView, 0)
		for _, c := range d.Campaigns {
			if !c.Active || campaignExpired(c.EndsAt, now) {
				continue
			}
			if kind != "" && c.Kind != kind {
				continue
			}
			p, s, ok := d.findSKU(c.SKUID)
			if !ok || !p.OnSale {
				continue
			}
			out = append(out, campaignView{
				campaign:    c,
				ProductName: p.Name,
				Image:       p.Image,
				Origin:      p.Origin,
				SKULabel:    s.Label,
				Stock:       d.Stock[s.ID],
			})
		}
		return out, nil
	})
}

func (a *api) listGroups(_ http.ResponseWriter, _ *http.Request) (any, error) {
	return a.store.run(false, func(d *data) (any, error) {
		if len(d.Groups) == 0 {
			return []groupSession{}, nil
		}
		out := slices.Clone(d.Groups)
		slices.SortFunc(out, func(a, b groupSession) int { return b.CreatedAt.Compare(a.CreatedAt) })
		return out, nil
	})
}

func joinOrCreateGroup(u *user, d *data, w http.ResponseWriter, r *http.Request) (any, error) {
	var req struct {
		CampaignID string `json:"campaignId"`
		GroupID    string `json:"groupId"`
	}
	if err := input(w, r, &req); err != nil {
		return nil, err
	}
	now := time.Now()
	memberName := u.Name
	if memberName == "" {
		memberName = "微信用户"
	}
	if req.GroupID != "" {
		idx := slices.IndexFunc(d.Groups, func(g groupSession) bool { return g.ID == req.GroupID })
		if idx < 0 {
			return nil, missing("拼团不存在")
		}
		g := &d.Groups[idx]
		if g.Status != "open" {
			return nil, conflict("该拼团已满员")
		}
		if c, ok := d.findCampaign(g.CampaignID); !ok || !c.Active || campaignExpired(c.EndsAt, now) {
			return nil, conflict("拼团活动已结束")
		}
		legacy := len(g.MemberIDs) == 0 && len(g.Members) > 0
		var alreadyJoined bool
		if legacy {
			alreadyJoined = slices.Contains(g.Members, memberName)
		} else {
			alreadyJoined = slices.Contains(g.MemberIDs, u.ID)
		}
		if !alreadyJoined {
			g.Members = append(g.Members, memberName)
			if !legacy {
				g.MemberIDs = append(g.MemberIDs, u.ID)
			}
		}
		if len(g.Members) >= g.TargetSize {
			g.Status = "completed"
		}
		return *g, nil
	}
	c, ok := d.findCampaign(req.CampaignID)
	if !ok || !c.Active || c.Kind != "group" || campaignExpired(c.EndsAt, now) {
		return nil, missing("拼团活动不存在或已结束")
	}
	p, _, ok := d.findSKU(c.SKUID)
	if !ok || !p.OnSale {
		return nil, conflict("活动商品已下架")
	}
	target := c.TargetSize
	if target < 2 {
		target = 2
	}
	g := groupSession{
		ID: id()[:12], CampaignID: c.ID, ProductID: p.ID, SKUID: c.SKUID,
		ProductName: p.Name, Image: p.Image, Price: c.Price,
		LeaderName: memberName, TargetSize: target,
		Members: []string{memberName}, MemberIDs: []string{u.ID},
		Status: "open", CreatedAt: now,
	}
	d.Groups = append(d.Groups, g)
	return g, nil
}
