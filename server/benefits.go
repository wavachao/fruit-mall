package main

import (
	"net/http"
	"slices"
	"time"
)

type prize struct {
	Title string    `json:"title"`
	Day   string    `json:"day,omitempty"`
	Date  time.Time `json:"date"`
}

func (a *api) draw(u *user, _ *data, _ http.ResponseWriter, _ *http.Request) (any, error) {
	day := today()
	for _, existing := range u.Prizes {
		if existing.Day == day || existing.Date.In(time.FixedZone("CST", 8*60*60)).Format("2006-01-02") == day {
			return existing, nil
		}
	}
	if !a.demo {
		return nil, conflict("当前没有开放的抽奖活动")
	}
	won := prize{Title: "幸运奖 · 10 积分", Day: day, Date: time.Now()}
	u.Prizes = append(u.Prizes, won)
	u.Points += 10
	return won, nil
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
		out := make([]campaignView, 0)
		for _, c := range d.Campaigns {
			if !c.Active {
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
	if req.GroupID != "" {
		idx := slices.IndexFunc(d.Groups, func(g groupSession) bool { return g.ID == req.GroupID })
		if idx < 0 {
			return nil, missing("拼团不存在")
		}
		g := &d.Groups[idx]
		if g.Status != "open" {
			return nil, conflict("该拼团已满员")
		}
		if !slices.Contains(g.Members, u.Name) {
			g.Members = append(g.Members, u.Name)
		}
		if len(g.Members) >= g.TargetSize {
			g.Status = "completed"
		}
		return *g, nil
	}
	c, ok := d.findCampaign(req.CampaignID)
	if !ok || !c.Active || c.Kind != "group" {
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
	leader := u.Name
	if leader == "" {
		leader = "微信用户"
	}
	g := groupSession{
		ID: id()[:12], CampaignID: c.ID, ProductID: p.ID, SKUID: c.SKUID,
		ProductName: p.Name, Image: p.Image, Price: c.Price,
		LeaderName: leader, TargetSize: target, Members: []string{leader},
		Status: "open", CreatedAt: time.Now(),
	}
	d.Groups = append(d.Groups, g)
	return g, nil
}
