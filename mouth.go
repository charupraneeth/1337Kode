package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/ebitengine/oto/v3"
	sherpa "github.com/k2-fsa/sherpa-onnx-go/sherpa_onnx"
)

type Mouth struct {
	tts       *sherpa.OfflineTts
	otoCtx    *oto.Context
	speakerID int
	speed     float32
}

const kokoroPath = "./kokoro-en-v0_19"

func NewMouth() (*Mouth, error) {
	config := sherpa.OfflineTtsConfig{
		Model: sherpa.OfflineTtsModelConfig{
			Kokoro: sherpa.OfflineTtsKokoroModelConfig{
				Model:   kokoroPath + "/model.onnx",
				Voices:  kokoroPath + "/voices.bin",
				Tokens:  kokoroPath + "/tokens.txt",
				DataDir: kokoroPath + "/espeak-ng-data",
			},
			NumThreads: 4,
			Debug:      0,
		},
		MaxNumSentences: 1,
	}

	tts := sherpa.NewOfflineTts(&config)
	if tts == nil {
		return nil, errors.New("failed to init TTS - check model paths")
	}

	op := &oto.NewContextOptions{
		SampleRate:   tts.SampleRate(),
		ChannelCount: 1,
		Format:       oto.FormatFloat32LE,
	}

	otoCtx, readyChan, err := oto.NewContext(op)
	if err != nil {
		sherpa.DeleteOfflineTts(tts)
		return nil, fmt.Errorf("failed to create new oto context: %w", err)
	}

	<-readyChan

	return &Mouth{tts: tts, otoCtx: otoCtx, speakerID: 3, speed: float32(1.0)}, nil
}

func (m *Mouth) Close() {
	sherpa.DeleteOfflineTts(m.tts)
}

func (m *Mouth) Speak(sentenceChan <-chan string) {
	bufChan := make(chan *bytes.Buffer)
	done := make(chan struct{})

	go func() {
		defer close(done)
		for buf := range bufChan {
			player := m.otoCtx.NewPlayer(buf)
			player.Play()

			for player.IsPlaying() {
				time.Sleep(50 * time.Millisecond)
			}

			if err := player.Err(); err != nil {
				log.Printf("could not play the audio: %v", err)
			}
		}
	}()

	for sentence := range sentenceChan {
		m.tts.GenerateWithCallback(sentence, m.speakerID, m.speed, func(samples []float32) bool {
			if len(samples) == 0 {
				return false
			}
			var buf bytes.Buffer

			if err := binary.Write(&buf, binary.LittleEndian, samples); err != nil {
				log.Printf("failed to write binary: %v", err)
				return false
			}

			bufChan <- &buf

			return true
		})
	}

	close(bufChan)
	<-done

}
