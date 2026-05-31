package main

import (
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Member struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Group string `json:"group"`
}

type Bug struct {
	ID          int    `json:"id"`
	SubmitterID int    `json:"submitter_id"`
	Submitter   string `json:"submitter"`
	Title       string `json:"title"`
	Severity    string `json:"severity"`
	Points      int    `json:"points"`
	Status      string `json:"status"`
	Reason      string `json:"reason,omitempty"`
	CreatedAt   string `json:"created_at"`
	ReviewedAt  string `json:"reviewed_at,omitempty"`
}

type LeaderboardEntry struct {
	Rank    int    `json:"rank"`
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Group   string `json:"group"`
	Points  int    `json:"points"`
	Total   int    `json:"total"`
	Passed  int    `json:"passed"`
	PassRate string `json:"pass_rate"`
}

type MemberHistory struct {
	Member    Member  `json:"member"`
	Total     int     `json:"total"`
	Passed    int     `json:"passed"`
	PassRate  string  `json:"pass_rate"`
	Points    int     `json:"points"`
	Bugs      []Bug   `json:"bugs"`
}

type MonthlyStats struct {
	P0 int `json:"p0"`
	P1 int `json:"p1"`
	P2 int `json:"p2"`
	P3 int `json:"p3"`
}

var db *sql.DB

func isValidSeverity(severity string) (string, bool) {
	upper := strings.ToUpper(severity)
	switch upper {
	case "P0", "P1", "P2", "P3":
		return upper, true
	default:
		return "", false
	}
}

func severityPoints(severity string) int {
	switch severity {
	case "P0":
		return 20
	case "P1":
		return 10
	case "P2":
		return 5
	case "P3":
		return 2
	default:
		return 0
	}
}

func initDB() {
	var err error
	db, err = sql.Open("sqlite3", "./bugreward.db")
	if err != nil {
		log.Fatal(err)
	}

	createTables := `
	CREATE TABLE IF NOT EXISTS members (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		group_name TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS bugs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		submitter_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		severity TEXT NOT NULL,
		points INTEGER NOT NULL,
		status TEXT NOT NULL DEFAULT 'pending',
		reason TEXT,
		created_at DATETIME NOT NULL,
		reviewed_at DATETIME,
		FOREIGN KEY (submitter_id) REFERENCES members(id)
	);
	`
	_, err = db.Exec(createTables)
	if err != nil {
		log.Fatal(err)
	}
}

