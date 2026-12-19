package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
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

func timed(name string) func() {
	start := time.Now()
	return func() { log.Printf("%s took %v", name, time.Since(start)) }
}

func main() {

	question := `
You are given an array of integers nums and an integer target, return indices of the two numbers such that they add up to target.

You may assume that each input would have exactly one solution, and you may not use the same element twice.

You can return the answer in any order.

 

Example 1:

Input: nums = [2,7,11,15], target = 9

Output: [0,1]

Explanation:

The sum of nums[0] and nums[1] is 2 + 7 = 9, which equals the target. Therefore, the indices [0, 1] are returned.

Example 2:

Input: nums = [3,2,4], target = 6

Output: [1,2]

Explanation:

The sum of nums[1] and nums[2] is 2 + 4 = 6, which equals the target. Therefore, the indices [1, 2] are returned.

Example 3:

Input: nums = [3,3], target = 6

Output: [0,1]

Explanation:

The sum of nums[0] and nums[1] is 3 + 3 = 6, which equals the target. Therefore, the indices [0, 1] are returned.

 

Constraints:

    2 <= nums.length <= 10^4
    -10^9 <= nums[i] <= 10^9
    -10^9 <= target <= 10^9
    Only one valid answer exists.

 
Follow-up: Can you come up with an algorithm that is less than O(n^2) time complexity?
	`
	brain := NewBrain(question)
	mouth, err := NewMouth()
	if err != nil {
		log.Fatalf("error initializing mouth: %v", err)
	}

	defer mouth.Close()

	scanner := bufio.NewScanner(os.Stdin)

	ctx := context.Background()
	introChan := make(chan string, 8)
	introDone := make(chan struct{})

	go func() {
		defer close(introDone)
		for sentence := range introChan {
			err := mouth.Say(sentence)
			if err != nil {
				log.Printf("failed to audio out the intro: %v", err)
			}
		}
	}()
	// Intro
	response, err := brain.Respond(ctx, introChan, "<cue>...the candidate has just joined the call, introduce yourself and ask them to introduce as well...</cue>")
	fmt.Println(response)
	if err != nil {
		log.Fatalf("There was an error generating the intro: %v", err)
	}
	close(introChan)
	<-introDone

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
		sentenceChan := make(chan string, 8)
		done := make(chan struct{})

		go func() {
			defer close(done)
			for sentence := range sentenceChan {
				err := mouth.Say(sentence)
				if err != nil {
					log.Printf("failed to audio out the response: %v", err)
				}
			}
		}()

		response, err := brain.Respond(ctx, sentenceChan, text)
		if err != nil {
			log.Println("There was an error while responding, try again: ", err)
			close(sentenceChan)
			<-done
			continue
		}
		fmt.Println(response)

		close(sentenceChan)
		<-done
	}

	err = scanner.Err()
	if err != nil {
		log.Println("There is an error: ", err)
	}

}
