package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func TestHealthReadyCatalogAndSeasons(t *testing.T) {
	srv := NewServer(nil, nil, "", true)
	h := srv.Handler()

	for _, path := range []string{"/healthz", "/readyz", "/metrics", "/api/v1/content/catalog", "/api/v1/seasons/current", "/api/v1/player/overview", "/api/v1/world/map", "/api/v1/fleet/roster"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d: %s", path, rec.Code, rec.Body.String())
		}
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/content/roll-gear?seed=777", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST roll-gear returned %d", rec.Code)
	}
	var rolled map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &rolled); err != nil {
		t.Fatalf("invalid json from roll-gear: %v", err)
	}
	if rolled["name"] == "" {
		t.Fatal("expected procedural item name")
	}
}

func TestVerifyTelegramInitData(t *testing.T) {
	botToken := "123456:TEST_TOKEN"
	authDate := fmt.Sprintf("%d", time.Now().Unix())
	userJSON := `{"id":998877,"username":"nomad","first_name":"Nomad"}`

	vals := url.Values{}
	vals.Set("auth_date", authDate)
	vals.Set("query_id", "AAHdF6IQAAAAAN0XohDhrOrc")
	vals.Set("user", userJSON)

	dataCheck := fmt.Sprintf("auth_date=%s\nquery_id=%s\nuser=%s", authDate, vals.Get("query_id"), userJSON)
	secretMAC := hmac.New(sha256.New, []byte("WebAppData"))
	secretMAC.Write([]byte(botToken))
	sigMAC := hmac.New(sha256.New, secretMAC.Sum(nil))
	sigMAC.Write([]byte(dataCheck))
	vals.Set("hash", hex.EncodeToString(sigMAC.Sum(nil)))

	u, err := VerifyTelegramInitData(vals.Encode(), botToken, time.Hour)
	if err != nil {
		t.Fatalf("expected valid initData, got err: %v", err)
	}
	if u.ID != 998877 || u.Username != "nomad" {
		t.Fatalf("unexpected user: %+v", u)
	}

	if _, err := VerifyTelegramInitData(vals.Encode()+"&tamper=1", botToken, time.Hour); err == nil {
		t.Fatal("expected tampered initData to fail")
	}
}
