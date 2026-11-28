package mahasiswa

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"
)

func TestValidate(t *testing.T) {
	ok := Mahasiswa{FullName: "A", Gender: "M", Birthplace: "B", Birthdate: "2000-01-31"}
	if msg := validate(ok); msg != "" {
		t.Fatalf("valid input rejected: %s", msg)
	}
	bad := []Mahasiswa{
		{FullName: "", Gender: "M", Birthplace: "B", Birthdate: "2000-01-31"},
		{FullName: strings.Repeat("a", 256), Gender: "M", Birthplace: "B", Birthdate: "2000-01-31"},
		{FullName: "A", Gender: "X", Birthplace: "B", Birthdate: "2000-01-31"},
		{FullName: "A", Gender: "F", Birthplace: "B", Birthdate: "31-01-2000"},
		{FullName: "A", Gender: "F", Birthplace: "B", Birthdate: "2000-01-31", Address: strings.Repeat("a", 2001)},
	}
	for i, m := range bad {
		if validate(m) == "" {
			t.Errorf("case %d accepted", i)
		}
	}
}

func TestStoreRejectsInvalidInputBeforeTouchingDB(t *testing.T) {
	fsys := fstest.MapFS{"templates/x.html": {Data: []byte(`{{define "data.html"}}{{end}}`)}}
	h, err := NewHandler(NewRepository(nil), fsys)
	if err != nil {
		t.Fatal(err)
	}
	form := url.Values{"txt_fullname": {"A"}, "txt_gender": {"<script>"}, "txt_birthplace": {"B"}, "txt_birthdate": {"2000-01-01"}}
	req := httptest.NewRequest(http.MethodPost, "/mahasiswa/store", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.Store(w, req)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("got %d, want 422", w.Code)
	}
}
