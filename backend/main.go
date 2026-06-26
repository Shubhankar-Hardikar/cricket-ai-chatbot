package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

type ChatRequest struct {
	Message string `json:"message"`
}

type GroqMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type GroqRequest struct {
	Model    string        `json:"model"`
	Messages []GroqMessage `json:"messages"`
}

type GroqResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

// CricketData API response structures
type PlayerSearchResponse struct {
	Data []struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		Country string `json:"country"`
	} `json:"data"`
	Status string `json:"status"`
}

type PlayerInfoResponse struct {
	Data struct {
		Name         string `json:"name"`
		DateOfBirth  string `json:"dateOfBirth"`
		Role         string `json:"role"`
		BattingStyle string `json:"battingStyle"`
		BowlingStyle string `json:"bowlingStyle"`
		PlaceOfBirth string `json:"placeOfBirth"`
		Country      string `json:"country"`
		Stats        []struct {
			Fn        string `json:"fn"`
			Matchtype string `json:"matchtype"`
			Stat      string `json:"stat"`
			Value     string `json:"value"`
		} `json:"stats"`
	} `json:"data"`
	Status string `json:"status"`
}

func getCricketContext() string {
	return `You are an expert cricket analyst AI with deep knowledge of cricket history, statistics, and strategy.
Answer only cricket-related questions. If asked anything unrelated to cricket, politely say you only discuss cricket.
Be conversational, expert, and engaging. When you have live stats data, use it to give precise accurate answers.
Always cite specific numbers when available — centuries, averages, strike rates etc.`
}

func makeHTTPRequest(url string) ([]byte, error) {
	client := &http.Client{}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "CricketAIChatbot/1.0 (educational project; contact@cricket-ai.com)")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

// Step 1: Wikipedia search
func fetchWikipedia(query string) string {
	cricketKeywords := []string{
		"tell me about", "who is", "stats of", "career of",
		"history of", "explain", "what is", "compare",
		"how many", "centuries", "wickets", "runs",
	}
	cleanQuery := strings.ToLower(query)
	for _, keyword := range cricketKeywords {
		cleanQuery = strings.ReplaceAll(cleanQuery, keyword, "")
	}
	cleanQuery = strings.TrimSpace(cleanQuery)

	log.Println("🔍 Wikipedia search for:", cleanQuery)

	searchURL := fmt.Sprintf(
		"https://en.wikipedia.org/w/api.php?action=query&list=search&srsearch=%s+cricket&format=json&srlimit=1",
		strings.ReplaceAll(cleanQuery, " ", "+"),
	)

	body, err := makeHTTPRequest(searchURL)
	if err != nil {
		log.Println("❌ Wikipedia search failed:", err)
		return ""
	}

	var searchResult struct {
		Query struct {
			Search []struct {
				Title string `json:"title"`
			} `json:"search"`
		} `json:"query"`
	}

	if err := json.Unmarshal(body, &searchResult); err != nil || len(searchResult.Query.Search) == 0 {
		log.Println("❌ No Wikipedia results found")
		return ""
	}

	pageTitle := searchResult.Query.Search[0].Title
	summaryURL := fmt.Sprintf(
		"https://en.wikipedia.org/api/rest_v1/page/summary/%s",
		strings.ReplaceAll(pageTitle, " ", "_"),
	)

	body2, err := makeHTTPRequest(summaryURL)
	if err != nil {
		return ""
	}

	var summary struct {
		Extract string `json:"extract"`
		Title   string `json:"title"`
	}

	if err := json.Unmarshal(body2, &summary); err != nil || summary.Extract == "" {
		return ""
	}

	log.Println("✅ Wikipedia found:", summary.Title)
	return fmt.Sprintf("BACKGROUND INFO from Wikipedia about %s:\n%s", summary.Title, summary.Extract)
}

