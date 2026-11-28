package mahasiswa

import (
	"bytes"
	"encoding/json"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"strconv"
	"time"
)

type Handler struct {
	repo *Repository
	tmpl *template.Template
}

func NewHandler(repo *Repository, templates fs.FS) (*Handler, error) {
	tmpl, err := template.New("").Funcs(template.FuncMap{
		"increment": func(a, b int) int { return a + b },
	}).ParseFS(templates, "templates/*.html")
	if err != nil {
		return nil, err
	}

	return &Handler{repo: repo, tmpl: tmpl}, nil
}

func (h *Handler) Index(w http.ResponseWriter, r *http.Request) {
	rows, err := h.renderRows()
	if err != nil {
		log.Printf("mahasiswa: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	h.render(w, "index.html", map[string]any{"data": rows})
}

func (h *Handler) GetForm(w http.ResponseWriter, r *http.Request) {
	data := map[string]any{
		"title":     "Add Data Mahasiswa",
		"mahasiswa": Mahasiswa{},
	}

	if id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64); err == nil {
		m, err := h.repo.Find(id)
		if err != nil {
			http.Error(w, "Data not found", http.StatusNotFound)
			return
		}
		data["title"] = "Edit Data Mahasiswa"
		data["mahasiswa"] = m
	}

	h.render(w, "form.html", data)
}

func (h *Handler) Store(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		responseError(w, http.StatusBadRequest, "invalid form")
		return
	}

	m := Mahasiswa{
		FullName:   r.Form.Get("txt_fullname"),
		Gender:     r.Form.Get("txt_gender"),
		Birthplace: r.Form.Get("txt_birthplace"),
		Birthdate:  r.Form.Get("txt_birthdate"),
		Address:    r.Form.Get("txt_address"),
	}

	if msg := validate(m); msg != "" {
		responseError(w, http.StatusUnprocessableEntity, msg)
		return
	}

	message := "Data berhasil disimpan"
	var err error
	if id, parseErr := strconv.ParseInt(r.Form.Get("txt_id"), 10, 64); parseErr == nil {
		m.ID = id
		message = "Data berhasil diubah"
		err = h.repo.Update(&m)
	} else {
		err = h.repo.Create(&m)
	}
	if err != nil {
		internalError(w, err)
		return
	}

	h.respondWithRows(w, message)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		responseError(w, http.StatusBadRequest, "invalid form")
		return
	}

	id, err := strconv.ParseInt(r.Form.Get("id"), 10, 64)
	if err != nil {
		responseError(w, http.StatusBadRequest, "invalid id")
		return
	}

	if err := h.repo.Delete(id); err != nil {
		internalError(w, err)
		return
	}

	h.respondWithRows(w, "Data berhasil dihapus.")
}

func (h *Handler) respondWithRows(w http.ResponseWriter, message string) {
	rows, err := h.renderRows()
	if err != nil {
		internalError(w, err)
		return
	}

	responseJSON(w, http.StatusOK, map[string]any{"message": message, "data": rows})
}

func (h *Handler) renderRows() (template.HTML, error) {
	list, err := h.repo.FindAll()
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := h.tmpl.ExecuteTemplate(&buf, "data.html", map[string]any{"mahasiswa": list}); err != nil {
		return "", err
	}

	return template.HTML(buf.String()), nil
}

func (h *Handler) render(w http.ResponseWriter, name string, data any) {
	if err := h.tmpl.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("mahasiswa: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

func responseError(w http.ResponseWriter, code int, message string) {
	responseJSON(w, code, map[string]string{"error": message})
}

func responseJSON(w http.ResponseWriter, code int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(payload)
}

func validate(m Mahasiswa) string {
	switch {
	case m.FullName == "" || len(m.FullName) > 255:
		return "Fullname wajib diisi (maks 255 karakter)"
	case m.Gender != "M" && m.Gender != "F":
		return "Gender tidak valid"
	case m.Birthplace == "" || len(m.Birthplace) > 255:
		return "Birthplace wajib diisi (maks 255 karakter)"
	case len(m.Address) > 2000:
		return "Address terlalu panjang"
	}
	if _, err := time.Parse(time.DateOnly, m.Birthdate); err != nil {
		return "Birthdate tidak valid"
	}
	return ""
}

func internalError(w http.ResponseWriter, err error) {
	log.Printf("mahasiswa: %v", err)
	responseError(w, http.StatusInternalServerError, "Internal server error")
}
