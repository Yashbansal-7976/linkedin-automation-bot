package state

import (
	"database/sql"
	"encoding/json"
	"log"

	"github.com/go-rod/rod/lib/proto" 
	_ "github.com/glebarez/sqlite" 
)

type Storage struct {
	db *sql.DB
}

func NewStorage(dbPath string) *Storage {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}

	createTables(db)
	return &Storage{db: db}
}

func createTables(db *sql.DB) {
	queryCookies := `
	CREATE TABLE IF NOT EXISTS cookies (
		id INTEGER PRIMARY KEY,
		name TEXT,
		value TEXT,
		domain TEXT,
		path TEXT,
		expires INTEGER,
		json_blob TEXT 
	);`

	queryActions := `
	CREATE TABLE IF NOT EXISTS actions (
		id INTEGER PRIMARY KEY,
		action_type TEXT,
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	if _, err := db.Exec(queryCookies); err != nil {
		log.Fatal("Error creating cookies table:", err)
	}
	if _, err := db.Exec(queryActions); err != nil {
		log.Fatal("Error creating actions table:", err)
	}
}


func (s *Storage) SaveCookies(cookies []*proto.NetworkCookie) {
	s.db.Exec("DELETE FROM cookies")

	stmt, _ := s.db.Prepare("INSERT INTO cookies (json_blob) VALUES (?)")
	defer stmt.Close()

	for _, c := range cookies {
		data, err := json.Marshal(c)
		if err == nil {
			stmt.Exec(string(data))
		}
	}
	log.Println("Session cookies saved to database.")
}

func (s *Storage) LoadCookies() []*proto.NetworkCookie {
	rows, err := s.db.Query("SELECT json_blob FROM cookies")
	if err != nil {
		return nil
	}
	defer rows.Close()

	var cookies []*proto.NetworkCookie
	for rows.Next() {
		var blob string
		rows.Scan(&blob)
		var cookie proto.NetworkCookie
		if err := json.Unmarshal([]byte(blob), &cookie); err == nil {
			cookies = append(cookies, &cookie)
		}
	}
	return cookies
}

func (s *Storage) Close() {
	if s.db != nil {
		s.db.Close()
	}
}