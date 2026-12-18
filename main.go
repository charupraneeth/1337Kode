package main

import (
	"bytes"
	"encoding/binary"
	"log"
	"time"

	"github.com/ebitengine/oto/v3"
	sherpa "github.com/k2-fsa/sherpa-onnx-go/sherpa_onnx"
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
	config := sherpa.OfflineTtsConfig{
		Model: sherpa.OfflineTtsModelConfig{
			Kokoro: sherpa.OfflineTtsKokoroModelConfig{
				Model:   "./kokoro-en-v0_19/model.onnx",
				Voices:  "./kokoro-en-v0_19/voices.bin",
				Tokens:  "./kokoro-en-v0_19/tokens.txt",
				DataDir: "./kokoro-en-v0_19/espeak-ng-data",
			},
			NumThreads: 4,
			Debug:      0,
		},
		MaxNumSentences: 1,
	}

	tts := sherpa.NewOfflineTts(&config)

	if tts == nil {
		log.Fatal("Failed to init TTS - check model paths")
	}

	defer sherpa.DeleteOfflineTts(tts)

	text := `
	sherpa-onnx TTS is an offline, open-source text-to-speech engine built on next-gen Kaldi and onnxruntime, letting you generate speech locally without needing PyTorch or an internet connection. It is part of the broader sherpa-onnx toolkit (around release v2.0.4).

Supported Models & Languages

• Architectures: Piper, VITS, Kokoro, Matcha, MMS, KittenTTS (nano/mini), PocketTTS, SupertonicTTS, and ZipVoice.
• Language coverage: Dozens of monolingual and multi-speaker models (including English, Chinese, Hindi, Malayalam, Urdu, Spanish, Japanese, and more), with recent releases also adding support like Pali TTS and Vietnamese Piper lexicons/FSTs.
	`

	speakerID := 3

	speed := float32(1.0)

	audio := tts.Generate(text, speakerID, speed)

	if audio == nil || len(audio.Samples) == 0 {
		log.Fatal("Failed to generate audio")
	}

	op := &oto.NewContextOptions{
		SampleRate:   audio.SampleRate,
		ChannelCount: 1,
		Format:       oto.FormatFloat32LE,
	}

	otoCtx, readyChan, err := oto.NewContext(op)

	if err != nil {
		log.Fatal(err)
	}

	<-readyChan

	var buf bytes.Buffer

	if err := binary.Write(&buf, binary.LittleEndian, audio.Samples); err != nil {
		log.Fatal(err)
	}

	player := otoCtx.NewPlayer(&buf)

	player.Play()

	for player.IsPlaying() {
		time.Sleep(50 * time.Millisecond)
	}

}
