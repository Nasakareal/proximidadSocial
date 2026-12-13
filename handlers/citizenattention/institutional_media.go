package citizenattention

import (
	"app/handlers/personal"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"os"
	"strings"
	"time"
)

func institutionalTextParts(text string) []string {
	var parts []string
	for len(text) > 0 {
		r := []rune(text)
		if len(r) <= 4000 {
			parts = append(parts, text)
			break
		}
		n := 4000
		if i := strings.LastIndex(string(r[:n]), "\n"); i > 0 {
			n = len([]rune(string(r[:n])[:i]))
		}
		parts = append(parts, string(r[:n]))
		text = strings.TrimLeft(string(r[n:]), "\n")
	}
	return parts
}
func sendInstitutionalText(ctx context.Context, phone, text string) result {
	res := result{State: "failed"}
	for _, part := range institutionalTextParts(text) {
		res = sendText(ctx, phone, part)
		if res.State != "accepted" {
			break
		}
	}
	return res
}
func sendInstitutionalAttachment(ctx context.Context, phone string, f personal.Attachment) result {
	v, id, token := os.Getenv("WHATSAPP_API_VERSION"), os.Getenv("WHATSAPP_PHONE_NUMBER_ID"), os.Getenv("WHATSAPP_ACCESS_TOKEN")
	if !digits.MatchString(phone) || !versionPattern.MatchString(v) || !idPattern.MatchString(id) || token == "" {
		return result{State: "failed"}
	}
	raw, e := base64.StdEncoding.DecodeString(f.Data)
	if e != nil || len(raw) == 0 || len(raw) > 2<<20 {
		return result{State: "failed"}
	}
	if http.DetectContentType(raw) != f.Mime {
		return result{State: "failed"}
	}
	kind := "document"
	if f.Mime == "image/jpeg" || f.Mime == "image/png" {
		kind = "image"
	} else if f.Mime != "application/pdf" {
		return result{State: "failed"}
	}
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	if e = w.WriteField("messaging_product", "whatsapp"); e != nil {
		return result{State: "failed"}
	}
	if e = w.WriteField("type", f.Mime); e != nil {
		return result{State: "failed"}
	}
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", `form-data; name="file"; filename="archivo"`)
	h.Set("Content-Type", f.Mime)
	part, e := w.CreatePart(h)
	if e != nil {
		return result{State: "failed"}
	}
	if _, e = part.Write(raw); e != nil {
		return result{State: "failed"}
	}
	if e = w.Close(); e != nil {
		return result{State: "failed"}
	}
	req, e := http.NewRequestWithContext(ctx, "POST", "https://graph.facebook.com/"+v+"/"+id+"/media", &body)
	if e != nil {
		return result{State: "failed"}
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", w.FormDataContentType())
	client := http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return errors.New("redirect refused") }}
	resp, e := client.Do(req)
	if e != nil {
		return result{State: "uncertain"}
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return result{State: "failed", HTTPStatus: resp.StatusCode}
	}
	var media struct {
		ID string `json:"id"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&media) != nil || !idPattern.MatchString(media.ID) {
		return result{State: "failed"}
	}
	payload := map[string]string{"id": media.ID}
	if kind == "document" {
		payload["filename"] = f.Name
	}
	return sendMessage(ctx, phone, map[string]any{"type": kind, kind: payload})
}
