package ai

import (
	"context"
	"fmt"
	"os"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"github.com/roman-kulish/chore-bounty/internal/config"
)

const openRouterBaseURL = "https://openrouter.ai/api/v1"

// Client wraps the OpenRouter API via the OpenAI-compatible SDK.
type Client struct {
	oai    *openai.Client
	cfg    *config.AIConfig
	appName string
}

// New creates an AI client using the OpenRouter API key from cfg.
// Falls back to the OPENROUTER_API_KEY environment variable if the config
// value is empty (it may have been set via env var expansion in config).
func New(cfg *config.Config) *Client {
	apiKey := cfg.AI.OpenRouterAPIKey
	if apiKey == "" {
		apiKey = os.Getenv("OPENROUTER_API_KEY")
	}

	oai := openai.NewClient(
		option.WithAPIKey(apiKey),
		option.WithBaseURL(openRouterBaseURL),
		option.WithHeader("HTTP-Referer", "https://github.com/roman-kulish/chore-bounty"),
		option.WithHeader("X-Title", cfg.App.Name),
	)

	return &Client{oai: oai, cfg: &cfg.AI, appName: cfg.App.Name}
}

// GenerateText sends a chat completion request to the configured text model.
func (c *Client) GenerateText(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	resp, err := c.oai.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model: openai.F(c.cfg.TextModel),
		Messages: openai.F([]openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage(systemPrompt),
			openai.UserMessage(userPrompt),
		}),
		MaxTokens:   openai.F(int64(500)),
		Temperature: openai.F(float64(0.8)),
	})
	if err != nil {
		return "", fmt.Errorf("chat completion: %w", err)
	}
	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no choices in response")
	}
	return resp.Choices[0].Message.Content, nil
}

// GenerateImage sends an image generation request to the configured image model.
// Returns the URL of the generated image (download and store — CDN URLs expire).
func (c *Client) GenerateImage(ctx context.Context, prompt string) (string, error) {
	resp, err := c.oai.Images.Generate(ctx, openai.ImageGenerateParams{
		Model:  openai.F(openai.ImageModel(c.cfg.ImageModel)),
		Prompt: openai.F(prompt),
		N:      openai.F(int64(1)),
		Size:   openai.F(openai.ImageGenerateParamsSize1024x1024),
	})
	if err != nil {
		return "", fmt.Errorf("image generation: %w", err)
	}
	if len(resp.Data) == 0 {
		return "", fmt.Errorf("no images in response")
	}
	return resp.Data[0].URL, nil
}

// --- Prompt builders (TODO: expand in Phase 3/4) ---

// ProgressBlurbPrompt builds a prompt for the mid-week progress blurb.
func ProgressBlurbPrompt(childName string, points int, streak int, topTasks []string) string {
	return fmt.Sprintf(
		"Write one short, encouraging, funny sentence (max 20 words) about %s's chore progress this week. "+
			"They have earned %d points, have a %d-day streak, and have done: %v. "+
			"Be honest and fun — like a sports commentator.",
		childName, points, streak, topTasks,
	)
}

// FamilyBlurbPrompt builds a prompt for the family-wide dashboard blurb.
func FamilyBlurbPrompt(totalPoints int, topTask string, laggingTask string) string {
	return fmt.Sprintf(
		"Write one short, witty sentence (max 25 words) summarising how this household is doing with chores this week. "+
			"Total points earned: %d. Most completed task: %s. Most-skipped task: %s. "+
			"Tone: dry, friendly, like a household report card.",
		totalPoints, topTask, laggingTask,
	)
}

// WeekSummaryPrompt builds a prompt for the end-of-week child summary.
func WeekSummaryPrompt(childName string, completedTasks []string, missedTasks []string, points, streak int) string {
	return fmt.Sprintf(
		"You are a warm, encouraging family coach. Write a 3-4 sentence honest weekly review for %s. "+
			"Be positive but truthful. Mention what they excelled at and one area to improve. "+
			"Points: %d. Streak: %d days. Completed: %v. Missed: %v.",
		childName, points, streak, completedTasks, missedTasks,
	)
}

// BadgeTitlePrompt builds a prompt for the AI-generated weekly badge title.
func BadgeTitlePrompt(childName string, topTasks []string) string {
	return fmt.Sprintf(
		"Create one short, punny, memorable badge title (4-6 words) for %s based on the chores they did most this week: %v. "+
			"Examples: 'The Recycling Queen', 'Master of Lunchboxes', 'The Pet Whisperer'. "+
			"Return only the title, no quotes or explanation.",
		childName, topTasks,
	)
}

// BadgeImagePrompt builds a prompt for the AI badge image.
func BadgeImagePrompt(childName, badgeTitle string, topTasks []string) string {
	return fmt.Sprintf(
		"A fun cartoon badge/medal sticker for a child named %s with the title '%s'. "+
			"The badge celebrates doing chores like: %v. "+
			"Bright colours, child-friendly, sticker style, white background, circular badge shape. "+
			"No text in the image.",
		childName, badgeTitle, topTasks,
	)
}
