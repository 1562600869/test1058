package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

func main() {
	port := flag.String("port", "4563", "Port to run the server on")
	flag.Parse()

	initDB()
	defer db.Close()

	http.HandleFunc("/api/members", handleMembers)
	http.HandleFunc("/api/challenges", handleChallenges)
	http.HandleFunc("/api/signups", handleSignups)
	http.HandleFunc("/api/ride-records", handleRideRecords)
	http.HandleFunc("/api/leaderboard", handleLeaderboard)
	http.HandleFunc("/api/achieved", handleAchieved)

	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)

	exePath, _ := os.Executable()
	workDir := filepath.Dir(exePath)
	fmt.Printf("🚴 骑行挑战社区工具启动中...\n")
	fmt.Printf("端口: %s\n", *port)
	fmt.Printf("工作目录: %s\n", workDir)
	fmt.Printf("请在浏览器打开 http://localhost:%s\n", *port)
	log.Fatal(http.ListenAndServe(":"+*port, nil))
}