// Step 2: CricketData.org — search player then get stats
func fetchCricketStats(query string, apiKey string) string {
	// Extract player name from query
	cricketKeywords := []string{
		"tell me about", "who is", "stats of", "career of",
		"how many centuries does", "how many wickets does",
		"how many runs does", "what is the average of",
		"compare", "history of", "explain", "what is",
	}
	cleanQuery := strings.ToLower(query)
	for _, keyword := range cricketKeywords {
		cleanQuery = strings.ReplaceAll(cleanQuery, keyword, "")
	}
	// Remove common trailing words
	cleanQuery = strings.ReplaceAll(cleanQuery, " have", "")
	cleanQuery = strings.ReplaceAll(cleanQuery, " in odi", "")
	cleanQuery = strings.ReplaceAll(cleanQuery, " in test", "")
	cleanQuery = strings.ReplaceAll(cleanQuery, " in t20", "")
	cleanQuery = strings.ReplaceAll(cleanQuery, " in ipl", "")
	cleanQuery = strings.TrimSpace(cleanQuery)

	log.Println("🏏 CricketData search for:", cleanQuery)

	// Remove "cricket" word added by Wikipedia cleaning
	cleanQuery = strings.ReplaceAll(cleanQuery, "cricket", "")
	cleanQuery = strings.TrimSpace(cleanQuery)

	// Step 2a — Search for player ID
	searchURL := fmt.Sprintf(
		"https://api.cricapi.com/v1/players?apikey=%s&offset=0&search=%s",
		apiKey,
		strings.ReplaceAll(cleanQuery, " ", "+"),
	)

	body, err := makeHTTPRequest(searchURL)
	if err != nil {
		log.Println("❌ CricketData player search failed:", err)
		return ""
	}

	var searchResp PlayerSearchResponse
	if err := json.Unmarshal(body, &searchResp); err != nil || searchResp.Status != "success" {
		log.Println("❌ CricketData search parse failed")
		return ""
	}
	log.Println("🔎 CricketData search results:")
	for _, p := range searchResp.Data {
		log.Println("  -", p.Name, "|", p.Country, "|", p.ID)
	}

	// Find Indian player (to avoid wrong country matches)
	var playerID string
	var playerName string
	for _, p := range searchResp.Data {
		if p.Country == "India" {
			playerID = p.ID
			playerName = p.Name
			break
		}
	}

	// If no Indian player found, take first result
	if playerID == "" && len(searchResp.Data) > 0 {
		playerID = searchResp.Data[0].ID
		playerName = searchResp.Data[0].Name
	}

	if playerID == "" {
		log.Println("❌ No player found in CricketData")
		return ""
	}

	log.Println("✅ Found player:", playerName, "ID:", playerID)

	// Step 2b — Get detailed stats
	infoURL := fmt.Sprintf(
		"https://api.cricapi.com/v1/players_info?apikey=%s&id=%s",
		apiKey, playerID,
	)

	body2, err := makeHTTPRequest(infoURL)
	if err != nil {
		log.Println("❌ CricketData stats fetch failed:", err)
		return ""
	}

	var infoResp PlayerInfoResponse
	if err := json.Unmarshal(body2, &infoResp); err != nil || infoResp.Status != "success" {
		log.Println("❌ CricketData stats parse failed")
		return ""
	}

	player := infoResp.Data

	// Build a clean stats summary
	statsMap := make(map[string]map[string]string)
	for _, s := range player.Stats {
		mt := strings.TrimSpace(s.Matchtype)
		st := strings.TrimSpace(s.Stat)
		val := strings.TrimSpace(s.Value)
		if statsMap[mt] == nil {
			statsMap[mt] = make(map[string]string)
		}
		statsMap[mt][st] = val
	}

	result := fmt.Sprintf("LIVE STATS from CricketData.org for %s (%s):\n", player.Name, player.Country)
	result += fmt.Sprintf("Role: %s | Batting: %s | Bowling: %s\n", player.Role, player.BattingStyle, player.BowlingStyle)
	result += fmt.Sprintf("Born: %s | From: %s\n\n", player.DateOfBirth[:10], player.PlaceOfBirth)

	formats := []string{"test", "odi", "t20", "ipl"}
	formatNames := map[string]string{"test": "TEST", "odi": "ODI", "t20": "T20I", "ipl": "IPL"}

	for _, format := range formats {
		stats := statsMap[format]
		if len(stats) == 0 {
			continue
		}
		result += fmt.Sprintf("📊 %s BATTING:\n", formatNames[format])
		if v := stats["m"]; v != "" {
			result += fmt.Sprintf("  Matches: %s\n", v)
		}
		if v := stats["runs"]; v != "" {
			result += fmt.Sprintf("  Runs: %s\n", v)
		}
		if v := stats["avg"]; v != "" {
			result += fmt.Sprintf("  Average: %s\n", v)
		}
		if v := stats["sr"]; v != "" {
			result += fmt.Sprintf("  Strike Rate: %s\n", v)
		}
		if v := stats["hs"]; v != "" {
			result += fmt.Sprintf("  Highest Score: %s\n", v)
		}
		if v := stats["100"]; v != "" {
			result += fmt.Sprintf("  Centuries: %s\n", v)
		}
		if v := stats["100s"]; v != "" {
			result += fmt.Sprintf("  Centuries: %s\n", v)
		}
		if v := stats["50"]; v != "" {
			result += fmt.Sprintf("  Fifties: %s\n", v)
		}
		if v := stats["50s"]; v != "" {
			result += fmt.Sprintf("  Fifties: %s\n", v)
		}
		if v := stats["6s"]; v != "" {
			result += fmt.Sprintf("  Sixes: %s\n", v)
		}
		result += "\n"
	}

	log.Println("✅ CricketData stats fetched for:", player.Name)
	return result
}

