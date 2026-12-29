package server

import (
	"net/http"
	"sort"
	"strings"
	"time"
)

// credits_fork.go — fork 自有简洁余额查询接口（GET /v1/credits，别名 GET /v1/balance）。
//
// 设计目标：给脚本、监控或外部仪表盘一个干净紧凑的余额 JSON，而不必解析 /status 里
// 大段的调度/限流/统计信息。直接读池内缓存余额（由定时余额刷新与请求回写维护），
// 不在 GET 请求里现场打上游查询，毫秒级返回。口径复用 /status 的 creditsSummary /
// todayCreditsUsed，与托盘显示保持一致。鉴权由路由上的 h.withAuth 完成。

type creditsAccountItem struct {
	UID             string  `json:"uid"`
	Nickname        string  `json:"nickname,omitempty"`
	Remark          string  `json:"remark,omitempty"`
	Group           string  `json:"group,omitempty"`
	Realm           string  `json:"realm"`
	Credits         int64   `json:"credits"`                   // 该号当前可用积分（禁用号为 0，与 /status 同口径）
	CreditsTotal    int64   `json:"credits_total"`             // 积分总额度（0 = 尚未知）
	CreditsExpiring int64   `json:"credits_expiring"`          // 即将过期窗口内的剩余积分
	EarliestExpiry  string  `json:"earliest_expiry,omitempty"` // 最早一批到期时间（RFC3339，无已知到期批次则省略）
	Disabled        bool    `json:"disabled"`
	Paused          bool    `json:"paused"`
	Cooling         bool    `json:"cooling"`
	AuthState       string  `json:"auth_state"`
	DailySpent      float64 `json:"daily_spent"` // 今日累计消耗积分
}

func (h *Handler) creditsBalance(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	realm := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("realm")))
	if realm != "" && realm != "cn" && realm != "global" {
		writeOpenAIError(w, http.StatusBadRequest, "invalid_request_error", "realm must be 'cn' or 'global'")
		return
	}

	available, snapshot, quota, byRealm := h.creditsSummary(realm)

	todayAll, todayByRealm := h.todayCreditsUsed()
	todayUsed := todayAll
	todayOut := todayByRealm
	if realm != "" {
		todayUsed = todayByRealm[realm]
		todayOut = map[string]float64{realm: todayByRealm[realm]}
	}

	items := make([]creditsAccountItem, 0)
	for _, st := range h.cfg.Pool.List() {
		rn := st.Realm
		if rn == "" {
			rn = "cn"
		}
		if realm != "" && rn != realm {
			continue
		}
		item := creditsAccountItem{
			UID:             st.UID,
			Nickname:        st.Nickname,
			Remark:          st.Remark,
			Group:           st.Group,
			Realm:           rn,
			Credits:         st.Credits,
			CreditsTotal:    st.CreditsTotal,
			CreditsExpiring: st.CreditsExpiring,
			Disabled:        st.Disabled,
			Paused:          st.Paused,
			Cooling:         st.Cooling,
			AuthState:       st.AuthState,
			DailySpent:      st.DailyCreditSpent,
		}
		if !st.CreditsEarliestExpiry.IsZero() {
			item.EarliestExpiry = st.CreditsEarliestExpiry.Format(time.RFC3339)
		}
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Credits != items[j].Credits {
			return items[i].Credits > items[j].Credits
		}
		return items[i].UID < items[j].UID
	})

	realmLabel := realm
	if realmLabel == "" {
		realmLabel = "all"
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"object":              "credits_balance",
		"realm":               realmLabel,
		"available":           available,
		"quota":               quota,
		"snapshot":            snapshot,
		"today_used":          todayUsed,
		"by_realm":            byRealm,
		"today_used_by_realm": todayOut,
		"accounts_count":      len(items),
		"accounts":            items,
	})
}
