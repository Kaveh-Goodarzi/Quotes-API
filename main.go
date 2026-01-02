package main

import (
	"math/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

var quotes = []string{
	"Programming isn't about what you know; it's about what you can figure out. - Chris Pine",
	"The only way to learn a new programming language is by writing programs in it. - Dennis Ritchie",
	"Sometimes it's better to leave something alone, to pause, and that's very true of programming. - Joyce Wheeler",
	"First, solve the problem. Then, write the code. - John Johnson",
	"Any fool can write code that a computer can understand. Good programmers write code that humans can understand. - Martin Fowler",
	"Clean code always looks like it was written by someone who cares. - Robert C. Martin",
	"Code is like humor. When you have to explain it, it’s bad. - Cory House",
	"Programming is the art of telling another human what one wants the computer to do. - Donald Knuth",
	"Simplicity is the soul of efficiency. - Austin Freeman",
	"Make it work, make it right, make it fast. - Kent Beck",
	"The best error message is the one that never shows up. - Thomas Fuchs",
	"Software is a great combination between artistry and engineering. - Bill Gates",
	"Give a man a program, frustrate him for a day. Teach a man to program, frustrate him for a lifetime. - Muhammad Waseem",
	"Truth can only be found in one place: the code. - Robert C. Martin",
	"Software and cathedrals are much the same – first we build them, then we pray. - Sam Redwine",
	"Programming is thinking, not typing. - Casey Patton",
	"Good code is its own best documentation. - Steve McConnell",
}

type QuoteResponse struct {
	Quote     string `json:"quote"`
	Timestamp string `json:"timestamp"`
	Language  string `json:"language"`
	Total     int    `json:"total"`
}

func main() {
	rand.Seed(time.Now().UnixNano())

	http.HandleFunc("/api/quote", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")

		randomIndex := rand.Intn(len(quotes))
		selectedQuote := quotes[randomIndex]

		response := QuoteResponse{
			Quote:     selectedQuote,
			Timestamp: time.Now().Format("2026-01-02 16:43:15"),
			Language:  "English",
			Total:     len(quotes),
		}

		json.NewEncoder(w).Encode(response)
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		html := `
		<!DOCTYPE html>
		<html>
		<head>
		<title>📜 Go Quotes API</title>
		<style>
			body { font-family: Arial, sans-serif; max-width: 800px; margin: 40px auto; padding: 20px; }
			.code { background: #f4f4f4; padding: 10px; border-radius: 5px; font-family: monospace; }
			.btn { background: #007d9c; color: white; padding: 10px 20px; border: none; border-radius: 5px; cursor: pointer; }
		</style>
		</head>
		<body>
		<h1>📜 Go Quotes API</h1>
		<p>A simple REST API that returns random programming quotes</p>
		
		<h2>📚 Usage</h2>
		<div class="code">
			GET /api/quote
		</div>
		
		<h2>🔗 Try It</h2>
		<button class="btn" onclick="getQuote()">Get Random Quote</button>
		<div id="result" style="margin-top: 20px; padding: 15px; background: #f9f9f9; border-radius: 5px;"></div>
		
		<script>
			async function getQuote() {
			const res = await fetch('/api/quote');
			const data = await res.json();
			document.getElementById('result').innerHTML = 
			'<strong>' + data.quote + '</strong><br>' +
			'<small>Timestamp: ' + data.timestamp + '</small>';
			}
		</script>
		
		<h2>📁 GitHub</h2>
		<p>Add this to your portfolio: <code>go-quotes-api</code></p>
		</body>
		</html>
		`

		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, html)
	})

	http.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":   "running",
			"service":  "quotes-api",
			"version":  "1.0.0",
			"uptime":   time.Now().Format("2026-01-02 16:43:15"),
			"endpoint": []string{"api/quote", "api/status"},
		})
	})

	fmt.Println("🚀 Quotes API is running on http://localhost:8080")
	fmt.Println("📌 Endpoints:")
	fmt.Println("   • http://localhost:8080/          - Homepage")
	fmt.Println("   • http://localhost:8080/api/quote - Get random quote")
	fmt.Println("   • http://localhost:8080/api/status - API status")
}
