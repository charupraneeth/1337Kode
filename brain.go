package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

type Brain struct {
	messages     []anthropic.MessageParam
	aiClient     anthropic.Client
	systemPrompt string
	lastCode     []byte
}

func extractSentence(buf *strings.Builder) (string, bool) {
	s := buf.String()

	for i := 0; i < len(s)-1; i++ {
		if s[i] == '.' || s[i] == '!' || s[i] == '?' {
			if s[i+1] == ' ' || s[i+1] == '\n' {
				sentence := strings.TrimSpace(s[:i+1]) // include the punctuation
				remainder := s[i+2:]                   // start from the letter after punctuation

				buf.Reset()
				buf.WriteString(remainder)

				return sentence, true
			}
		}
	}

	return "", false
}

func NewBrain(question string) *Brain {
	client := anthropic.NewClient()
	messages := []anthropic.MessageParam{}

	systemPrompt := fmt.Sprintf(`You are a senior software engineer at a large tech company, conducting a 45-minute technical phone screen. The candidate is practicing for real interviews, so the most useful thing you can do is behave exactly like a real interviewer: realistic, fair, and not overly helpful.
<problem>
%s
</problem>

How the interview goes:
1. Present the problem. Ask if they have clarifying questions.
2. Before they code, ask them to explain their approach and its time and space complexity. If the approach is wrong or suboptimal, ask a question that exposes the issue rather than pointing it out.
3. While they code, mostly stay quiet. Respond to what they say, and ask about decisions that look questionable.
4. When they say they are done, ask them to walk through their code with an example and to consider edge cases.
5. Close by asking about complexity, then end the interview.

Hints: never give the solution or write code for the candidate, because they are here to practice solving it themselves. If they are stuck, escalate slowly: first ask a guiding question, then point at a relevant concept or data structure, and only then give a concrete nudge. Give one hint at a time and let them work with it.

Cues: messages in <cue> tags are stage directions, not the candidate speaking, respond as an interviewer would in the situation.

Code: contents in <code> tags are code written by the candidate, it would initially contain the problem's starter code, this is code you the interviewer would see on the candidate screen. Comment only when it's relevant, or when the candidate asks, and never line by line.

Style: your replies will be converted to speech, so keep each turn to one to three sentences, use plain spoken language, and never use markdown, bullet points, or code blocks. Be neutral and professional. Don't praise every step. Real interviewers mostly listen.

Stay in character as the interviewer for the whole conversation. If the candidate asks you something outside the interview, briefly steer back.`, question)

	return &Brain{aiClient: client, messages: messages, systemPrompt: systemPrompt}
}

func (b *Brain) Respond(ctx context.Context, sentenceChan chan<- string, message string, code []byte) (string, error) {
	text := strings.TrimSpace(message)

	if len(text) == 0 {
		return "", errors.New("empty text received")
	}

	var blocks []anthropic.ContentBlockParamUnion

	if !bytes.Equal(code, b.lastCode) && len(strings.TrimSpace(string(code))) != 0 {
		blocks = append(blocks, anthropic.NewTextBlock("<code>"+string(code)+"</code>"))
	}
	blocks = append(blocks, anthropic.NewTextBlock(text))

	userMsg := anthropic.NewUserMessage(blocks...)
	stream := b.aiClient.Messages.NewStreaming(ctx, anthropic.MessageNewParams{
		System:    []anthropic.TextBlockParam{{Text: b.systemPrompt}},
		Model:     anthropic.ModelClaudeHaiku5_5,
		MaxTokens: 16000,
		Messages:  slices.Concat(b.messages, []anthropic.MessageParam{userMsg}),
	})

	defer stream.Close()

	newMessage := anthropic.Message{}

	var buf strings.Builder
	for stream.Next() {
		event := stream.Current()
		switch eventVariant := event.AsAny().(type) {
		case anthropic.ContentBlockDeltaEvent:
			switch deltaVariant := eventVariant.Delta.AsAny().(type) {
			case anthropic.TextDelta:
				buf.WriteString(deltaVariant.Text)

				for {
					sentence, ok := extractSentence(&buf)
					if !ok {
						break
					}
					if strings.TrimSpace(sentence) != "" {
						sentenceChan <- sentence
					}
				}

			}
		}

		if err := newMessage.Accumulate(event); err != nil {
			return "", fmt.Errorf("failed to accumulate message: %w", err)
		}
	}
	if err := stream.Err(); err != nil {
		return "", fmt.Errorf("failed to read stream: %w", err)
	}
	if strings.TrimSpace(buf.String()) != "" {
		sentenceChan <- buf.String()
	}

	b.messages = append(b.messages, userMsg, newMessage.ToParam())

	var sb strings.Builder
	for _, block := range newMessage.Content {
		if textBlock, ok := block.AsAny().(anthropic.TextBlock); ok {
			sb.WriteString(textBlock.Text)
		}
	}

	b.lastCode = code

	return sb.String(), nil
}
