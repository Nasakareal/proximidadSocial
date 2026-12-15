package activities

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"image"
	"image/jpeg"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/web"
)

const maxPhotoBytes = 700 * 1024
const photoPageSize = 24

var photoWorkers = make(chan struct{}, 2)

type photoItem struct {
	ID int64 `json:"id"`
}

type photoPage struct {
	Photos     []photoItem `json:"photos"`
	NextBefore int64       `json:"next_before"`
}

func photoRoot(beta bool) (string, error) {
	key := "ACTIVITY_EVIDENCE_DIR"
	fallback := "activity-evidence"
	if beta {
		key = "BETA_ACTIVITY_EVIDENCE_DIR"
		fallback = "beta-activity-evidence"
	}
	if dir := strings.TrimSpace(os.Getenv(key)); dir != "" {
		if !filepath.IsAbs(dir) {
			return "", fmt.Errorf("%s must be absolute", key)
		}
		return filepath.Clean(dir), nil
	}
	return filepath.Abs(filepath.Join("storage", fallback))
}

func photoPath(name string, beta bool) (string, error) {
	if len(name) < 69 || filepath.Base(name) != name || strings.ContainsAny(name, `/\:`) || !strings.HasSuffix(name, ".jpg") {
		return "", fmt.Errorf("invalid evidence path")
	}
	root, err := photoRoot(beta)
	if err != nil {
		return "", err
	}
	return filepath.Join(root, name), nil
}

func PhotosIndex(r *web.Request) *web.Response {
	actor, a, denied := authorize(r)
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	owner, err := db.SelectOne[int64](r, `SELECT user_id FROM activities WHERE id=? AND deleted_at IS NULL AND status='realizada' AND is_test=? AND (?=0 OR user_id=?)`, id, a.Beta, a.Beta, actor.ID)
	if err != nil {
		return failure(err)
	}
	team, err := sameTurn(r, actor.ID, owner)
	if err != nil {
		return web.Fail(err)
	}
	if !a.canView(owner == actor.ID, team) {
		return web.Abort(http.StatusNotFound)
	}
	before := int64(0)
	if value := r.URL.Query().Get("before"); value != "" {
		before, err = strconv.ParseInt(value, 10, 64)
		if err != nil || before <= 0 {
			return web.Abort(http.StatusBadRequest)
		}
	}
	items, err := db.Select[photoItem](r, `SELECT p.id FROM activity_photos p JOIN activities a ON a.id=p.activity_id WHERE a.deleted_at IS NULL AND a.status='realizada' AND a.is_test=? AND a.id=? AND (?=0 OR p.id<?) ORDER BY p.id DESC LIMIT 25`, a.Beta, id, before, before)
	if err != nil {
		return web.Fail(err)
	}
	if items == nil {
		items = []photoItem{}
	}
	out := photoPage{Photos: items}
	if len(items) > photoPageSize {
		out.Photos = items[:photoPageSize]
		out.NextBefore = out.Photos[photoPageSize-1].ID
	}
	return web.JSON(out).WithHeader("Cache-Control", "private, no-store")
}

func PhotoShow(r *web.Request) *web.Response {
	actor, a, denied := authorize(r)
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	photoID, err := r.PathInt("photo")
	if err != nil || photoID <= 0 || !a.hasView() {
		return web.Abort(http.StatusNotFound)
	}
	item, err := db.SelectOne[struct {
		StoragePath string `json:"storage_path"`
		UserID      int64  `json:"user_id"`
	}](r, `SELECT p.storage_path, a.user_id FROM activity_photos p JOIN activities a ON a.id=p.activity_id WHERE p.id=? AND a.id=? AND a.deleted_at IS NULL AND a.status='realizada' AND a.is_test=? AND (?=0 OR a.user_id=?)`, photoID, id, a.Beta, a.Beta, actor.ID)
	if err != nil {
		return failure(err)
	}
	team, err := sameTurn(r, actor.ID, item.UserID)
	if err != nil {
		return web.Fail(err)
	}
	if !a.canView(item.UserID == actor.ID, team) {
		return web.Abort(http.StatusNotFound)
	}
	path, err := photoPath(item.StoragePath, a.Beta)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if r.URL.Query().Get("thumbnail") == "1" {
		path, err = evidenceThumbnail(r, path)
		if os.IsNotExist(err) {
			return web.Abort(http.StatusNotFound)
		}
		if err != nil {
			return web.Fail(err)
		}
	}
	return web.File(path).WithHeader("Content-Type", "image/jpeg").WithHeader("Cache-Control", "private, no-store").WithHeader("X-Content-Type-Options", "nosniff").WithHeader("Content-Security-Policy", "default-src 'none'; sandbox").WithHeader("Cross-Origin-Resource-Policy", "same-origin")
}

