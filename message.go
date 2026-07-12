package gohaiku

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func User(content string) Message {
	return Message{Role: "user", Content: content}
}

func Assistant(content string) Message {
	return Message{Role: "assistant", Content: content}
}
