package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func enableCors(w *http.ResponseWriter) {
	(*w).Header().Set("Access-Control-Allow-Origin", "*")
	(*w).Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	(*w).Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func jsonResponse(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func jsonError(w http.ResponseWriter, status int, message string) {
	jsonResponse(w, status, map[string]string{"error": message})
}

func handleMembers(w http.ResponseWriter, r *http.Request) {
	enableCors(&w)
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case "OPTIONS":
		w.WriteHeader(http.StatusOK)
		return
	case "GET":
		rows, err := db.Query("SELECT id, nickname, bike_type FROM members ORDER BY id DESC")
		if err != nil {
			jsonError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()

		var members []Member
		for rows.Next() {
			var m Member
			err := rows.Scan(&m.ID, &m.Nickname, &m.BikeType)
			if err != nil {
				jsonError(w, http.StatusInternalServerError, err.Error())
				return
			}
			members = append(members, m)
		}
		jsonResponse(w, http.StatusOK, members)

	case "POST":
		var m Member
		err := json.NewDecoder(r.Body).Decode(&m)
		if err != nil {
			jsonError(w, http.StatusBadRequest, "请求参数错误: "+err.Error())
			return
		}

		m.Nickname = strings.TrimSpace(m.Nickname)
		if m.Nickname == "" {
			jsonError(w, http.StatusBadRequest, "昵称不能为空")
			return
		}

		if !isValidBikeType(m.BikeType) {
			jsonError(w, http.StatusBadRequest, "自行车类型只能是：公路/山地/城市/折叠")
			return
		}

		result, err := db.Exec("INSERT INTO members (nickname, bike_type) VALUES (?, ?)", m.Nickname, m.BikeType)
		if err != nil {
			if strings.Contains(err.Error(), "UNIQUE constraint failed") {
				jsonError(w, http.StatusBadRequest, "该昵称已存在")
				return
			}
			jsonError(w, http.StatusInternalServerError, err.Error())
			return
		}

		id, _ := result.LastInsertId()
		m.ID = int(id)
		jsonResponse(w, http.StatusCreated, m)
	}
}

func handleChallenges(w http.ResponseWriter, r *http.Request) {
	enableCors(&w)
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case "OPTIONS":
		w.WriteHeader(http.StatusOK)
		return
	case "GET":
		rows, err := db.Query("SELECT id, month, target_km, signup_deadline, created_at FROM challenges ORDER BY month DESC")
		if err != nil {
			jsonError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()

		var challenges []Challenge
		for rows.Next() {
			var c Challenge
			err := rows.Scan(&c.ID, &c.Month, &c.TargetKm, &c.SignupDeadline, &c.CreatedAt)
			if err != nil {
				jsonError(w, http.StatusInternalServerError, err.Error())
				return
			}
			challenges = append(challenges, c)
		}
		jsonResponse(w, http.StatusOK, challenges)

	case "POST":
		var c Challenge
		err := json.NewDecoder(r.Body).Decode(&c)
		if err != nil {
			jsonError(w, http.StatusBadRequest, "请求参数错误: "+err.Error())
			return
		}

		c.Month = strings.TrimSpace(c.Month)
		if c.Month == "" {
			jsonError(w, http.StatusBadRequest, "月份不能为空")
			return
		}

		if _, err := time.Parse("2006-01", c.Month); err != nil {
			jsonError(w, http.StatusBadRequest, "月份格式不正确，应为 YYYY-MM")
			return
		}

		if c.TargetKm <= 0 {
			jsonError(w, http.StatusBadRequest, "目标里程必须大于0")
			return
		}

		c.SignupDeadline = strings.TrimSpace(c.SignupDeadline)
		if c.SignupDeadline == "" {
			jsonError(w, http.StatusBadRequest, "报名截止日期不能为空")
			return
		}

		if _, err := time.Parse("2006-01-02", c.SignupDeadline); err != nil {
			jsonError(w, http.StatusBadRequest, "日期格式不正确，应为 YYYY-MM-DD")
			return
		}

		c.CreatedAt = time.Now().Format("2006-01-02 15:04:05")

		result, err := db.Exec(`
			INSERT INTO challenges (month, target_km, signup_deadline, created_at)
			VALUES (?, ?, ?, ?)
		`, c.Month, c.TargetKm, c.SignupDeadline, c.CreatedAt)
		if err != nil {
			if strings.Contains(err.Error(), "UNIQUE constraint failed") {
				jsonError(w, http.StatusBadRequest, "该月份的挑战已存在")
				return
			}
			jsonError(w, http.StatusInternalServerError, err.Error())
			return
		}

		id, _ := result.LastInsertId()
		c.ID = int(id)
		jsonResponse(w, http.StatusCreated, c)
	}
}

func handleSignups(w http.ResponseWriter, r *http.Request) {
	enableCors(&w)
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case "OPTIONS":
		w.WriteHeader(http.StatusOK)
		return
	case "GET":
		challengeIDStr := r.URL.Query().Get("challenge_id")
		if challengeIDStr == "" {
			jsonError(w, http.StatusBadRequest, "缺少 challenge_id 参数")
			return
		}
		challengeID, err := strconv.Atoi(challengeIDStr)
		if err != nil {
			jsonError(w, http.StatusBadRequest, "challenge_id 格式错误")
			return
		}

		rows, err := db.Query(`
			SELECT s.id, s.challenge_id, s.member_id, m.nickname, m.bike_type, s.signed_up_at
			FROM signups s
			JOIN members m ON s.member_id = m.id
			WHERE s.challenge_id = ?
			ORDER BY s.signed_up_at DESC
		`, challengeID)
		if err != nil {
			jsonError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()

		var signups []Signup
		for rows.Next() {
			var s Signup
			err := rows.Scan(&s.ID, &s.ChallengeID, &s.MemberID, &s.MemberName, &s.BikeType, &s.SignedUpAt)
			if err != nil {
				jsonError(w, http.StatusInternalServerError, err.Error())
				return
			}
			signups = append(signups, s)
		}
		jsonResponse(w, http.StatusOK, signups)

	case "POST":
		var s Signup
		err := json.NewDecoder(r.Body).Decode(&s)
		if err != nil {
			jsonError(w, http.StatusBadRequest, "请求参数错误: "+err.Error())
			return
		}

		if s.ChallengeID <= 0 {
			jsonError(w, http.StatusBadRequest, "挑战ID无效")
			return
		}
		if s.MemberID <= 0 {
			jsonError(w, http.StatusBadRequest, "成员ID无效")
			return
		}

		var signupDeadline string
		err = db.QueryRow("SELECT signup_deadline FROM challenges WHERE id = ?", s.ChallengeID).Scan(&signupDeadline)
		if err != nil {
			if err == sql.ErrNoRows {
				jsonError(w, http.StatusNotFound, "挑战不存在")
				return
			}
			jsonError(w, http.StatusInternalServerError, err.Error())
			return
		}

		deadline, _ := time.Parse("2006-01-02", signupDeadline)
		today := time.Now().Truncate(24 * time.Hour)
		if today.After(deadline) {
			jsonError(w, http.StatusBadRequest, "报名已截止")
			return
		}

		var memberNickname string
		err = db.QueryRow("SELECT nickname FROM members WHERE id = ?", s.MemberID).Scan(&memberNickname)
		if err != nil {
			if err == sql.ErrNoRows {
				jsonError(w, http.StatusNotFound, "成员不存在")
				return
			}
			jsonError(w, http.StatusInternalServerError, err.Error())
			return
		}

		s.SignedUpAt = time.Now().Format("2006-01-02 15:04:05")
		s.MemberName = memberNickname

		result, err := db.Exec(`
			INSERT INTO signups (challenge_id, member_id, member_nickname, signed_up_at)
			VALUES (?, ?, ?, ?)
		`, s.ChallengeID, s.MemberID, memberNickname, s.SignedUpAt)
		if err != nil {
			if strings.Contains(err.Error(), "UNIQUE constraint failed") {
				jsonError(w, http.StatusBadRequest, fmt.Sprintf("昵称「%s」已报名过该挑战，每人每次挑战只能报名一次", memberNickname))
				return
			}
			jsonError(w, http.StatusInternalServerError, err.Error())
			return
		}

		id, _ := result.LastInsertId()
		s.ID = int(id)
		jsonResponse(w, http.StatusCreated, s)
	}
}

func handleRideRecords(w http.ResponseWriter, r *http.Request) {
	enableCors(&w)
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case "OPTIONS":
		w.WriteHeader(http.StatusOK)
		return
	case "GET":
		challengeIDStr := r.URL.Query().Get("challenge_id")
		memberIDStr := r.URL.Query().Get("member_id")

		query := `
			SELECT r.id, r.member_id, r.challenge_id, m.nickname, c.month, r.ride_date, r.distance_km, r.route_desc, r.created_at
			FROM ride_records r
			JOIN members m ON r.member_id = m.id
			JOIN challenges c ON r.challenge_id = c.id
			WHERE 1=1
		`
		args := []interface{}{}

		if challengeIDStr != "" {
			challengeID, err := strconv.Atoi(challengeIDStr)
			if err != nil {
				jsonError(w, http.StatusBadRequest, "challenge_id 格式错误")
				return
			}
			query += " AND r.challenge_id = ?"
			args = append(args, challengeID)
		}

		if memberIDStr != "" {
			memberID, err := strconv.Atoi(memberIDStr)
			if err != nil {
				jsonError(w, http.StatusBadRequest, "member_id 格式错误")
				return
			}
			query += " AND r.member_id = ?"
			args = append(args, memberID)
		}

		query += " ORDER BY r.ride_date DESC, r.created_at DESC"

		rows, err := db.Query(query, args...)
		if err != nil {
			jsonError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()

		var records []RideRecord
		for rows.Next() {
			var r RideRecord
			var routeDesc sql.NullString
			err := rows.Scan(&r.ID, &r.MemberID, &r.ChallengeID, &r.MemberName, &r.ChallengeMonth,
				&r.RideDate, &r.DistanceKm, &routeDesc, &r.CreatedAt)
			if err != nil {
				jsonError(w, http.StatusInternalServerError, err.Error())
				return
			}
			if routeDesc.Valid {
				r.RouteDesc = routeDesc.String
			}
			records = append(records, r)
		}
		jsonResponse(w, http.StatusOK, records)

	case "POST":
		var record RideRecord
		err := json.NewDecoder(r.Body).Decode(&record)
		if err != nil {
			jsonError(w, http.StatusBadRequest, "请求参数错误: "+err.Error())
			return
		}

		if record.MemberID <= 0 {
			jsonError(w, http.StatusBadRequest, "成员ID无效")
			return
		}

		record.RideDate = strings.TrimSpace(record.RideDate)
		if record.RideDate == "" {
			jsonError(w, http.StatusBadRequest, "骑行日期不能为空")
			return
		}

		if _, err := time.Parse("2006-01-02", record.RideDate); err != nil {
			jsonError(w, http.StatusBadRequest, "日期格式不正确，应为 YYYY-MM-DD")
			return
		}

		if record.DistanceKm <= 0 {
			jsonError(w, http.StatusBadRequest, "骑行距离必须大于0")
			return
		}

		parsedDate, _ := time.Parse("2006-01-02", record.RideDate)
		monthStr := parsedDate.Format("2006-01")

		var challenge Challenge
		err = db.QueryRow("SELECT id, month, target_km, signup_deadline FROM challenges WHERE month = ?", monthStr).Scan(
			&challenge.ID, &challenge.Month, &challenge.TargetKm, &challenge.SignupDeadline)
		if err != nil {
			if err == sql.ErrNoRows {
				jsonError(w, http.StatusBadRequest, fmt.Sprintf("%s 月份没有挑战活动", monthStr))
				return
			}
			jsonError(w, http.StatusInternalServerError, err.Error())
			return
		}

		var isSignedUp bool
		err = db.QueryRow("SELECT EXISTS(SELECT 1 FROM signups WHERE challenge_id = ? AND member_id = ?)",
			challenge.ID, record.MemberID).Scan(&isSignedUp)
		if err != nil {
			jsonError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if !isSignedUp {
			jsonError(w, http.StatusBadRequest, "您还未报名该月的挑战，请先报名")
			return
		}

		record.ChallengeID = challenge.ID
		record.CreatedAt = time.Now().Format("2006-01-02 15:04:05")

		result, err := db.Exec(`
			INSERT INTO ride_records (member_id, challenge_id, ride_date, distance_km, route_desc, created_at)
			VALUES (?, ?, ?, ?, ?, ?)
		`, record.MemberID, record.ChallengeID, record.RideDate, record.DistanceKm, record.RouteDesc, record.CreatedAt)
		if err != nil {
			jsonError(w, http.StatusInternalServerError, err.Error())
			return
		}

		id, _ := result.LastInsertId()
		record.ID = int(id)

		var memberName string
		db.QueryRow("SELECT nickname FROM members WHERE id = ?", record.MemberID).Scan(&memberName)
		record.MemberName = memberName
		record.ChallengeMonth = challenge.Month

		jsonResponse(w, http.StatusCreated, record)
	}
}

func handleLeaderboard(w http.ResponseWriter, r *http.Request) {
	enableCors(&w)
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	challengeIDStr := r.URL.Query().Get("challenge_id")
	if challengeIDStr == "" {
		jsonError(w, http.StatusBadRequest, "缺少 challenge_id 参数")
		return
	}
	challengeID, err := strconv.Atoi(challengeIDStr)
	if err != nil {
		jsonError(w, http.StatusBadRequest, "challenge_id 格式错误")
		return
	}

	var targetKm float64
	err = db.QueryRow("SELECT target_km FROM challenges WHERE id = ?", challengeID).Scan(&targetKm)
	if err != nil {
		if err == sql.ErrNoRows {
			jsonError(w, http.StatusNotFound, "挑战不存在")
			return
		}
		jsonError(w, http.StatusInternalServerError, err.Error())
		return
	}

	rows, err := db.Query(`
		SELECT m.id, m.nickname, m.bike_type,
			COALESCE(SUM(r.distance_km), 0) as total_km,
			COUNT(r.id) as ride_count
		FROM signups s
		JOIN members m ON s.member_id = m.id
		LEFT JOIN ride_records r ON s.member_id = r.member_id AND s.challenge_id = r.challenge_id
		WHERE s.challenge_id = ?
		GROUP BY m.id, m.nickname, m.bike_type
		ORDER BY total_km DESC, s.signed_up_at ASC
	`, challengeID)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	var entries []LeaderboardEntry
	rank := 1
	for rows.Next() {
		var e LeaderboardEntry
		err := rows.Scan(&e.MemberID, &e.MemberName, &e.BikeType, &e.TotalKm, &e.RideCount)
		if err != nil {
			jsonError(w, http.StatusInternalServerError, err.Error())
			return
		}
		e.Rank = rank
		e.TargetKm = targetKm
		if targetKm > 0 {
			e.Progress = (e.TotalKm / targetKm) * 100
		}
		entries = append(entries, e)
		rank++
	}

	jsonResponse(w, http.StatusOK, entries)
}

func handleAchieved(w http.ResponseWriter, r *http.Request) {
	enableCors(&w)
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	challengeIDStr := r.URL.Query().Get("challenge_id")
	if challengeIDStr == "" {
		jsonError(w, http.StatusBadRequest, "缺少 challenge_id 参数")
		return
	}
	challengeID, err := strconv.Atoi(challengeIDStr)
	if err != nil {
		jsonError(w, http.StatusBadRequest, "challenge_id 格式错误")
		return
	}

	var targetKm float64
	err = db.QueryRow("SELECT target_km FROM challenges WHERE id = ?", challengeID).Scan(&targetKm)
	if err != nil {
		if err == sql.ErrNoRows {
			jsonError(w, http.StatusNotFound, "挑战不存在")
			return
		}
		jsonError(w, http.StatusInternalServerError, err.Error())
		return
	}

	rows, err := db.Query(`
		SELECT m.id, m.nickname, m.bike_type,
			COALESCE(SUM(r.distance_km), 0) as total_km,
			MIN(r.created_at) as first_ride_at
		FROM signups s
		JOIN members m ON s.member_id = m.id
		JOIN ride_records r ON s.member_id = r.member_id AND s.challenge_id = r.challenge_id
		WHERE s.challenge_id = ?
		GROUP BY m.id, m.nickname, m.bike_type
		HAVING total_km >= ?
		ORDER BY total_km DESC
	`, challengeID, targetKm)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	var achieved []AchievedMember
	for rows.Next() {
		var a AchievedMember
		var firstRideAt sql.NullString
		err := rows.Scan(&a.MemberID, &a.MemberName, &a.BikeType, &a.TotalKm, &firstRideAt)
		if err != nil {
			jsonError(w, http.StatusInternalServerError, err.Error())
			return
		}
		a.TargetKm = targetKm
		if firstRideAt.Valid {
			a.AchievedAt = firstRideAt.String
		}
		achieved = append(achieved, a)
	}

	jsonResponse(w, http.StatusOK, achieved)
}
