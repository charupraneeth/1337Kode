package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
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

func NewMouth() (*Mouth, error) {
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

func (m *Mouth) Say(text string) error {
	done := timed("generate inside say")
	audio := m.tts.Generate(text, m.speakerID, m.speed)
	done()

	if audio == nil || len(audio.Samples) == 0 {
		return errors.New("failed to generate audio")
	}

	var buf bytes.Buffer

	if err := binary.Write(&buf, binary.LittleEndian, audio.Samples); err != nil {
		return fmt.Errorf("failed to create binary from audio sample: %w", err)
	}

	player := m.otoCtx.NewPlayer(&buf)
	player.Play()

	for player.IsPlaying() {
		time.Sleep(50 * time.Millisecond)
	}

	if err := player.Err(); err != nil {
		return fmt.Errorf("could not play the audio: %w", err)
	}

	return nil
}
