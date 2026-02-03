package main

import (
	"context"

	"github.com/cloudwego/eino/adk"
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

	Message  string `json:"message"`
	Provider string `json:"provider,omitempty"`
}

// ChatResponse represents a chat response
type ChatResponse struct {
	model.BaseResponse

	Data string `json:"data"`
}

// Chat handles POST /chat requests
func (c *ChatController) Chat(_ struct {
	at.PostMapping `value:"/"`
}, request *ChatRequest) (response *ChatResponse, err error) {
	ctx := context.Background()
	response = new(ChatResponse)
	// Create agent with optional runtime provider override
	opts := []agent.Option{agent.WithName("chat-assistant")}
	if request.Provider != "" {
		opts = append(opts, agent.WithProvider(request.Provider))
	}
	var chatAgent adk.Agent
	chatAgent, err = c.factory.ReAct(ctx, opts...)
	if err != nil {
		response.SetCode(500)
		response.SetMessage(err.Error())
		return
	}

	// Run agent and collect response
	runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: chatAgent})
	iter := runner.Query(ctx, request.Message)

	var result string
	for {
		event, ok := iter.Next()
		if !ok {
			break
		}
		// Collect text output from events
		if event.Output != nil && event.Output.MessageOutput != nil {
			log.Infof("[chat] %s", event.Output.MessageOutput.Message.Content)
			result += event.Output.MessageOutput.Message.Content
		}
	}

	response.Data = result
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
