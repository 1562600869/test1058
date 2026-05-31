package main

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

func initDB() {
	var err error
	db, err = sql.Open("sqlite3", "./ridechallenge.db")
	if err != nil {
		log.Fatal(err)
	}

	createTables := `
	CREATE TABLE IF NOT EXISTS members (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nickname TEXT NOT NULL UNIQUE,
		bike_type TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS challenges (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		month TEXT NOT NULL UNIQUE,
		target_km REAL NOT NULL,
		signup_deadline TEXT NOT NULL,
		created_at DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS signups (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		challenge_id INTEGER NOT NULL,
		member_id INTEGER NOT NULL,
		member_nickname TEXT NOT NULL,
		signed_up_at DATETIME NOT NULL,
		FOREIGN KEY (challenge_id) REFERENCES challenges(id),
		FOREIGN KEY (member_id) REFERENCES members(id),
		UNIQUE(challenge_id, member_nickname)
	);

	CREATE TABLE IF NOT EXISTS ride_records (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		member_id INTEGER NOT NULL,
		challenge_id INTEGER NOT NULL,
		ride_date DATE NOT NULL,
		distance_km REAL NOT NULL,
		route_desc TEXT,
		created_at DATETIME NOT NULL,
		FOREIGN KEY (member_id) REFERENCES members(id),
		FOREIGN KEY (challenge_id) REFERENCES challenges(id)
	);

	CREATE INDEX IF NOT EXISTS idx_ride_records_challenge_member ON ride_records(challenge_id, member_id);
	CREATE INDEX IF NOT EXISTS idx_ride_records_date ON ride_records(ride_date);
	`
	_, err = db.Exec(createTables)
	if err != nil {
		log.Fatal(err)
	}
}
