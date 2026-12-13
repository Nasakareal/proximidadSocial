package patrullas

import (
	"bytes"
	"context"
	"encoding/base64"
	"go.laravel.com/db"
	"go.laravel.com/web"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"strings"
	"unicode/utf8"
)

const maxFile = 2 << 20
const maxPhotos = 20

type Attachment struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
	Mime string `json:"mime"`
	Data string `json:"data"`
}

func (f *Attachment) validate() error {
	if f.Kind != "foto" && f.Kind != "galeria" && f.Kind != "resguardo" {
		return invalid
	}
	if f.Name == "" || !utf8.ValidString(f.Name) || len(f.Name) > 240 || strings.ContainsAny(f.Name, "/\\\r\n\x00") || len(f.Data) > base64.StdEncoding.EncodedLen(maxFile) {
		return invalid
	}
	b, e := base64.StdEncoding.DecodeString(f.Data)
	if e != nil || len(b) == 0 || len(b) > maxFile {
		return invalid
	}
	f.Mime = http.DetectContentType(b)
	if f.Kind == "resguardo" {
		if f.Mime != "application/pdf" || !bytes.HasPrefix(b, []byte("%PDF-")) {
			return invalid
		}
	} else {
		if f.Mime != "image/jpeg" && f.Mime != "image/png" {
			return invalid
		}
		c, _, e := image.DecodeConfig(bytes.NewReader(b))
		if e != nil || c.Width < 1 || c.Height < 1 || c.Width > 5000 || c.Height > 5000 {
			return invalid
		}
	}
	return nil
}
func Upload(r *web.Request) *web.Response {
	u, d := authorize(r, "archivos", "gestionar_archivos")
	if d != nil {
		return d
	}
	id, ok := idOf(r)
	if !ok {
		return web.Abort(404)
	}
	f, e := body[Attachment](r, 3<<20)
	if e != nil {
		return failure(e)
	}
	if e = f.validate(); e != nil {
		return failure(e)
	}
	e = db.Transaction(r, func(ctx context.Context) error {
		if e := recheck(ctx, u, "archivos", "gestionar_archivos"); e != nil {
			return e
		}
		if _, e := db.SelectOne[int64](ctx, `SELECT id FROM patrullas WHERE id=? FOR UPDATE`, id); e != nil {
			return e
		}
		switch f.Kind {
		case "foto":
			_, e = db.Exec(ctx, `UPDATE patrullas SET foto=?,foto_mime=?,revision=revision+1 WHERE id=?`, f.Data, f.Mime, id)
		case "resguardo":
			_, e = db.Exec(ctx, `UPDATE patrullas SET resguardo_pdf=?,resguardo_archivo=?,revision=revision+1 WHERE id=?`, f.Data, f.Name, id)
		case "galeria":
			var n int
			n, e = db.SelectOne[int](ctx, `SELECT COUNT(*) FROM patrulla_fotos WHERE patrulla_id=?`, id)
			if e != nil {
				return e
			}
			if n >= maxPhotos {
				return conflict
			}
			_, e = db.Exec(ctx, `INSERT INTO patrulla_fotos(patrulla_id,foto,mime) VALUES(?,?,?)`, id, f.Data, f.Mime)
		}
		if e != nil {
			return e
		}
		return audit(ctx, u, id, "archivo_cargar")
	})
	if e != nil {
		return failure(e)
	}
	return reply(map[string]int64{"id": id})
}
func File(r *web.Request) *web.Response {
	u, d := authorize(r, "archivos")
	if d != nil {
		return d
	}
	id, ok := idOf(r)
	if !ok {
		return web.Abort(404)
	}
	kind, err := r.PathInt("kind")
	if err != nil {
		return web.Abort(404)
	}
	photo, e := r.PathInt("photo")
	if e != nil {
		return web.Abort(404)
	}
	var f Attachment
	switch kind {
	case 1:
		f, e = db.SelectOne[Attachment](r, `SELECT 'foto' AS kind, 'patrulla' AS name,foto_mime AS mime,foto AS data FROM patrullas WHERE id=? AND foto IS NOT NULL`, id)
	case 2:
		f, e = db.SelectOne[Attachment](r, `SELECT 'resguardo' AS kind,resguardo_archivo AS name,'application/pdf' AS mime,resguardo_pdf AS data FROM patrullas WHERE id=? AND resguardo_pdf IS NOT NULL`, id)
	case 3:
		f, e = db.SelectOne[Attachment](r, `SELECT 'galeria' AS kind,'fotografia' AS name,mime,foto AS data FROM patrulla_fotos WHERE patrulla_id=? AND id=?`, id, photo)
	default:
		return web.Abort(404)
	}
	if e != nil {
		return failure(e)
	}
	if e = audit(r, u, id, "archivo_consultar"); e != nil {
		return failure(e)
	}
	return reply(f)
}
func Remove(r *web.Request) *web.Response {
	u, d := authorize(r, "archivos", "gestionar_archivos")
	if d != nil {
		return d
	}
	id, ok := idOf(r)
	if !ok {
		return web.Abort(404)
	}
	kind, err := r.PathInt("kind")
	if err != nil {
		return web.Abort(404)
	}
	photo, e := r.PathInt("photo")
	if e != nil {
		return web.Abort(404)
	}
	e = db.Transaction(r, func(ctx context.Context) error {
		if e := recheck(ctx, u, "archivos", "gestionar_archivos"); e != nil {
			return e
		}
		if _, e := db.SelectOne[int64](ctx, `SELECT id FROM patrullas WHERE id=? FOR UPDATE`, id); e != nil {
			return e
		}
		switch kind {
		case 1:
			_, e = db.Exec(ctx, `UPDATE patrullas SET foto=NULL,foto_mime=NULL,revision=revision+1 WHERE id=?`, id)
		case 2:
			_, e = db.Exec(ctx, `UPDATE patrullas SET resguardo_pdf=NULL,resguardo_archivo=NULL,revision=revision+1 WHERE id=?`, id)
		case 3:
			if _, e = db.SelectOne[int64](ctx, `SELECT id FROM patrulla_fotos WHERE patrulla_id=? AND id=?`, id, photo); e != nil {
				return e
			}
			_, e = db.Exec(ctx, `DELETE FROM patrulla_fotos WHERE patrulla_id=? AND id=?`, id, photo)
		default:
			return invalid
		}
		if e != nil {
			return e
		}
		return audit(ctx, u, id, "archivo_retirar")
	})
	if e != nil {
		return failure(e)
	}
	return reply(map[string]int64{"id": id})
}
