package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func call(t *testing.T, method, secret, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, "/webhook", strings.NewReader(body))
	if secret != "" {
		req.Header.Set("X-Telegram-Bot-Api-Secret-Token", secret)
	}
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, req)
	return rec
}

func setup() { getenv = func(k string) string { return map[string]string{"WEBHOOK_SECRET": "s3"}[k] } }

func TestStartReplies(t *testing.T) {
	setup()
	for _, text := range []string{"/start", "/start payload", "/start@my_bot", "/START"} {
		rec := call(t, http.MethodPost, "s3", `{"message":{"chat":{"id":42},"text":"`+text+`"}}`)
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"method":"sendMessage"`) ||
			!strings.Contains(rec.Body.String(), `"chat_id":42`) {
			t.Fatalf("%q: %d %s", text, rec.Code, rec.Body.String())
		}
	}
}

func TestOtherMessagesIgnored(t *testing.T) {
	setup()
	for _, body := range []string{`{"message":{"chat":{"id":1},"text":"سلام"}}`, `{"edited_message":{}}`, `{bad json`, ``} {
		rec := call(t, http.MethodPost, "s3", body)
		if rec.Code != 200 || rec.Body.Len() != 0 {
			t.Fatalf("%q: %d %q", body, rec.Code, rec.Body.String())
		}
	}
}

func TestSecurity(t *testing.T) {
	setup()
	if c := call(t, http.MethodPost, "wrong", `{}`).Code; c != 401 {
		t.Fatalf("wrong secret: %d", c)
	}
	if c := call(t, http.MethodPost, "", `{}`).Code; c != 401 {
		t.Fatalf("no secret: %d", c)
	}
	if c := call(t, http.MethodGet, "s3", ``).Code; c != 405 {
		t.Fatalf("GET: %d", c)
	}
	getenv = func(string) string { return "" } // secret تنظیم نشده: بسته می‌ماند
	if c := call(t, http.MethodPost, "x", `{}`).Code; c != 500 {
		t.Fatalf("unconfigured: %d", c)
	}
}
