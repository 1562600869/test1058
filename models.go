package main

type Member struct {
	ID       int    `json:"id"`
	Nickname string `json:"nickname"`
	BikeType string `json:"bike_type"`
}

type Challenge struct {
	ID              int     `json:"id"`
	Month           string  `json:"month"`
	TargetKm        float64 `json:"target_km"`
	SignupDeadline  string  `json:"signup_deadline"`
	CreatedAt       string  `json:"created_at"`
}

type Signup struct {
	ID           int    `json:"id"`
	ChallengeID  int    `json:"challenge_id"`
	MemberID     int    `json:"member_id"`
	MemberName   string `json:"member_name,omitempty"`
	BikeType     string `json:"bike_type,omitempty"`
	SignedUpAt   string `json:"signed_up_at"`
}

type RideRecord struct {
	ID              int     `json:"id"`
	MemberID        int     `json:"member_id"`
	ChallengeID     int     `json:"challenge_id"`
	MemberName      string  `json:"member_name,omitempty"`
	ChallengeMonth  string  `json:"challenge_month,omitempty"`
	RideDate        string  `json:"ride_date"`
	DistanceKm      float64 `json:"distance_km"`
	RouteDesc       string  `json:"route_desc"`
	CreatedAt       string  `json:"created_at"`
}

type LeaderboardEntry struct {
	Rank         int     `json:"rank"`
	MemberID     int     `json:"member_id"`
	MemberName   string  `json:"member_name"`
	BikeType     string  `json:"bike_type"`
	TotalKm      float64 `json:"total_km"`
	TargetKm     float64 `json:"target_km"`
	Progress     float64 `json:"progress"`
	RideCount    int     `json:"ride_count"`
}

type AchievedMember struct {
	MemberID   int     `json:"member_id"`
	MemberName string  `json:"member_name"`
	BikeType   string  `json:"bike_type"`
	TotalKm    float64 `json:"total_km"`
	TargetKm   float64 `json:"target_km"`
	AchievedAt string  `json:"achieved_at"`
}

var validBikeTypes = map[string]bool{
	"公路": true,
	"山地": true,
	"城市": true,
	"折叠": true,
}

func isValidBikeType(bikeType string) bool {
	return validBikeTypes[bikeType]
}
