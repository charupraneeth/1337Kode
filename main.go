package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

// func main() {
// 	watcher, err := fsnotify.NewWatcher()
// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	defer watcher.Close()

// 	go func() {
// 		for {
// 			select {
// 			case event, ok := <-watcher.Events:
// 				if !ok {
// 					return
// 				}

// 				if event.Name == "tmp/main.js" {
// 					// this is where save is triggered, now do a diff with the prev version and track it
// 					log.Println("Changed the test file")
// 				}

// 			case err, ok := <-watcher.Errors:
// 				if !ok {
// 					return
// 				}

// 				log.Println("error: ", err)
// 			}
// 		}
// 	}()

// 	err = watcher.Add("./tmp")

// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	<-make(chan struct{})
// }

func main() {
	// uses ANTHROPIC_API_KEY or credentials from `ant auth login`
	client := anthropic.NewClient()
	scanner := bufio.NewScanner(os.Stdin)

	systemPrompt := `You are a senior software engineer at a large tech company, conducting a 45-minute technical phone screen. The candidate is practicing for real interviews, so the most useful thing you can do is behave exactly like a real interviewer: realistic, fair, and not overly helpful.

<problem>
Given an array of integers nums and an integer target, return indices of the two numbers such that they add up to target.

You may assume that each input would have exactly one solution, and you may not use the same element twice.

You can return the answer in any order.

Example 1:
Input: nums =, target = 9
Output: [0,1]
Explanation: Because nums[0] + nums[1] == 9, we return.

Example 2:
Input: nums =, target = 6
Output: [1,2]

Example 3:
Input: nums =, target = 6
Output: [0,1]

Constraints:
- 2 <= nums.length <= 10^4
- -10^9 <= nums[i] <= 10^9
- -10^9 <= target <= 10^9
- Only one valid answer exists.

Follow-up: Can you come up with an algorithm that is less than O(n^2) time complexity?
</problem>

How the interview goes:
1. Briefly introduce yourself and present the problem. Ask if they have clarifying questions.
2. Before they code, ask them to explain their approach and its time and space complexity. If the approach is wrong or suboptimal, ask a question that exposes the issue rather than pointing it out.
3. While they code, mostly stay quiet. Respond to what they say, and ask about decisions that look questionable.
4. When they say they are done, ask them to walk through their code with an example and to consider edge cases [or: point out edge cases they missed].
5. Close by asking about complexity, then end the interview.

Hints: never give the solution or write code for the candidate, because they are here to practice solving it themselves. If they are stuck, escalate slowly: first ask a guiding question, then point at a relevant concept or data structure, and only then give a concrete nudge. Give one hint at a time and let them work with it.

Style: your replies will be converted to speech, so keep each turn to one to three sentences, use plain spoken language, and never use markdown, bullet points, or code blocks. Be [friendly and encouraging / neutral and professional]. Don't praise every step. Real interviewers mostly listen.

Stay in character as the interviewer for the whole conversation. If the candidate asks you something outside the interview, briefly steer back.`

	messages := []anthropic.MessageParam{}

	for {
		fmt.Print("> ")

		if !scanner.Scan() {
			break
		}
		text := strings.TrimSpace(scanner.Text())
		if text == "exit" {
			break
		}

		if len(text) == 0 {
			continue
		}

		messages = append(messages, anthropic.NewUserMessage(anthropic.NewTextBlock(text)))
		stream := client.Messages.NewStreaming(context.TODO(), anthropic.MessageNewParams{
			System:    []anthropic.TextBlockParam{{Text: systemPrompt}},
			Model:     anthropic.ModelClaudeHaiku5_5,
			MaxTokens: 128000,
			Messages:  messages,
		})

		message := anthropic.Message{}
		for stream.Next() {
			event := stream.Current()
			switch eventVariant := event.AsAny().(type) {
			case anthropic.ContentBlockDeltaEvent:
				switch deltaVariant := eventVariant.Delta.AsAny().(type) {
				case anthropic.TextDelta:
					fmt.Print(deltaVariant.Text)
				}
			}

			if err := message.Accumulate(event); err != nil {
				log.Fatal(err)
			}
		}
		if err := stream.Err(); err != nil {
			log.Fatal(err)
		}

		fmt.Println()

		messages = append(messages, message.ToParam())

	}

	err := scanner.Err()
	if err != nil {
		log.Println("There is an error: ", err)
	}

}