// isPlayerQuery checks if the question is about a specific player
func isPlayerQuery(query string) bool {
	playerKeywords := []string{
		"tell me about", "who is", "stats", "centuries", "wickets",
		"runs", "average", "career", "compare", "batting", "bowling",
		"how many", "record", "score", "ipl", "test", "odi", "t20",
	}
	lower := strings.ToLower(query)
	for _, kw := range playerKeywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

func callGroq(apiKey string, systemContext string, userMessage string) (string, error) {
	reqBody := GroqRequest{
		Model: "llama-3.3-70b-versatile",
		Messages: []GroqMessage{
			{Role: "system", Content: systemContext},
			{Role: "user", Content: userMessage},
		},
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", "https://api.groq.com/openai/v1/chat/completions", bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var groqResp GroqResponse
	if err := json.Unmarshal(body, &groqResp); err != nil {
		return "", err
	}
	if len(groqResp.Choices) == 0 {
		return "", fmt.Errorf("no choices in response")
	}

	return groqResp.Choices[0].Message.Content, nil
}

func main() {
	godotenv.Load()

	groqKey := os.Getenv("GROQ_API_KEY")
	if groqKey == "" {
		log.Fatal("GROQ_API_KEY not set")
	}
	log.Println("Using Groq API key starting with:", groqKey[:10])

	cricketDataKey := os.Getenv("CRICKETDATA_API_KEY")
	if cricketDataKey == "" {
		log.Println("⚠️ CRICKETDATA_API_KEY not set — will use Wikipedia only")
	}

	router := gin.Default()

	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "Cricket AI is running!"})
	})

	router.POST("/chat", func(c *gin.Context) {
		var req ChatRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
			return
		}

		// Build context starting with base cricket knowledge
		context := getCricketContext()
		dataSource := "base knowledge"

		// Step 1 — Always try Wikipedia first (free, unlimited)
		wikiData := fetchWikipedia(req.Message)
		if wikiData != "" {
			context += "\n\n" + wikiData
			dataSource = "Wikipedia"
			log.Println("✅ Using Wikipedia data")
		}

		// Step 2 — If it's a player/stats query AND Wikipedia didn't give stats,
		// use CricketData.org as fallback (costs 2 API calls)
		needsCricketData := isPlayerQuery(req.Message) && cricketDataKey != "" &&
			(wikiData == "" || strings.Contains(strings.ToLower(req.Message), "how many") ||
				strings.Contains(strings.ToLower(req.Message), "centuries") ||
				strings.Contains(strings.ToLower(req.Message), "wickets") ||
				strings.Contains(strings.ToLower(req.Message), "runs") ||
				strings.Contains(strings.ToLower(req.Message), "average") ||
				strings.Contains(strings.ToLower(req.Message), "stats"))

		if needsCricketData {
			log.Println("📊 Fetching live stats from CricketData.org...")
			cricketStats := fetchCricketStats(req.Message, cricketDataKey)
			if cricketStats != "" {
				context += "\n\n" + cricketStats
				dataSource = "Wikipedia + CricketData.org live stats"
				log.Println("✅ Using CricketData.org stats")
			}
		}

		log.Println("💬 Answering using:", dataSource)

		reply, err := callGroq(groqKey, context, req.Message)
		if err != nil {
			log.Println("Groq error:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "AI failed to respond"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"reply": reply, "source": dataSource})
	})

	log.Println("🏏 Cricket AI backend running on http://localhost:8080")
	router.Run(":8080")
}
