package voice

import (
	"bytes"
	"encoding/binary"
	"math"
	"strings"
	"unicode"
)

// Segmenter corta un flujo continuo de audio en frases: devuelve cada una
// cuando termina (con un poco de audio de antes, para no comerse el
// principio de la primera palabra).
type Segmenter struct {
	EndSilenceMs int // silencio que cierra una frase
	MaxMs        int // tope de duración de una frase
	MinMs        int // las frases más cortas se descartan (golpes, clics)

	noise     float64
	frames    int
	pre       [][]byte // cuadros recientes antes de que empiece la voz
	cur       bytes.Buffer
	speaking  bool
	speechRun int
	silence   int
	voiced    int
}

const preRollFrames = 10 // 300 ms

func NewSegmenter() *Segmenter {
	return &Segmenter{EndSilenceMs: 700, MaxMs: 8000, MinMs: 300}
}

// Feed procesa un cuadro de 30 ms. Si con él termina una frase, la devuelve.
func (s *Segmenter) Feed(frame []byte) []byte {
	s.frames++
	e := rms(frame)
	if s.frames <= calibrationFrames {
		s.noise += (e - s.noise) / float64(s.frames)
		return nil
	}
	loud := e > math.Max(s.noise*3, 500)

	if !s.speaking {
		s.pre = append(s.pre, append([]byte(nil), frame...))
		if len(s.pre) > preRollFrames {
			s.pre = s.pre[1:]
		}
		if loud {
			s.speechRun++
		} else {
			s.speechRun = 0
			s.noise = s.noise*0.95 + e*0.05
		}
		if s.speechRun >= 3 {
			s.speaking, s.silence, s.voiced = true, 0, s.speechRun
			s.cur.Reset()
			for _, f := range s.pre {
				s.cur.Write(f)
			}
			s.pre = nil
		}
		return nil
	}

	s.cur.Write(frame)
	if loud {
		s.silence = 0
		s.voiced++
	} else {
		s.silence++
	}
	length := s.cur.Len() / 2 * 1000 / SampleRate
	if s.silence*frameMs >= s.EndSilenceMs || length >= s.MaxMs {
		s.speaking, s.speechRun = false, 0
		if s.voiced*frameMs < s.MinMs {
			return nil
		}
		return append([]byte(nil), s.cur.Bytes()...)
	}
	return nil
}

// WakeWord es la palabra que activa a Tuna.
const WakeWord = "tuna"

// saludos que pueden ir antes de la palabra: "che, Tuna", "hola Tuna".
var greetings = map[string]bool{"che": true, "hola": true, "ey": true, "eh": true, "oye": true, "oi": true}

func words(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
}

// MatchWake dice si una frase empieza llamando a Tuna y devuelve el pedido
// que venga después ("" si solo la llamaron).
func MatchWake(text string) (command string, ok bool) {
	ws := words(text)
	i := 0
	if i < len(ws) && greetings[ws[i]] {
		i++
	}
	if i >= len(ws) || ws[i] != WakeWord {
		return "", false
	}
	// Recorta el texto original después de la palabra, conservando
	// mayúsculas y signos.
	low := strings.ToLower(text)
	pos := strings.Index(low, WakeWord)
	rest := strings.TrimLeft(text[pos+len(WakeWord):], " ,.;:!?-") // conserva ¿ y ¡
	return strings.TrimSpace(rest), true
}

// Beep genera un pitido corto en WAV para avisar que Tuna escucha.
func Beep() []byte {
	n := SampleRate * 150 / 1000
	pcm := make([]byte, n*2)
	for i := 0; i < n; i++ {
		env := math.Min(1, math.Min(float64(i), float64(n-i))/400) // sin chasquidos
		v := 9000 * env * math.Sin(2*math.Pi*880*float64(i)/SampleRate)
		binary.LittleEndian.PutUint16(pcm[2*i:], uint16(int16(v)))
	}
	var b bytes.Buffer
	WriteWAV(&b, pcm, SampleRate)
	return b.Bytes()
}
