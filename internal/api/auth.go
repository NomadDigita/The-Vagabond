package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

type TelegramUser struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
}

var ErrInvalidInitData = errors.New("invalid telegram initData")

func VerifyTelegramInitData(initData string, botToken string, maxAge time.Duration) (TelegramUser, error) {
	if initData == "" || botToken == "" {
		return TelegramUser{}, ErrInvalidInitData
	}

	vals, err := url.ParseQuery(initData)
	if err != nil {
		return TelegramUser{}, ErrInvalidInitData
	}

	hashHex := vals.Get("hash")
	if hashHex == "" {
		return TelegramUser{}, ErrInvalidInitData
	}

	if maxAge > 0 {
		authDateStr := vals.Get("auth_date")
		authSec, err := strconv.ParseInt(authDateStr, 10, 64)
		if err != nil {
			return TelegramUser{}, ErrInvalidInitData
		}
		if time.Since(time.Unix(authSec, 0)) > maxAge {
			return TelegramUser{}, ErrInvalidInitData
		}
	}

	keys := make([]string, 0, len(vals))
	for k := range vals {
		if k == "hash" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+vals.Get(k))
	}
	dataCheckString := strings.Join(parts, "\n")

	secretHMAC := hmac.New(sha256.New, []byte("WebAppData"))
	secretHMAC.Write([]byte(botToken))
	secretKey := secretHMAC.Sum(nil)

	sigHMAC := hmac.New(sha256.New, secretKey)
	sigHMAC.Write([]byte(dataCheckString))
	expectedHex := hex.EncodeToString(sigHMAC.Sum(nil))

	if !hmac.Equal([]byte(strings.ToLower(hashHex)), []byte(strings.ToLower(expectedHex))) {
		return TelegramUser{}, ErrInvalidInitData
	}

	var u TelegramUser
	if rawUser := vals.Get("user"); rawUser != "" {
		if err := json.Unmarshal([]byte(rawUser), &u); err != nil {
			return TelegramUser{}, ErrInvalidInitData
		}
	}
	if u.ID == 0 {
		return TelegramUser{}, ErrInvalidInitData
	}
	return u, nil
}