func PhotoStore(r *web.Request) *web.Response {
	actor, a, denied := authorize(r)
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	owner, err := db.SelectOne[int64](r, `SELECT user_id FROM activities WHERE id=? AND deleted_at IS NULL AND status='realizada' AND is_test=? AND (?=0 OR user_id=?)`, id, a.Beta, a.Beta, actor.ID)
	if err != nil {
		return failure(err)
	}
	team, err := sameTurn(r, actor.ID, owner)
	if err != nil {
		return web.Fail(err)
	}
	if !a.canView(owner == actor.ID, team) {
		return web.Abort(http.StatusNotFound)
	}
	if !a.canEdit(owner == actor.ID, team) {
		return web.Abort(http.StatusForbidden)
	}
	input, err := r.JSON[struct {
		Image string `json:"image"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if len(input.Image) == 0 || len(input.Image) > base64.StdEncoding.EncodedLen(maxPhotoBytes) {
		return web.Invalid("image", "La fotografía comprimida supera el tamaño permitido.")
	}
	select {
	case photoWorkers <- struct{}{}:
		defer func() { <-photoWorkers }()
	case <-r.Done():
		return web.Fail(r.Err())
	}
	raw, err := base64.StdEncoding.DecodeString(input.Image)
	if err != nil || len(raw) > maxPhotoBytes {
		return web.Invalid("image", "Fotografía inválida.")
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(raw))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 1600 || cfg.Height > 1600 {
		return web.Invalid("image", "La fotografía debe ser JPEG y medir hasta 1600 píxeles por lado.")
	}
	img, err := jpeg.Decode(bytes.NewReader(raw))
	if err != nil {
		return web.Invalid("image", "No se pudo leer la fotografía.")
	}
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, img, &jpeg.Options{Quality: 82}); err != nil {
		return web.Fail(err)
	}
	if encoded.Len() > 2*1024*1024 {
		return web.Invalid("image", "No se pudo reducir el tamaño de la fotografía.")
	}
	name := fmt.Sprintf("%d-%x.jpg", id, sha256.Sum256(encoded.Bytes()))
	path, err := photoPath(name, a.Beta)
	if err != nil {
		return web.Fail(err)
	}
	var photoID int64
	err = db.Transaction(r, func(ctx context.Context) error {
		current, err := permissions(ctx, actor.ID)
		if err != nil {
			return err
		}
		old, err := lockActivity(ctx, id, actor.ID, current)
		if err != nil {
			return err
		}
		own := old.UserID == actor.ID
		team, err := sameTurn(ctx, actor.ID, old.UserID)
		if err != nil {
			return err
		}
		if !current.canView(own, team) {
			return errHidden
		}
		if !current.canEdit(own, team) {
			return errForbidden
		}
		if old.Status != "realizada" {
			return invalid("image", "Registra la realización de la actividad antes de adjuntar evidencias.")
		}
		existing, err := db.SelectOne[int64](ctx, `SELECT id FROM activity_photos WHERE activity_id=? AND storage_path=? LIMIT 1`, id, name)
		if err == nil {
			photoID = existing
			if _, statErr := os.Stat(path); statErr == nil {
				return nil
			} else if !os.IsNotExist(statErr) {
				return statErr
			}
		} else if !db.IsNotFound(err) {
			return err
		}
		if current.Beta {
			if _, err := db.SelectOne[int64](ctx, `SELECT user_id FROM beta_testers WHERE user_id=? AND is_active=1 AND expires_at>NOW() FOR UPDATE`, actor.ID); err != nil {
				return err
			}
			usage, err := db.SelectOne[struct {
				Count int64 `json:"count"`
				Bytes int64 `json:"bytes"`
			}](ctx, `SELECT COUNT(*) AS count, COALESCE(SUM(p.size_bytes),0) AS bytes FROM activity_photos p JOIN activities a ON a.id=p.activity_id WHERE a.user_id=? AND a.is_test=1 AND a.deleted_at IS NULL`, actor.ID)
			if err != nil {
				return err
			}
			if usage.Count >= 5 || usage.Bytes+int64(encoded.Len()) > current.StorageLimitBytes {
				return invalid("image", "Alcanzaste el límite de fotografías o almacenamiento de prueba.")
			}
		}
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return err
		}
		if err := writeEvidence(path, encoded.Bytes()); err != nil {
			return err
		}
		if photoID != 0 {
			return audit(ctx, r, actor, "actividades.foto_recuperar", id, fmt.Sprintf("Evidencia fotográfica recuperada: %d", photoID))
		}
		result, err := db.Exec(ctx, `INSERT INTO activity_photos (activity_id,storage_path,mime_type,size_bytes,created_at) VALUES (?,?,'image/jpeg',?,UTC_TIMESTAMP(6))`, id, name, encoded.Len())
		if err != nil {
			return err
		}
		photoID, err = result.LastInsertId()
		if err != nil {
			return err
		}
		return audit(ctx, r, actor, "actividades.foto_agregar", id, fmt.Sprintf("Evidencia fotográfica agregada: %d", photoID))
	})
	if err != nil {
		return failure(err)
	}
	return web.JSON(photoItem{ID: photoID}).WithHeader("Cache-Control", "private, no-store")
}

func writeEvidence(path string, content []byte) error {
	if old, err := os.ReadFile(path); err == nil {
		if bytes.Equal(old, content) {
			return nil
		}
		return fmt.Errorf("existing evidence differs from expected content")
	} else if !os.IsNotExist(err) {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".evidence-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if _, err = file.Write(content); err != nil {
		file.Close()
		return err
	}
	if err = file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

func evidenceThumbnail(ctx context.Context, source string) (string, error) {
	if _, err := os.Stat(source); err != nil {
		return "", err
	}
	target := source + ".thumb.jpg"
	if _, err := os.Stat(target); err == nil {
		return target, nil
	} else if !os.IsNotExist(err) {
		return "", err
	}
	select {
	case photoWorkers <- struct{}{}:
		defer func() { <-photoWorkers }()
	case <-ctx.Done():
		return "", ctx.Err()
	}
	if _, err := os.Stat(target); err == nil {
		return target, nil
	} else if !os.IsNotExist(err) {
		return "", err
	}
	file, err := os.Open(source)
	if err != nil {
		return "", err
	}
	defer file.Close()
	cfg, err := jpeg.DecodeConfig(file)
	if err != nil {
		return "", err
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 1600 || cfg.Height > 1600 {
		return "", fmt.Errorf("invalid evidence dimensions")
	}
	if _, err = file.Seek(0, 0); err != nil {
		return "", err
	}
	original, err := jpeg.Decode(file)
	if err != nil {
		return "", err
	}
	w, h := cfg.Width, cfg.Height
	if w > 320 || h > 320 {
		if w >= h {
			h = h * 320 / w
			w = 320
		} else {
			w = w * 320 / h
			h = 320
		}
		if w < 1 {
			w = 1
		}
		if h < 1 {
			h = 1
		}
	}
	result := image.NewRGBA(image.Rect(0, 0, w, h))
	bounds := original.Bounds()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			result.Set(x, y, original.At(bounds.Min.X+x*cfg.Width/w, bounds.Min.Y+y*cfg.Height/h))
		}
	}
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, result, &jpeg.Options{Quality: 75}); err != nil {
		return "", err
	}
	if err := writeEvidence(target, encoded.Bytes()); err != nil {
		if _, statErr := os.Stat(target); statErr != nil {
			return "", err
		}
	}
	return target, nil
}
