package main

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	"github.com/hidevopsio/agent-starters/eino"
	"github.com/hidevopsio/hiboot/pkg/app"
	"github.com/hidevopsio/hiboot/pkg/app/web"
	"github.com/hidevopsio/hiboot/pkg/at"
	"github.com/hidevopsio/hiboot/pkg/log"
	"github.com/hidevopsio/hiboot/pkg/model"
	"github.com/hidevopsio/hiboot/pkg/starter/actuator"

	// Import eino-starter for auto-configuration
	_ "github.com/hidevopsio/agent-starters/eino"
	"github.com/hidevopsio/agent-starters/eino/agent"
)

// Session holds conversation state
type Session struct {
	ID         string
	Messages   []*schema.Message
	WorkingDir string
	Provider   string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// SessionStore manages chat sessions
type SessionStore struct {
	mu       sync.RWMutex
	sessions map[string]*Session
}

// NewSessionStore creates a new session store
func NewSessionStore() *SessionStore {
	return &SessionStore{
		sessions: make(map[string]*Session),
	}
}

// Get retrieves a session by ID
func (s *SessionStore) Get(id string) *Session {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.sessions[id]
}

// Create creates a new session
func (s *SessionStore) Create() *Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	session := &Session{
		ID:        uuid.New().String(),
		Messages:  make([]*schema.Message, 0),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	s.sessions[session.ID] = session
	return session
}

// AddMessage adds a message to the session
func (s *SessionStore) AddMessage(sessionID string, msg *schema.Message) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if session, ok := s.sessions[sessionID]; ok {
		session.Messages = append(session.Messages, msg)
		session.UpdatedAt = time.Now()
	}
}

// Global session store
var sessionStore = NewSessionStore()

// truncate truncates a string to max length
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// isToolOutput checks if content looks like tool output (not assistant text)
func isToolOutput(content string) bool {
	trimmed := strings.TrimSpace(content)
	// JSON response from tools
	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
		return true
	}
	// HTTP tool output
	if strings.HasPrefix(trimmed, "Status:") || strings.HasPrefix(trimmed, "<!DOCTYPE") || strings.HasPrefix(trimmed, "<html") {
		return true
	}
	// Shell/command output patterns
	if strings.HasPrefix(trimmed, "total ") || strings.HasPrefix(trimmed, "drwx") || strings.HasPrefix(trimmed, "-rw") {
		return true
	}
	return false
}

func init() {
	// Register the controller
	app.Register(newChatController)
}

// ChatController handles chat requests
type ChatController struct {
	at.RestController

	at.RequestMapping `value:"/chat"`

	factory *agent.Factory
}

// newChatController creates the controller with injected dependencies
func newChatController(factory *agent.Factory) *ChatController {
	return &ChatController{factory: factory}
}

// ChatRequest represents a chat request
type ChatRequest struct {
	at.RequestBody

	SessionID  string `json:"session_id,omitempty"` // empty = new session
	Message    string `json:"message"`
	Provider   string `json:"provider,omitempty"`
	WorkingDir string `json:"working_dir,omitempty"`
}

// ChatResponseData holds the response payload
type ChatResponseData struct {
	SessionID string `json:"session_id"`
	Message   string `json:"message"`
}

// ChatResponse represents a chat response
type ChatResponse struct {
	model.BaseResponse

	Data *ChatResponseData `json:"data,omitempty"`
}

// Chat handles POST /chat requests
func (c *ChatController) Chat(_ struct {
	at.PostMapping `value:"/"`
}, request *ChatRequest) (response *ChatResponse, err error) {
	ctx := context.Background()
	response = new(ChatResponse)

	// Get or create session
	var session *Session
	if request.SessionID != "" {
		session = sessionStore.Get(request.SessionID)
		if session == nil {
			response.SetCode(400)
			response.SetMessage("Invalid session_id")
			return
		}
	} else {
		session = sessionStore.Create()
	}
	response.Data = &ChatResponseData{SessionID: session.ID}

	// Update session settings if provided
	if request.WorkingDir != "" {
		session.WorkingDir = request.WorkingDir
	}
	if request.Provider != "" {
		session.Provider = request.Provider
	}

	// Create agent with session settings
	opts := []agent.Option{agent.WithName("chat-assistant")}
	if session.Provider != "" {
		opts = append(opts, agent.WithProvider(session.Provider))
	}
	if session.WorkingDir != "" {
		opts = append(opts, agent.WithWorkingDir(session.WorkingDir))
	}
	var chatAgent adk.Agent
	chatAgent, err = c.factory.ReAct(ctx, opts...)
	if err != nil {
		response.SetCode(500)
		response.SetMessage(err.Error())
		return
	}

	// Add user message to session
	userMsg := &schema.Message{
		Role:    schema.User,
		Content: request.Message,
	}
	sessionStore.AddMessage(session.ID, userMsg)

	// Build messages for this request (copy to avoid race)
	messages := make([]*schema.Message, len(session.Messages))
	copy(messages, session.Messages)

	// Debug: log message history
	log.Infof("[chat] Session %s: Sending %d messages", session.ID, len(messages))
	for i, msg := range messages {
		log.Infof("[chat] Session %s: Message[%d] Role=%s Content=%s", session.ID, i, msg.Role, truncate(msg.Content, 100))
	}

	// Run agent with conversation history
	runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: chatAgent})
	iter := runner.Run(ctx, messages)

	var result string
	var lastAssistantContent string
	eventCount := 0
	for {
		event, ok := iter.Next()
		if !ok {
			log.Infof("[chat] Session %s: Iterator ended after %d events", session.ID, eventCount)
			break
		}
		eventCount++
		log.Infof("[chat] Session %s Event %d: AgentName=%s", session.ID, eventCount, event.AgentName)

		// Check for errors in event
		if event.Err != nil {
			log.Errorf("[chat] Session %s Agent error: %v", session.ID, event.Err)
			response.SetCode(500)
			response.SetMessage("Agent error: " + event.Err.Error())
			return
		}
		if event.Action != nil {
			log.Infof("[chat] Action: Exit=%v", event.Action.Exit)
		}
		// Collect text output from events
		if event.Output != nil {
			log.Infof("[chat] Output received (MessageOutput=%v, CustomizedOutput=%v)",
				event.Output.MessageOutput != nil, event.Output.CustomizedOutput != nil)
			if event.Output.MessageOutput != nil {
				content := event.Output.MessageOutput.Message.Content
				log.Infof("[chat] Message content: %s", truncate(content, 200))
				result += content
				// Track last meaningful content (not tool output patterns)
				if content != "" && !isToolOutput(content) {
					lastAssistantContent += content
				}
			}
		}
	}

	// Add assistant response to session (accumulated meaningful text)
	if lastAssistantContent != "" {
		assistantMsg := &schema.Message{
			Role:    schema.Assistant,
			Content: lastAssistantContent,
		}
		sessionStore.AddMessage(session.ID, assistantMsg)
		log.Infof("[chat] Session %s: Saved assistant message: %s", session.ID, truncate(lastAssistantContent, 100))
	}

	response.Data.Message = result
	return
}

func main() {
	web.NewApplication().
		SetProperty(app.ProfilesInclude,
			web.Profile,
			actuator.Profile,
			eino.Profile).
		Run()
}
