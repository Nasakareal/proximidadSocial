package personal

import (
	"app/models"
	"context"
	"go.laravel.com/db"
	"go.laravel.com/web"
	"strconv"
)

type RecordData struct {
	Fields   map[string]string `json:"fields"`
	FileName string            `json:"file_name"`
	FileMime string            `json:"file_mime"`
	FileSize int               `json:"file_size"`
}
type RecordForm struct {
	Fields   map[string]string `json:"fields"`
	File     *Attachment       `json:"file"`
	Revision int64             `json:"revision"`
}
type RecordRow struct {
	ID        int64      `json:"id"`
	RecordKey string     `json:"-"`
	Payload   string     `json:"-"`
	Revision  int64      `json:"revision"`
	Archived  bool       `json:"archived"`
	Created   string     `json:"created"`
	Data      RecordData `json:"data"`
}

func sectionContext(r *web.Request, more ...string) (*models.User, Section, int64, *web.Response) {
	sid, e := r.PathInt("section")
	s, ok := sectionByID(sid)
	if e != nil || !ok {
		return nil, Section{}, 0, failure(missing)
	}
	u, d := authorize(r, append([]string{"datos_sensibles", s.Permission}, more...)...)
	if d != nil {
		return nil, s, 0, d
	}
	id, e := idOf(r)
	if e != nil {
		return nil, s, 0, failure(e)
	}
	return u, s, id, nil
}
func aad(s Section, id int64, rk string) string {
	return "record:" + s.Table + ":" + strconv.FormatInt(id, 10) + ":" + rk
}
func Records(r *web.Request) *web.Response {
	u, s, id, d := sectionContext(r)
	if d != nil {
		return d
	}
	if _, e := find(r, id, false); e != nil {
		return failure(e)
	}
	k, e := key()
	if e != nil {
		return failure(e)
	}
	p, e := pageOf(r)
	if e != nil {
		return failure(e)
	}
	count, e := db.SelectOne[int](r, `SELECT COUNT(*) FROM `+s.Table+` WHERE personal_id=?`, id)
	if e != nil {
		return failure(e)
	}
	rows, e := db.Select[RecordRow](r, `SELECT id,record_key,payload,revision,(deleted_at IS NOT NULL) AS archived,DATE_FORMAT(created_at,'%Y-%m-%d %H:%i') AS created FROM `+s.Table+` WHERE personal_id=? ORDER BY deleted_at IS NOT NULL,id DESC LIMIT 25 OFFSET ?`, id, (p-1)*25)
	if e != nil {
		return failure(e)
	}
	for i := range rows {
		if e = unseal(k, aad(s, id, rows[i].RecordKey), rows[i].Payload, &rows[i].Data); e != nil {
			return failure(e)
		}
	}
	if e = audit(r, u, id, "consultar_"+s.Permission); e != nil {
		return failure(e)
	}
	return reply(map[string]any{"rows": rows, "count": count})
}
func RecordStore(r *web.Request) *web.Response  { return saveRecord(r, true) }
func RecordUpdate(r *web.Request) *web.Response { return saveRecord(r, false) }
func saveRecord(r *web.Request, creating bool) *web.Response {
	u, s, id, d := sectionContext(r, "editar")
	if d != nil {
		return d
	}
	var rid int64
	var e error
	if !creating {
		rid, e = r.PathInt("record")
		if e != nil || rid < 1 {
			return failure(missing)
		}
	}
	f, e := body[RecordForm](r, 4<<20)
	if e != nil {
		return failure(e)
	}
	m, ok := cleanFields(s.Fields, f.Fields)
	if !ok || !validateSection(s, m) {
		return failure(invalid)
	}
	n, e := validateFile(s, f.File)
	if e != nil {
		return failure(e)
	}
	if f.File != nil {
		ok, e := access(r, u.ID, "archivos")
		if e != nil {
			return failure(e)
		}
		if !ok {
			return failure(denied)
		}
	}
	k, e := key()
	if e != nil {
		return failure(e)
	}
	e = db.Transaction(r, func(ctx context.Context) error {
		perms := []string{"editar", "datos_sensibles", s.Permission}
		if f.File != nil {
			perms = append(perms, "archivos")
		}
		if e := recheck(ctx, u, perms...); e != nil {
			return e
		}
		parent, e := find(ctx, id, true)
		if e != nil {
			return e
		}
		if parent.Archived {
			return conflict
		}
		rk, e := recordKey()
		if e != nil {
			return e
		}
		data := RecordData{Fields: m}
		if !creating {
			old, e := db.SelectOne[RecordRow](ctx, `SELECT id,record_key,payload,revision,(deleted_at IS NOT NULL) AS archived FROM `+s.Table+` WHERE id=? AND personal_id=? FOR UPDATE`, rid, id)
			if e != nil {
				return e
			}
			if old.Archived || old.Revision != f.Revision {
				return conflict
			}
			rk = old.RecordKey
			if e = unseal(k, aad(s, id, rk), old.Payload, &data); e != nil {
				return e
			}
			data.Fields = m
		}
		var encrypted any
		if f.File != nil {
			data.FileName = f.File.Name
			data.FileMime = f.File.Mime
			data.FileSize = n
			v, e := seal(k, aad(s, id, rk)+":file", f.File)
			if e != nil {
				return e
			}
			encrypted = v
		}
		if s.File == "image" && data.FileName == "" {
			return invalid
		}
		p, e := seal(k, aad(s, id, rk), data)
		if e != nil {
			return e
		}
		if creating {
			res, e := db.Exec(ctx, `INSERT INTO `+s.Table+`(personal_id,record_key,payload,attachment) VALUES(?,?,?,?)`, id, rk, p, encrypted)
			if e != nil {
				return e
			}
			rid, e = res.LastInsertId()
			if e != nil {
				return e
			}
		} else {
			_, e = db.Exec(ctx, `UPDATE `+s.Table+` SET payload=?,attachment=COALESCE(?,attachment),revision=revision+1 WHERE id=? AND personal_id=?`, p, encrypted, rid, id)
			if e != nil {
				return e
			}
		}
		a := "editar_"
		if creating {
			a = "crear_"
		}
		return audit(ctx, u, id, a+s.Permission+"_"+strconv.FormatInt(rid, 10))
	})
	if e != nil {
		return failure(e)
	}
	return reply(map[string]int64{"id": rid})
}
func RecordArchive(r *web.Request) *web.Response {
	u, s, id, d := sectionContext(r, "editar", "archivar")
	if d != nil {
		return d
	}
	rid, e := r.PathInt("record")
	if e != nil || rid < 1 {
		return failure(missing)
	}
	f, e := body[ArchiveForm](r, 4096)
	if e != nil {
		return failure(e)
	}
	e = db.Transaction(r, func(ctx context.Context) error {
		if e := recheck(ctx, u, "editar", "archivar", "datos_sensibles", s.Permission); e != nil {
			return e
		}
		p, e := find(ctx, id, true)
		if e != nil {
			return e
		}
		if p.Archived {
			return conflict
		}
		rev, e := db.SelectOne[int64](ctx, `SELECT revision FROM `+s.Table+` WHERE id=? AND personal_id=? FOR UPDATE`, rid, id)
		if e != nil {
			return e
		}
		if rev != f.Revision {
			return conflict
		}
		_, e = db.Exec(ctx, `UPDATE `+s.Table+` SET deleted_at=IF(?,NOW(),NULL),revision=revision+1 WHERE id=? AND personal_id=?`, f.Archived, rid, id)
		if e != nil {
			return e
		}
		return audit(ctx, u, id, "archivo_"+s.Permission+"_"+strconv.FormatInt(rid, 10))
	})
	if e != nil {
		return failure(e)
	}
	return reply(map[string]bool{"ok": true})
}
func File(r *web.Request) *web.Response {
	u, s, id, d := sectionContext(r, "archivos")
	if d != nil {
		return d
	}
	rid, e := r.PathInt("record")
	if e != nil || rid < 1 || s.File == "" {
		return failure(missing)
	}
	if _, e = find(r, id, false); e != nil {
		return failure(e)
	}
	k, e := key()
	if e != nil {
		return failure(e)
	}
	row, e := db.SelectOne[struct {
		RecordKey  string
		Attachment string
	}](r, `SELECT record_key,attachment FROM `+s.Table+` WHERE id=? AND personal_id=? AND attachment IS NOT NULL`, rid, id)
	if e != nil {
		return failure(e)
	}
	var f Attachment
	if e = unseal(k, aad(s, id, row.RecordKey)+":file", row.Attachment, &f); e != nil {
		return failure(e)
	}
	if e = audit(r, u, id, "descargar_"+s.Permission+"_"+strconv.FormatInt(rid, 10)); e != nil {
		return failure(e)
	}
	return reply(f)
}
