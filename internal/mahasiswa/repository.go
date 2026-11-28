package mahasiswa

import "database/sql"

const columns = "id, fullname, gender, birthplace, birthdate, address"

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindAll() ([]Mahasiswa, error) {
	rows, err := r.db.Query("SELECT " + columns + " FROM mahasiswa")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Mahasiswa
	for rows.Next() {
		var m Mahasiswa
		if err := rows.Scan(&m.ID, &m.FullName, &m.Gender, &m.Birthplace, &m.Birthdate, &m.Address); err != nil {
			return nil, err
		}
		list = append(list, m)
	}

	return list, rows.Err()
}

func (r *Repository) Find(id int64) (Mahasiswa, error) {
	var m Mahasiswa
	err := r.db.QueryRow("SELECT "+columns+" FROM mahasiswa WHERE id = ?", id).
		Scan(&m.ID, &m.FullName, &m.Gender, &m.Birthplace, &m.Birthdate, &m.Address)
	return m, err
}

func (r *Repository) Create(m *Mahasiswa) error {
	result, err := r.db.Exec(
		"INSERT INTO mahasiswa (fullname, gender, birthplace, birthdate, address) VALUES (?, ?, ?, ?, ?)",
		m.FullName, m.Gender, m.Birthplace, m.Birthdate, m.Address,
	)
	if err != nil {
		return err
	}

	m.ID, err = result.LastInsertId()
	return err
}

func (r *Repository) Update(m *Mahasiswa) error {
	_, err := r.db.Exec(
		"UPDATE mahasiswa SET fullname = ?, gender = ?, birthplace = ?, birthdate = ?, address = ? WHERE id = ?",
		m.FullName, m.Gender, m.Birthplace, m.Birthdate, m.Address, m.ID,
	)
	return err
}

func (r *Repository) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM mahasiswa WHERE id = ?", id)
	return err
}
