// Package voice graba, transcribe y habla para Tuna. Todo corre local:
// whisper.cpp para escuchar y Piper para responder.
package voice

import (
	"encoding/binary"
	"math"
)

// Formato de grabación: el que espera whisper.cpp.
const (
	SampleRate = 16000
	frameMs    = 30
	frameLen   = SampleRate * frameMs / 1000 // muestras por cuadro
)

// VAD decide cuándo empezó y terminó de hablar el usuario, mirando la
// energía de cada cuadro de 30 ms. El umbral se adapta al ruido del lugar
// con los primeros cuadros.
type VAD struct {
	// Silencio después de hablar que corta la grabación.
	EndSilenceMs int
	// Si no habla en este tiempo, se cancela.
	NoSpeechMs int
	// Tope de duración.
	MaxMs int

	frames      int
	noise       float64
	speechRun   int
	silenceRun  int
	speaking    bool
	heardSpeech bool
}

// State es lo que dice el VAD después de cada cuadro.
type State int

const (
	Listening State = iota
	Done            // terminó de hablar
	NoSpeech        // nunca habló
	TooLong         // llegó al tope
)

func NewVAD() *VAD {
	return &VAD{EndSilenceMs: 1200, NoSpeechMs: 6000, MaxMs: 20000}
}

const calibrationFrames = 10 // 300 ms

func rms(frame []byte) float64 {
	n := len(frame) / 2
	if n == 0 {
		return 0
	}
	var sum float64
	for i := 0; i < n; i++ {
		v := float64(int16(binary.LittleEndian.Uint16(frame[2*i:])))
		sum += v * v
	}
	return math.Sqrt(sum / float64(n))
}

func (v *VAD) threshold() float64 {
	return math.Max(v.noise*3, 500)
}

// Feed procesa un cuadro de audio (s16le mono, 16 kHz).
func (v *VAD) Feed(frame []byte) State {
	v.frames++
	e := rms(frame)
	elapsed := v.frames * frameMs

	if v.frames <= calibrationFrames {
		// promedio del ruido de fondo
		v.noise += (e - v.noise) / float64(v.frames)
		return Listening
	}

	if e > v.threshold() {
		v.speechRun++
		v.silenceRun = 0
		if v.speechRun >= 3 {
			v.speaking, v.heardSpeech = true, true
		}
	} else {
		v.speechRun = 0
		v.silenceRun++
		if !v.speaking {
			// el ruido se sigue ajustando mientras nadie habla
			v.noise = v.noise*0.95 + e*0.05
		}
	}

	switch {
	case elapsed >= v.MaxMs:
		return TooLong
	case v.heardSpeech && v.silenceRun*frameMs >= v.EndSilenceMs:
		return Done
	case !v.heardSpeech && elapsed >= v.NoSpeechMs:
		return NoSpeech
	}
	return Listening
}

// HeardSpeech informa si en algún momento hubo voz.
func (v *VAD) HeardSpeech() bool { return v.heardSpeech }
