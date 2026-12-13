package citizenattention

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"go.laravel.com/db"
	"go.laravel.com/web"
	"io"
	"log"
	"os"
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
	Submitted    bool
}

func receiveOne(ctx context.Context, k []byte, m incoming) error {
	now := time.Now().Unix()
	ts, valid := m.valid(now)
	if !valid {
		return nil
	}
	if handled, err := receiveInstitutional(ctx, m, ts, now); handled || err != nil {
		return err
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
		if _, e := db.Exec(ctx, `INSERT INTO citizen_contacts(contact_hash) VALUES (?) ON DUPLICATE KEY UPDATE contact_hash=contact_hash`, h); e != nil {
			return e
		}
		pref, e := db.SelectOne[int](ctx, `SELECT auto_opt_out FROM citizen_contacts WHERE contact_hash=? FOR UPDATE`, h)
		if e != nil {
			return e
		}
		exists, e := db.SelectOne[int](ctx, `SELECT COUNT(*) FROM citizen_messages WHERE external_id=?`, m.ID)
		if e != nil || exists > 0 {
			return e
		}
		rows, e := db.Select[contact](ctx, `SELECT id,last_inbound,last_menu,auto_opt_out,submitted,status,COALESCE(assigned_user_id,0) AS assigned FROM citizen_conversations WHERE contact_hash=? ORDER BY (status<>'cerrada') DESC,id DESC LIMIT 1 FOR UPDATE`, h)
		if e != nil {
			return e
		}
		var c contact
		if len(rows) > 0 {
			c = rows[0]
		}
		if ts < c.LastInbound {
			if c.ID == 0 {
				return nil
			}
			p, err := seal(k, h+":message", text)
			if err != nil {
				return err
			}
			_, err = db.Exec(ctx, `INSERT INTO citizen_messages(conversation_id,external_id,direction,kind,payload,state,occurred) VALUES (?,?,'in',?,?,'received',?)`, c.ID, m.ID, kind, p, ts)
			return err
		}
		optOut, restart := pref != 0, false
		if canSend(ts, now) {
			optOut, restart = contactPreference(pref != 0 || c.AutoOptOut, text, kind)
		}
		if optOut != (pref != 0) {
			if _, e = db.Exec(ctx, `UPDATE citizen_contacts SET auto_opt_out=? WHERE contact_hash=?`, optOut, h); e != nil {
				return e
			}
		}
		if c.ID == 0 || c.Status == "cerrada" {
			res, err := db.Exec(ctx, `INSERT INTO citizen_conversations(contact_hash,phone_payload,auto_opt_out,submitted) VALUES (?,?,?,FALSE)`, h, phone, optOut)
			if err != nil {
				return err
			}
			id, err := res.LastInsertId()
			if err != nil {
				return err
			}
			c = contact{ID: id, Status: "nueva"}
		}
		c.AutoOptOut = optOut
		p, e := seal(k, h+":message", text)
		if e != nil {
			return e
		}
		if _, e = db.Exec(ctx, `INSERT INTO citizen_messages(conversation_id,external_id,direction,kind,payload,state,occurred) VALUES (?,?,'in',?,?,'received',?)`, c.ID, m.ID, kind, p, ts); e != nil {
			return e
		}
		if _, e = db.Exec(ctx, `UPDATE citizen_conversations SET last_inbound=?,auto_opt_out=?,updated_at=NOW() WHERE id=?`, ts, optOut, c.ID); e != nil {
			return e
		}
		lastOut, e := db.SelectOne[string](ctx, `SELECT COALESCE((SELECT CASE WHEN state='accepted' THEN kind WHEN state='failed' THEN 'failed' ELSE 'unconfirmed' END FROM citizen_messages WHERE conversation_id=? AND direction='out' ORDER BY id DESC LIMIT 1),'')`, c.ID)
		if e != nil {
			return e
		}
		if restart {
			lastOut = ""
		}
		conversationID = c.ID
		action = nextBot(botState{LastInbound: c.LastInbound, LastMenu: c.LastMenu, Assigned: c.Assigned, Status: c.Status, LastOut: lastOut, OptOut: c.AutoOptOut, Enabled: autoMenu(), Submitted: c.Submitted}, text, kind, selection, ts, now)
		if action.Kind == "" {
			return nil
		}
		if action.Submit {
			if _, e = db.Exec(ctx, `UPDATE citizen_conversations SET submitted=TRUE WHERE id=?`, c.ID); e != nil {
				return e
			}
			action.Text += fmt.Sprintf("\nFolio de atención: AC-%08d", c.ID)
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
		} else if action.Kind == "bot_confirm" {
			res = sendConfirmation(ctx, m.From)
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
