package citizenattention

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var digits = regexp.MustCompile(`^[0-9]{7,15}$`)
var versionPattern = regexp.MustCompile(`^v[0-9]+\.[0-9]+$`)
var idPattern = regexp.MustCompile(`^[0-9]+$`)
var messageID = regexp.MustCompile(`^[A-Za-z0-9_.=+/-]{1,255}$`)

func signatureOK(secret, signature string, body []byte) bool {
	if secret == "" || !strings.HasPrefix(signature, "sha256=") {
		return false
	}
	given, e := hex.DecodeString(strings.TrimPrefix(signature, "sha256="))
	if e != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hmac.Equal(given, mac.Sum(nil))
}
func contactHash(k []byte, phone string) string {
	mac := hmac.New(sha256.New, k)
	mac.Write([]byte("citizen-contact:" + phone))
	return hex.EncodeToString(mac.Sum(nil))
}
func staffIdentity(s string) string {
	s = strings.TrimPrefix(strings.TrimSpace(s), "+")
	if len(s) == 13 && strings.HasPrefix(s, "521") {
		return "52" + s[3:]
	}
	return s
}
func staffNumber(phone string) bool {
	for _, s := range strings.Split(os.Getenv("WHATSAPP_STAFF_NUMBERS"), ",") {
		if staffIdentity(s) == staffIdentity(phone) {
			return true
		}
	}
	return false
}
func canSend(last, now int64) bool { return last > 0 && last <= now && now-last < 24*60*60 }
func configured() bool {
	_, e := key()
	return e == nil && os.Getenv("WHATSAPP_APP_SECRET") != "" && os.Getenv("WHATSAPP_VERIFY_TOKEN") != "" && os.Getenv("WHATSAPP_ACCESS_TOKEN") != "" && versionPattern.MatchString(os.Getenv("WHATSAPP_API_VERSION")) && idPattern.MatchString(os.Getenv("WHATSAPP_PHONE_NUMBER_ID")) && idPattern.MatchString(os.Getenv("WHATSAPP_BUSINESS_ACCOUNT_ID"))
}
func enabled() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("WHATSAPP_INBOX_ENABLED")), "true")
}
func autoMenu() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("WHATSAPP_AUTO_MENU")), "true")
}

type incoming struct {
	ID        string `json:"id"`
	From      string `json:"from"`
	Timestamp string `json:"timestamp"`
	Type      string `json:"type"`
	Text      struct {
		Body string `json:"body"`
	} `json:"text"`
	Interactive struct {
		Type      string `json:"type"`
		ListReply struct {
			ID string `json:"id"`
		} `json:"list_reply"`
		ButtonReply struct {
			ID string `json:"id"`
		} `json:"button_reply"`
	} `json:"interactive"`
}

func (m incoming) valid(now int64) (int64, bool) {
	t, e := strconv.ParseInt(m.Timestamp, 10, 64)
	return t, e == nil && t > 0 && t <= now && digits.MatchString(m.From) && messageID.MatchString(m.ID)
}

type envelope struct {
	Object string `json:"object"`
	Entry  []struct {
		ID      string `json:"id"`
		Changes []struct {
			Field string `json:"field"`
			Value struct {
				Metadata struct {
					PhoneID string `json:"phone_number_id"`
				} `json:"metadata"`
				Messages []incoming `json:"messages"`
			} `json:"value"`
		} `json:"changes"`
	} `json:"entry"`
}

type result struct {
	ID         string
	State      string
	HTTPStatus int
	ErrorCode  int
}

func sendText(ctx context.Context, phone, text string) result {
	return sendMessage(ctx, phone, map[string]any{"type": "text", "text": map[string]any{"body": text, "preview_url": false}})
}
func sendMenu(ctx context.Context, phone string) result {
	res := sendMessage(ctx, phone, menuPayload())
	if res.State == "failed" && res.HTTPStatus == 400 && (res.ErrorCode == 100 || res.ErrorCode == 131009) {
		log.Print("whatsapp: interactive menu rejected; using text menu")
		return sendText(ctx, phone, menu)
	}
	return res
}
func sendConfirmation(ctx context.Context, phone string) result {
	res := sendMessage(ctx, phone, confirmationPayload())
	if res.State == "failed" && res.HTTPStatus == 400 && (res.ErrorCode == 100 || res.ErrorCode == 131009) {
		return sendText(ctx, phone, confirmPrompt)
	}
	return res
}
func sendMessage(ctx context.Context, phone string, payload map[string]any) result {
	v, id := os.Getenv("WHATSAPP_API_VERSION"), os.Getenv("WHATSAPP_PHONE_NUMBER_ID")
	if !digits.MatchString(phone) || !versionPattern.MatchString(v) || !idPattern.MatchString(id) || os.Getenv("WHATSAPP_ACCESS_TOKEN") == "" {
		return result{State: "failed"}
	}
	payload["messaging_product"] = "whatsapp"
	payload["recipient_type"] = "individual"
	payload["to"] = phone
	body, e := json.Marshal(payload)
	if e != nil {
		return result{State: "failed"}
	}
	req, e := http.NewRequestWithContext(ctx, "POST", "https://graph.facebook.com/"+v+"/"+id+"/messages", bytes.NewReader(body))
	if e != nil {
		return result{State: "failed"}
	}
	req.Header.Set("Authorization", "Bearer "+os.Getenv("WHATSAPP_ACCESS_TOKEN"))
	req.Header.Set("Content-Type", "application/json")
	c := http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return errors.New("redirect refused") }}
	res, e := c.Do(req)
	if e != nil {
		log.Print("whatsapp: send request failed or timed out")
		return result{State: "uncertain"}
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		var meta struct {
			Error struct {
				Code    int `json:"code"`
				Subcode int `json:"error_subcode"`
			} `json:"error"`
		}
		_ = json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&meta)
		log.Printf("whatsapp: send rejected HTTP=%d code=%d subcode=%d", res.StatusCode, meta.Error.Code, meta.Error.Subcode)
		state := "failed"
		if res.StatusCode >= 500 {
			state = "uncertain"
		}
		return result{State: state, HTTPStatus: res.StatusCode, ErrorCode: meta.Error.Code}
	}
	var out struct {
		Messages []struct {
			ID string `json:"id"`
		} `json:"messages"`
	}
	if json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&out) != nil || len(out.Messages) != 1 || !messageID.MatchString(out.Messages[0].ID) {
		return result{State: "uncertain"}
	}
	return result{ID: out.Messages[0].ID, State: "accepted"}
}
