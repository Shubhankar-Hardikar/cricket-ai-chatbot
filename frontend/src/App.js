import { useState, useEffect, useRef } from "react";

function App() {
  const [messages, setMessages] = useState([
    {
      role: "bot",
      text: "🏏 Hey! I'm your Cricket AI Analyst. Ask me anything about cricket — player stats, match analysis, rules, IPL standings and more!",
    },
  ]);
  const [input, setInput] = useState("");
  const [loading, setLoading] = useState(false);
  const bottomRef = useRef(null);

  // Auto scroll to latest message
  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [messages]);

  const sendMessage = async () => {
    // Don't send empty messages
    if (!input.trim()) return;

    // Add user message to chat
    const userMessage = { role: "user", text: input };
    setMessages((prev) => [...prev, userMessage]);
    setInput("");
    setLoading(true);

    try {
      // Call your Go backend
      const response = await fetch("http://localhost:8080/chat", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ message: input }),
      });

      const data = await response.json();

      // Add AI response to chat
      setMessages((prev) => [
        ...prev,
        { role: "bot", text: data.reply },
      ]);
    } catch (error) {
      setMessages((prev) => [
        ...prev,
        { role: "bot", text: "Sorry, I couldn't connect to the server. Make sure the backend is running!" },
      ]);
    }

    setLoading(false);
  };

  // Send message when Enter key is pressed
  const handleKeyDown = (e) => {
    if (e.key === "Enter") sendMessage();
  };

  return (
    <div style={styles.page}>
      {/* Header */}
      <div style={styles.header}>
        <div style={styles.headerLeft}>
          <div style={styles.avatar}>🏏</div>
          <div>
            <div style={styles.headerTitle}>Cricket AI Analyst</div>
            <div style={styles.headerSub}>Powered by Groq · LLaMA 3.3</div>
          </div>
        </div>
        <div style={styles.onlineDot} />
      </div>

      {/* Suggested questions */}
      <div style={styles.suggestions}>
        {[
          "Compare Virat Kohli and Rohit Sharma",
          "Explain the DLS method",
          "Who is the best IPL team in 2026?",
          "What is a Super Over?",
        ].map((q, i) => (
          <button
            key={i}
            style={styles.suggestionBtn}
            onClick={() => {
              setInput(q);
            }}
          >
            {q}
          </button>
        ))}
      </div>

      {/* Chat messages */}
      <div style={styles.chatBox}>
        {messages.map((msg, i) => (
          <div
            key={i}
            style={{
              ...styles.messageRow,
              justifyContent: msg.role === "user" ? "flex-end" : "flex-start",
            }}
          >
            {msg.role === "bot" && (
              <div style={styles.botAvatar}>🏏</div>
            )}
            <div
              style={{
                ...styles.bubble,
                background: msg.role === "user" ? "#1a3a5c" : "#ffffff",
                color: msg.role === "user" ? "#ffffff" : "#1a1a1a",
                borderRadius:
                  msg.role === "user"
                    ? "18px 18px 4px 18px"
                    : "18px 18px 18px 4px",
              }}
            >
              {msg.text}
            </div>
          </div>
        ))}

        {/* Loading dots while AI is thinking */}
        {loading && (
          <div style={{ ...styles.messageRow, justifyContent: "flex-start" }}>
            <div style={styles.botAvatar}>🏏</div>
            <div style={{ ...styles.bubble, background: "#ffffff" }}>
              <span style={styles.dot} />
              <span style={{ ...styles.dot, animationDelay: "0.2s" }} />
              <span style={{ ...styles.dot, animationDelay: "0.4s" }} />
            </div>
          </div>
        )}

        <div ref={bottomRef} />
      </div>

      {/* Input area */}
      <div style={styles.inputArea}>
        <input
          style={styles.input}
          value={input}
          onChange={(e) => setInput(e.target.value)}
          onKeyDown={handleKeyDown}
          placeholder="Ask anything about cricket..."
        />
        <button
          style={{
            ...styles.sendBtn,
            opacity: loading || !input.trim() ? 0.5 : 1,
          }}
          onClick={sendMessage}
          disabled={loading || !input.trim()}
        >
          ➤
        </button>
      </div>
    </div>
  );
}

const styles = {
  page: {
    display: "flex",
    flexDirection: "column",
    height: "100vh",
    background: "#f0f4f8",
    fontFamily: "'Segoe UI', sans-serif",
    maxWidth: 800,
    margin: "0 auto",
  },
  header: {
    background: "#1a3a5c",
    padding: "16px 20px",
    display: "flex",
    alignItems: "center",
    justifyContent: "space-between",
  },
  headerLeft: {
    display: "flex",
    alignItems: "center",
    gap: 12,
  },
  avatar: {
    width: 42,
    height: 42,
    borderRadius: "50%",
    background: "#ffffff22",
    display: "flex",
    alignItems: "center",
    justifyContent: "center",
    fontSize: 20,
  },
  headerTitle: {
    color: "#ffffff",
    fontWeight: 700,
    fontSize: 16,
  },
  headerSub: {
    color: "#ffffff88",
    fontSize: 12,
    marginTop: 2,
  },
  onlineDot: {
    width: 10,
    height: 10,
    borderRadius: "50%",
    background: "#2ecc71",
  },
  suggestions: {
    display: "flex",
    gap: 8,
    padding: "12px 16px",
    overflowX: "auto",
    background: "#ffffff",
    borderBottom: "1px solid #e8e8e8",
  },
  suggestionBtn: {
    padding: "6px 14px",
    borderRadius: 99,
    border: "1.5px solid #1a3a5c",
    background: "#ffffff",
    color: "#1a3a5c",
    fontSize: 12,
    cursor: "pointer",
    whiteSpace: "nowrap",
    fontWeight: 500,
  },
  chatBox: {
    flex: 1,
    overflowY: "auto",
    padding: "20px 16px",
    display: "flex",
    flexDirection: "column",
    gap: 12,
  },
  messageRow: {
    display: "flex",
    alignItems: "flex-end",
    gap: 8,
  },
  botAvatar: {
    width: 32,
    height: 32,
    borderRadius: "50%",
    background: "#1a3a5c",
    display: "flex",
    alignItems: "center",
    justifyContent: "center",
    fontSize: 14,
    flexShrink: 0,
  },
  bubble: {
    maxWidth: "70%",
    padding: "12px 16px",
    fontSize: 14,
    lineHeight: 1.6,
    boxShadow: "0 1px 4px rgba(0,0,0,0.08)",
  },
  dot: {
    display: "inline-block",
    width: 8,
    height: 8,
    borderRadius: "50%",
    background: "#aaa",
    margin: "0 2px",
    animation: "bounce 1s infinite",
  },
  inputArea: {
    display: "flex",
    gap: 10,
    padding: "16px",
    background: "#ffffff",
    borderTop: "1px solid #e8e8e8",
  },
  input: {
    flex: 1,
    padding: "12px 16px",
    borderRadius: 99,
    border: "1.5px solid #ddd",
    fontSize: 14,
    outline: "none",
    fontFamily: "'Segoe UI', sans-serif",
  },
  sendBtn: {
    width: 46,
    height: 46,
    borderRadius: "50%",
    background: "#1a3a5c",
    color: "#ffffff",
    border: "none",
    fontSize: 18,
    cursor: "pointer",
    display: "flex",
    alignItems: "center",
    justifyContent: "center",
  },
};

export default App;