package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"unicode/utf8"

	"github.com/kikudesuyo/whichway/api/app/service"
)

type RouteSearchParams struct {
	From           string
	To             string
	PreferredLines []string
	ViaPatterns    []string
}

type RouteResp struct {
	Routes []service.UniqueRoute `json:"routes"`
}

type ErrorResp struct {
	Error string `json:"error"`
}

func HandleRoutes(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	params := RouteSearchParams{
		From:           r.URL.Query().Get("from"),
		To:             r.URL.Query().Get("to"),
		PreferredLines: r.URL.Query()["preferred_lines"],
		ViaPatterns:    r.URL.Query()["via_patterns"],
	}
	if params.From == "" || params.To == "" {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(ErrorResp{Error: "from と to クエリパラメータが必要です"})
		return
	}

	if err := validateParams(params); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(ErrorResp{Error: err.Error()})
		return
	}

	uniqueRoutes, err := service.Search(params.From, params.To, params.PreferredLines, params.ViaPatterns)
	if err != nil {
		fmt.Println("検索エラー:", err)
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(ErrorResp{Error: "ルートの検索に失敗しました"})
		return
	}

	_ = json.NewEncoder(w).Encode(RouteResp{Routes: uniqueRoutes})
}

// 経由パターン 1 つにつき検索先へ 1 回アクセスするため、件数を制限する。
const (
	maxViaPatterns    = 5
	maxPreferredLines = 10
	maxNameRunes      = 50
)

func validateParams(p RouteSearchParams) error {
	if len(p.ViaPatterns) > maxViaPatterns {
		return fmt.Errorf("経由駅は%d件まで指定できます", maxViaPatterns)
	}
	if len(p.PreferredLines) > maxPreferredLines {
		return fmt.Errorf("優先路線は%d件まで指定できます", maxPreferredLines)
	}
	values := append([]string{p.From, p.To}, p.ViaPatterns...)
	for _, v := range append(values, p.PreferredLines...) {
		if utf8.RuneCountInString(v) > maxNameRunes {
			return fmt.Errorf("駅名・路線名は%d文字以内で指定してください", maxNameRunes)
		}
	}
	return nil
}
