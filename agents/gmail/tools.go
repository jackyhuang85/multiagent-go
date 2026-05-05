package gmail

import (
	"encoding/base64"
	"fmt"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	gmailapi "google.golang.org/api/gmail/v1"
)

// ListEmailsInput defines the parameters for searching emails.
type ListEmailsInput struct {
	MaxResults int64  `json:"maxResults" description:"Maximum number of emails to return (default 5)"`
	Query      string `json:"query" description:"Search query using Gmail syntax. Use operators for precision."`
}

// EmailSnippet represents a simplified view of an email.
type EmailSnippet struct {
	ID      string `json:"id"`
	ThreadID string `json:"threadId"`
	Snippet string `json:"snippet"`
}

// DefineListEmailsTool registers a tool to list Gmail messages.
func DefineListEmailsTool(g *genkit.Genkit, svc *gmailapi.Service) *ai.ToolDef[ListEmailsInput, []EmailSnippet] {
	return genkit.DefineTool(
		g,
		"listEmails",
		"Lists snippets of recent emails matching a specific search query.",
		func(ctx *ai.ToolContext, input ListEmailsInput) ([]EmailSnippet, error) {
			if input.MaxResults <= 0 {
				input.MaxResults = 5
			}
			call := svc.Users.Messages.List("me").MaxResults(input.MaxResults)
			if input.Query != "" {
				call.Q(input.Query)
			}
			res, err := call.Do()
			if err != nil {
				return nil, fmt.Errorf("failed to list messages: %w", err)
			}
			var snippets []EmailSnippet
			for _, m := range res.Messages {
				msg, err := svc.Users.Messages.Get("me", m.Id).Format("minimal").Do()
				if err != nil {
					continue
				}
				snippets = append(snippets, EmailSnippet{
					ID:      msg.Id,
					ThreadID: msg.ThreadId,
					Snippet: msg.Snippet,
				})
			}
			return snippets, nil
		},
	)
}

// UserProfile represents the Gmail user's profile information.
type UserProfile struct {
	EmailAddress string `json:"emailAddress"`
	MessagesTotal int64 `json:"messagesTotal"`
}

// DefineGetUserProfileTool registers a tool to get the current user's Gmail profile.
func DefineGetUserProfileTool(g *genkit.Genkit, svc *gmailapi.Service) *ai.ToolDef[struct{}, UserProfile] {
	return genkit.DefineTool(
		g,
		"getUserProfile",
		"Returns the profile information for the current authenticated user.",
		func(ctx *ai.ToolContext, input struct{}) (UserProfile, error) {
			res, err := svc.Users.GetProfile("me").Do()
			if err != nil {
				return UserProfile{}, fmt.Errorf("failed to get profile: %w", err)
			}
			return UserProfile{
				EmailAddress: res.EmailAddress,
				MessagesTotal: res.MessagesTotal,
			}, nil
		},
	)
}

// DefineSendEmailTool registers a tool to send a Gmail message.
type SendEmailInput struct {
	To      string `json:"to" description:"Recipient full email address"`
	Subject string `json:"subject" description:"Email subject"`
	Body    string `json:"body" description:"Email body text"`
}

func DefineSendEmailTool(g *genkit.Genkit, svc *gmailapi.Service) *ai.ToolDef[SendEmailInput, string] {
	return genkit.DefineTool(
		g,
		"sendEmail",
		"Sends a plain text email to a specified recipient.",
		func(ctx *ai.ToolContext, input SendEmailInput) (string, error) {
			header := fmt.Sprintf("To: %s\r\nSubject: %s\r\nContent-Type: text/plain; charset=\"utf-8\"\r\n\r\n", input.To, input.Subject)
			message := header + input.Body
			raw := base64.URLEncoding.EncodeToString([]byte(message))
			msg := &gmailapi.Message{Raw: raw}
			_, err := svc.Users.Messages.Send("me", msg).Do()
			if err != nil {
				return "", fmt.Errorf("failed to send email: %w", err)
			}
			return "Email sent successfully", nil
		},
	)
}
