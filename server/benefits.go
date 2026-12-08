package main

import (
	"net/http"
	"time"
)

type prize struct {
	Title string    `json:"title"`
	Date  time.Time `json:"date"`
}

func (a *api) draw(u *user, _ *data, _ http.ResponseWriter, _ *http.Request) (any, error) {
	if len(u.Prizes) > 0 {
		return u.Prizes[0], nil
	}
	if !a.demo {
		return nil, conflict("当前没有开放的抽奖活动")
	}
	won := prize{Title: "幸运奖 · 10 积分", Date: time.Now()}
	u.Prizes = append(u.Prizes, won)
	u.Points += 10
	return won, nil
}

func rewardList(_ http.ResponseWriter, _ *http.Request) (any, error) {
	return rewards, nil
}
