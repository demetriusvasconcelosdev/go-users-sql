package main

import (
	"database/sql"
	"encoding/json"
	_ "github.com/mattn/go-sqlite3"
)

type Store struct{ db *sql.DB }

func open() Store {
	db, err := sql.Open("sqlite3", "data.db")
	if err != nil {
		panic(err)
	}
	if _, err = db.Exec("CREATE TABLE IF NOT EXISTS records(id TEXT PRIMARY KEY, body TEXT)"); err != nil {
		panic(err)
	}
	return Store{db}
}
func (s Store) All() []Record {
	rows, e := s.db.Query("select body from records")
	if e != nil {
		panic(e)
	}
	defer rows.Close()
	list := []Record{}
	for rows.Next() {
		var b []byte
		var v Record
		if rows.Scan(&b) == nil && json.Unmarshal(b, &v) == nil {
			list = append(list, v)
		}
	}
	return list
}
func (s Store) Get(id string) (Record, bool) {
	var b []byte
	var v Record
	err := s.db.QueryRow("select body from records where id=?", id).Scan(&b)
	ok := err == nil && json.Unmarshal(b, &v) == nil
	return v, ok
}
func (s Store) Put(v Record) error {
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	_, e = s.db.Exec("insert or replace into records values(?,?)", v.ID, b)
	return e
}
func (s Store) Delete(id string) error {
	_, e := s.db.Exec("delete from records where id=?", id)
	return e
}
