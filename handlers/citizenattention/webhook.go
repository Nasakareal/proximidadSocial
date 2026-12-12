package citizenattention

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"go.laravel.com/db"
	"go.laravel.com/web"
	"io"
	"log"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

func Verify(r *web.Request) *web.Response {
	q := r.URL.Query()
	token := os.Getenv("WHATSAPP_VERIFY_TOKEN")
	challenge := q.Get("hub.challenge")
	if token == "" || q.Get("hub.mode") != "subscribe" || subtle.ConstantTimeCompare([]byte(token), []byte(q.Get("hub.verify_token"))) != 1 || challenge == "" || len(challenge) > 256 {
		return web.Abort(403)
	}
	return web.Text(challenge).WithHeader("Cache-Control", "no-store")
}
func Receive(r *web.Request) *web.Response {
	if !enabled() || !configured() {
		return web.Abort(503)
	}
	raw, e := io.ReadAll(io.LimitReader(r.Body, 2<<20+1))
	if e != nil || len(raw) > 2<<20 {
		return web.Abort(413)
	}
	if !signatureOK(os.Getenv("WHATSAPP_APP_SECRET"), r.Header.Get("X-Hub-Signature-256"), raw) {
		return web.Abort(403)
	}
	var env envelope
	if json.Unmarshal(raw, &env) != nil {
		return web.Abort(400)
	}
	if env.Object != "whatsapp_business_account" {
		return web.Text("OK")
	}
	k, e := key()
	if e != nil {
		return web.Abort(503)
	}
	for _, entry := range env.Entry {
		if entry.ID != os.Getenv("WHATSAPP_BUSINESS_ACCOUNT_ID") {
			continue
		}
		for _, change := range entry.Changes {
			if change.Field != "messages" || change.Value.Metadata.PhoneID != os.Getenv("WHATSAPP_PHONE_NUMBER_ID") {
				continue
			}
			for _, msg := range change.Value.Messages {
				if e = receiveOne(r, k, msg); e != nil {
					log.Print("whatsapp: inbound processing failed")
					return web.Abort(503)
				}
			}
		}
	}
	return web.Text("OK")
}

type contact struct {
	ID           int64
	LastInbound  int64
	LastMenu     int64
	Status       string
	Assigned     int64
	ContactHash  string
	PhonePayload string
	AutoOptOut   bool
}

func receiveOne(ctx context.Context, k []byte, m incoming) error {
	now := time.Now().Unix()
	ts, valid := m.valid(now)
	if !valid || staffNumber(m.From) {
		return nil
	}
	h := contactHash(k, m.From)
	phone, e := seal(k, h+":phone", m.From)
	if e != nil {
		return e
	}
	text, kind, selection := incomingContent(m)
	if !utf8.ValidString(text) || utf8.RuneCountInString(text) > 16000 {
		return errors.New("invalid message")
	}
	var outID, conversationID int64
	var action botAction
	e = db.Transaction(ctx, func(ctx context.Context) error {
		if _, e := db.Exec(ctx, `INSERT INTO citizen_conversations(contact_hash,phone_payload) VALUES (?,?) ON DUPLICATE KEY UPDATE id=id`, h, phone); e != nil {
			return e
		}
		c, e := db.SelectOne[contact](ctx, `SELECT id,last_inbound,last_menu,auto_opt_out,status,COALESCE(assigned_user_id,0) AS assigned FROM citizen_conversations WHERE contact_hash=? FOR UPDATE`, h)
		if e != nil {
			return e
		}
		exists, e := db.SelectOne[int](ctx, `SELECT COUNT(*) FROM citizen_messages WHERE external_id=?`, m.ID)
		if e != nil {
			return e
		}
		if exists > 0 {
			return nil
		}
		p, e := seal(k, h+":message", text)
		if e != nil {
			return e
		}
		if _, e = db.Exec(ctx, `INSERT INTO citizen_messages(conversation_id,external_id,direction,kind,payload,state,occurred) VALUES (?,?,'in',?,?,'received',?)`, c.ID, m.ID, kind, p, ts); e != nil {
			return e
		}
		if strings.EqualFold(strings.TrimSpace(text), "ALTO") {
			_, e = db.Exec(ctx, `UPDATE citizen_conversations SET auto_opt_out=1 WHERE id=?`, c.ID)
			return e
		}
		if ts < c.LastInbound {
			return nil
		}
		if _, e = db.Exec(ctx, `UPDATE citizen_conversations SET last_inbound=?,assigned_user_id=IF(status='cerrada',NULL,assigned_user_id),last_menu=IF(status='cerrada',0,last_menu),status=IF(status='cerrada','nueva',status),updated_at=NOW() WHERE id=?`, ts, c.ID); e != nil {
			return e
		}
		lastOut, e := db.SelectOne[string](ctx, `SELECT COALESCE((SELECT CASE WHEN state='accepted' THEN kind WHEN state='failed' THEN 'failed' ELSE 'unconfirmed' END FROM citizen_messages WHERE conversation_id=? AND direction='out' ORDER BY id DESC LIMIT 1),'')`, c.ID)
		if e != nil {
			return e
		}
		conversationID = c.ID
		action = nextBot(botState{LastInbound: c.LastInbound, LastMenu: c.LastMenu, Assigned: c.Assigned, Status: c.Status, LastOut: lastOut, OptOut: c.AutoOptOut, Enabled: autoMenu()}, text, kind, selection, ts, now)
		if action.Kind == "" {
			return nil
		}
		if action.Category != "" {
			if _, e = db.Exec(ctx, `UPDATE citizen_conversations SET category=? WHERE id=?`, action.Category, c.ID); e != nil {
				return e
			}
		}
		p, e = seal(k, h+":message", action.Text)
		if e != nil {
			return e
		}
		res, e := db.Exec(ctx, `INSERT INTO citizen_messages(conversation_id,direction,kind,payload,state,occurred) VALUES (?,'out',?,?,'pending',?)`, c.ID, action.Kind, p, now)
		if e != nil {
			return e
		}
		outID, e = res.LastInsertId()
		if e != nil {
			return e
		}
		return nil
	})
	if e != nil {
		return e
	}
	if outID > 0 {
		var res result
		if action.Kind == "menu" {
			res = sendMenu(ctx, m.From)
		} else {
			res = sendText(ctx, m.From, action.Text)
		}
		if e := markSent(ctx, outID, res); e != nil {
			return e
		}
		if action.Kind == "menu" && res.State == "accepted" {
			_, e := db.Exec(ctx, `UPDATE citizen_conversations SET last_menu=GREATEST(last_menu,?) WHERE id=? AND status='nueva' AND assigned_user_id IS NULL`, now, conversationID)
			return e
		}
		return nil
	}
	return nil
}
func markSent(ctx context.Context, id int64, res result) error {
	var ext any
	if res.ID != "" {
		ext = res.ID
	}
	_, e := db.Exec(ctx, `UPDATE citizen_messages SET state=?,external_id=? WHERE id=? AND state='pending'`, res.State, ext, id)
	return e
}
