### AI Mock Interviewer

## Plan

- Eyes
  - Text from file read through watcher
    - detect file save
    - diff with the previous version and track it
- Mouth
  - Local TTS model
- Ears
  - Local STT model
- Brain
  - LLM API
    - Context: You're are sr. engineer taking an leetcode style interview, the question is: ...., ask the candidate to read through the questions and ask questions if any, then proceed to solving the question.
    - once the candidate writes some code and triggers the review, go throught the code review it throughly and nudge him in the write direction if he's derailing otherwise tell them your feedback and ask to continue
    - once he write more code do the same again
    - once the code looks good, run the tests and verify

- detect key combo like shortcut