func enableCors(w *http.ResponseWriter) {
	(*w).Header().Set("Access-Control-Allow-Origin", "*")
	(*w).Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	(*w).Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func handleMembers(w http.ResponseWriter, r *http.Request) {
	enableCors(&w)
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case "OPTIONS":
		w.WriteHeader(http.StatusOK)
		return
	case "GET":
		rows, err := db.Query("SELECT id, name, group_name FROM members ORDER BY name")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var members []Member
		for rows.Next() {
			var m Member
			err := rows.Scan(&m.ID, &m.Name, &m.Group)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			members = append(members, m)
		}
		json.NewEncoder(w).Encode(members)

	case "POST":
		var m Member
		err := json.NewDecoder(r.Body).Decode(&m)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		result, err := db.Exec("INSERT INTO members (name, group_name) VALUES (?, ?)", m.Name, m.Group)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		id, _ := result.LastInsertId()
		m.ID = int(id)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(m)

	case "DELETE":
		idStr := r.URL.Query().Get("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		_, err = db.Exec("DELETE FROM members WHERE id = ?", id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}

func handleBugs(w http.ResponseWriter, r *http.Request) {
	enableCors(&w)
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case "OPTIONS":
		w.WriteHeader(http.StatusOK)
		return
	case "GET":
		rows, err := db.Query(`
			SELECT b.id, b.submitter_id, m.name, b.title, b.severity, b.points, b.status, b.reason, b.created_at, b.reviewed_at
			FROM bugs b
			JOIN members m ON b.submitter_id = m.id
			ORDER BY b.created_at DESC
		`)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var bugs []Bug
		for rows.Next() {
			var b Bug
			var reason sql.NullString
			var reviewedAt sql.NullString
			err := rows.Scan(&b.ID, &b.SubmitterID, &b.Submitter, &b.Title, &b.Severity, &b.Points, &b.Status, &reason, &b.CreatedAt, &reviewedAt)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			if reason.Valid {
				b.Reason = reason.String
			}
			if reviewedAt.Valid {
				b.ReviewedAt = reviewedAt.String
			}
			bugs = append(bugs, b)
		}
		json.NewEncoder(w).Encode(bugs)

	case "POST":
		var b Bug
		err := json.NewDecoder(r.Body).Decode(&b)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		validSeverity, ok := isValidSeverity(b.Severity)
		if !ok {
			http.Error(w, "严重程度只能是P0/P1/P2/P3", http.StatusBadRequest)
			return
		}
		b.Severity = validSeverity
		b.Points = severityPoints(b.Severity)
		b.Status = "pending"
		b.CreatedAt = time.Now().Format("2006-01-02 15:04:05")

		result, err := db.Exec(`
			INSERT INTO bugs (submitter_id, title, severity, points, status, created_at)
			VALUES (?, ?, ?, ?, ?, ?)
		`, b.SubmitterID, b.Title, b.Severity, b.Points, b.Status, b.CreatedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		id, _ := result.LastInsertId()
		b.ID = int(id)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(b)
	}
}

func handleReview(w http.ResponseWriter, r *http.Request) {
	enableCors(&w)
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var reviewData struct {
		ID     int    `json:"id"`
		Status string `json:"status"`
		Reason string `json:"reason"`
	}

	err := json.NewDecoder(r.Body).Decode(&reviewData)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if reviewData.Status != "approved" && reviewData.Status != "rejected" {
		http.Error(w, "状态只能是approved或rejected", http.StatusBadRequest)
		return
	}

	tx, err := db.Begin()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	now := time.Now().Format("2006-01-02 15:04:05")

	var currentStatus string
	err = tx.QueryRow("SELECT status FROM bugs WHERE id = ?", reviewData.ID).Scan(&currentStatus)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if currentStatus != "pending" {
		http.Error(w, "该Bug已审核，无法重复审核", http.StatusBadRequest)
		return
	}

	_, err = tx.Exec(`
		UPDATE bugs SET status = ?, reason = ?, reviewed_at = ? WHERE id = ?
	`, reviewData.Status, reviewData.Reason, now, reviewData.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	err = tx.Commit()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

func handleLeaderboard(w http.ResponseWriter, r *http.Request) {
	enableCors(&w)
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	rows, err := db.Query(`
		SELECT m.id, m.name, m.group_name,
			COALESCE(SUM(CASE WHEN b.status = 'approved' THEN b.points ELSE 0 END), 0) as total_points,
			COUNT(b.id) as total_bugs,
			COALESCE(SUM(CASE WHEN b.status = 'approved' THEN 1 ELSE 0 END), 0) as passed_bugs
		FROM members m
		LEFT JOIN bugs b ON m.id = b.submitter_id
		GROUP BY m.id, m.name, m.group_name
		ORDER BY total_points DESC
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var entries []LeaderboardEntry
	rank := 1
	for rows.Next() {
		var e LeaderboardEntry
		err := rows.Scan(&e.ID, &e.Name, &e.Group, &e.Points, &e.Total, &e.Passed)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		e.Rank = rank
		if e.Total > 0 {
			e.PassRate = fmt.Sprintf("%.1f%%", float64(e.Passed)/float64(e.Total)*100)
		} else {
			e.PassRate = "暂无提交记录"
		}
		entries = append(entries, e)
		rank++
	}
	json.NewEncoder(w).Encode(entries)
}

func handleMemberHistory(w http.ResponseWriter, r *http.Request) {
	enableCors(&w)
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var m Member
	err = db.QueryRow("SELECT id, name, group_name FROM members WHERE id = ?", id).Scan(&m.ID, &m.Name, &m.Group)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	var history MemberHistory
	history.Member = m

	err = db.QueryRow(`
		SELECT COUNT(*),
			COALESCE(SUM(CASE WHEN status = 'approved' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'approved' THEN points ELSE 0 END), 0)
		FROM bugs WHERE submitter_id = ?
	`, id).Scan(&history.Total, &history.Passed, &history.Points)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if history.Total > 0 {
		history.PassRate = fmt.Sprintf("%.1f%%", float64(history.Passed)/float64(history.Total)*100)
	} else {
		history.PassRate = "暂无提交记录"
	}

	rows, err := db.Query(`
		SELECT id, title, severity, points, status, reason, created_at, reviewed_at
		FROM bugs WHERE submitter_id = ?
		ORDER BY created_at DESC
	`, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var b Bug
		var reason sql.NullString
		var reviewedAt sql.NullString
		err := rows.Scan(&b.ID, &b.Title, &b.Severity, &b.Points, &b.Status, &reason, &b.CreatedAt, &reviewedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if reason.Valid {
			b.Reason = reason.String
		}
		if reviewedAt.Valid {
			b.ReviewedAt = reviewedAt.String
		}
		history.Bugs = append(history.Bugs, b)
	}

	json.NewEncoder(w).Encode(history)
}

func handleMonthlyStats(w http.ResponseWriter, r *http.Request) {
	enableCors(&w)
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	now := time.Now()
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")

	var stats MonthlyStats
	err := db.QueryRow(`
		SELECT
			COALESCE(SUM(CASE WHEN severity = 'P0' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN severity = 'P1' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN severity = 'P2' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN severity = 'P3' THEN 1 ELSE 0 END), 0)
		FROM bugs WHERE created_at >= ? AND status = 'approved'
	`, startOfMonth).Scan(&stats.P0, &stats.P1, &stats.P2, &stats.P3)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(stats)
}

func main() {
	port := flag.String("port", "4200", "Port to run the server on")
	flag.Parse()

	initDB()
	defer db.Close()

	http.HandleFunc("/api/members", handleMembers)
	http.HandleFunc("/api/bugs", handleBugs)
	http.HandleFunc("/api/review", handleReview)
	http.HandleFunc("/api/leaderboard", handleLeaderboard)
	http.HandleFunc("/api/member/history", handleMemberHistory)
	http.HandleFunc("/api/stats/monthly", handleMonthlyStats)

	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)

	exePath, _ := os.Executable()
	workDir := filepath.Dir(exePath)
	fmt.Printf("Server starting on port %s...\n", *port)
	fmt.Printf("Working directory: %s\n", workDir)
	fmt.Printf("Open http://localhost:%s in your browser\n", *port)
	log.Fatal(http.ListenAndServe(":"+*port, nil))
}
