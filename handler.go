package main

import (
	"crypto/subtle"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

// getenv در main_worker.go (Cloudflare) و main_local.go (اجرای عادی) مقداردهی می‌شود.
var getenv = func(string) string { return "" }

const welcomeText = "سلام! 👋\nربات روی Cloudflare Workers با Go و Webhook کار می‌کند."

type update struct {
	Message *struct {
		Chat struct {
			ID int64 `json:"id"`
		} `json:"chat"`
		Text string `json:"text"`
	} `json:"message"`
}

// جواب مستقیم به Webhook: تلگرام همین JSON را به‌عنوان sendMessage اجرا می‌کند؛
// پس توکن ربات داخل Worker لازم نیست.
type sendMessage struct {
	Method string `json:"method"`
	ChatID int64  `json:"chat_id"`
	Text   string `json:"text"`
}

func isStart(text string) bool {
	cmd, _, _ := strings.Cut(strings.TrimSpace(text), " ")
	cmd, _, _ = strings.Cut(cmd, "@")
	return strings.EqualFold(cmd, "/start")
}

func webhookHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	secret := getenv("WEBHOOK_SECRET")
	if secret == "" {
		http.Error(w, "not configured", http.StatusInternalServerError)
		return
	}
	got := r.Header.Get("X-Telegram-Bot-Api-Secret-Token")
	if subtle.ConstantTimeCompare([]byte(got), []byte(secret)) != 1 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		w.WriteHeader(http.StatusOK)
		return
	}
	var u update
	if err := json.Unmarshal(body, &u); err != nil || u.Message == nil || !isStart(u.Message.Text) {
		w.WriteHeader(http.StatusOK) // غیر از /start: بی‌صدا نادیده بگیر
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(sendMessage{Method: "sendMessage", ChatID: u.Message.Chat.ID, Text: welcomeText})
}

func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/webhook", webhookHandler)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("ok")) })
	return mux
}
