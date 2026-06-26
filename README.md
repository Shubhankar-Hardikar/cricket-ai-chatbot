# 🏏 Cricket AI Chatbot

A full-stack AI-powered cricket analyst chatbot built with Go, React.js, and Groq AI.

## Features
- Ask anything about cricket — player stats, match analysis, IPL, rules
- Live data from Wikipedia and CricketData.org
- Powered by LLaMA 3.3 via Groq AI
- Built with Go + Gin backend and React.js frontend

## Tech Stack
- **Backend:** Go, Gin framework, REST APIs
- **Frontend:** React.js
- **AI:** Groq API (LLaMA 3.3)
- **Data:** Wikipedia API, CricketData.org API

## Setup

### Backend
1. Go to `backend/` folder
2. Copy `.env.example` to `.env` and add your API keys
3. Run `go mod tidy`
4. Run `go run main.go`

### Frontend
1. Go to `frontend/` folder
2. Run `npm install`
3. Run `npm start`

## API Keys Required
- Groq API key — https://console.groq.com
- CricketData API key — https://cricketdata.org

## Author
Shubhankar Hardikar