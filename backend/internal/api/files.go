package api

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
)

const maxUpload = 8 << 20

var allowedImages = map[string]bool{"image/jpeg": true, "image/png": true, "image/webp": true, "image/gif": true}

// upload stores one image. The client already downsizes photos, so files stay small.
func (s *Server) upload(w http.ResponseWriter, r *http.Request, u *User) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUpload+1024)
	file, _, err := r.FormFile("file")
	if err != nil {
		fail(w, badRequest("فایل نامعتبر یا بزرگ‌تر از ۸ مگابایت است"))
		return
	}
	defer file.Close()

	head := make([]byte, 512)
	n, _ := io.ReadFull(file, head)
	mime := http.DetectContentType(head[:n])
	if !allowedImages[mime] {
		fail(w, badRequest("فقط تصویر (JPG، PNG، WEBP) قابل بارگذاری است"))
		return
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		fail(w, err)
		return
	}

	id := newID()
	path := filepath.Join(s.cfg.UploadDir, id)
	dst, err := os.Create(path)
	if err != nil {
		fail(w, err)
		return
	}
	size, err := io.Copy(dst, file)
	dst.Close()
	if err != nil {
		os.Remove(path)
		fail(w, err)
		return
	}
	if _, err := s.db.Exec(r.Context(), `INSERT INTO uploads(id, couple_id, owner_id, mime, size) VALUES ($1,$2,$3,$4,$5)`,
		id, u.CoupleID, u.ID, mime, size); err != nil {
		os.Remove(path)
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id, "url": "/api/files/" + id})
}

// serveFile only serves images that belong to the requester's couple space.
func (s *Server) serveFile(w http.ResponseWriter, r *http.Request, u *User) {
	id := r.PathValue("id")
	var mime string
	if err := s.db.QueryRow(r.Context(), `SELECT mime FROM uploads WHERE id=$1 AND couple_id=$2`, id, u.CoupleID).Scan(&mime); err != nil {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(filepath.Join(s.cfg.UploadDir, filepath.Base(id)))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	io.Copy(w, f)
}

// ownsUpload reports whether an upload id is usable inside the user's couple space.
func (s *Server) ownsUpload(r *http.Request, u *User, id string) bool {
	if id == "" {
		return true
	}
	var ok bool
	s.db.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM uploads WHERE id=$1 AND couple_id=$2)`, id, u.CoupleID).Scan(&ok)
	return ok
}
