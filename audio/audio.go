package audio

import (
	"math"
	"time"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/madelynnblue/go-dsp/fft"
)

var start time.Time = time.Now()
var smooth = make([]float32, 6) // Smoothened FFT

func GetSamples(music rl.Music) []float64 {
	stream := music.Stream
	channels := stream.Channels
	arr := unsafe.Slice((*float32)(unsafe.Pointer(stream.Buffer.Data)), stream.Buffer.SizeInFrames*stream.Channels)
	data := make([]float64, 0)

	for i := 0; i < len(arr)-int(channels)+1; {
		sum := float32(0)
		for _, e := range arr[i : i+int(channels)] {
			sum += e
		}
		// fmt.Print(int32(sum*32767)/4, ", ")
		sample := float64(sum) / float64(channels)
		data = append(data, sample)
		i += int(channels)
	}

	return data
}

func DrawWave(music rl.Music) {
	data := GetSamples(music)

	var h float32 = float32(rl.GetScreenHeight())
	var w float32 = float32(rl.GetScreenWidth())

	var rect rl.Rectangle = rl.Rectangle{
		X:      250,
		Y:      (h / 4) - 25,
		Width:  w - 280,
		Height: (h / 2) - 25,
	}

	rl.DrawRectangleLinesEx(rect, 1, rl.White)

	for i := 0; i < len(data)-1; i++ {
		x1 := (float32(i)*(w-350))/float32(len(data)) + 280
		x2 := (float32(i+1)*(w-350))/float32(len(data)) + 280
		y1 := float32(data[i])*rect.Y + 2*rect.Y
		y2 := float32(data[i+1])*rect.Y + 2*rect.Y

		rl.DrawLineEx(
			rl.Vector2{X: x1, Y: y1},
			rl.Vector2{X: x2, Y: y2},
			2,
			rl.NewColor(23, 92, 22, 255),
		)
	}
}

func DrawBars(music rl.Music, shader rl.Shader) {
	data := GetSamples(music)
	fs := music.Stream.SampleRate // Sampling frequency
	// | Sub-Bass | Bass | Low Mids | Mids | Presence | Treble |
	// |   < 60   | 250  |   500    |  2k  |    4k    |  > 4k  |
	bins := [6]float32{}

	var h float32 = float32(rl.GetScreenHeight())
	var w float32 = float32(rl.GetScreenWidth())

	var rect rl.Rectangle = rl.Rectangle{
		X:      250,
		Y:      (h / 4) - 25,
		Width:  w - 280,
		Height: (h / 2) - 25,
	}

	// Use Blackman–Nuttall Window
	windowed := make([]float64, len(data))
	for n, e := range data {
		factor := float64(2) * math.Pi * float64(n) / float64(len(data))
		windowed[n] = (0.3635819 -
			0.4891775*math.Cos(factor) +
			0.1365995*math.Cos(2*factor) -
			0.0106411*math.Cos(3*factor)) * e
	}

	transform := fft.FFTReal(windowed)
	for k, e := range transform[1 : len(data)/2] {
		fk := k * int(fs) / len(data)
		p := float32(real(e)*real(e) + imag(e)*imag(e))
		switch {
		case fk < 60:
			bins[0] += p
		case fk < 250:
			bins[1] += p
		case fk < 500:
			bins[2] += p
		case fk < 2000:
			bins[3] += p
		case fk < 4000:
			bins[4] += p
		default:
			bins[5] += p
		}
	}

	// for i := range bins {
	// bins[i] = float32(math.Sqrt(float64(bins[i])))
	// }

	// Using exponential smoothing
	// Due to low memory usage and being causal
	for i := range smooth {
		smooth[i] = 0.15*bins[i] + (1-0.15)*smooth[i]
	}

	rl.DrawRectangleLinesEx(rect, 1, rl.White)

	rl.BeginShaderMode(shader)

	for i, e := range smooth {
		log := 15 * math.Log10(float64(e))
		if log < -12 {
			log = -12
		} else if log > 96 {
			log = 96
		}

		spacing := rect.Width / float32(len(bins))

		rl.SetShaderValue(shader,
			rl.GetShaderLocation(shader, "resolution"),
			[]float32{
				rect.Width,
				rect.Height,
			},
			rl.ShaderUniformVec2,
		)

		rl.SetShaderValue(shader,
			rl.GetShaderLocation(shader, "time"),
			[]float32{
				rl.GetMusicTimePlayed(music),
			},
			rl.ShaderUniformFloat,
		)

		rl.DrawLineEx(
			rl.Vector2{
				X: rect.X + spacing*(float32(i)+0.5),
				Y: rect.Y + rect.Height,
			},
			rl.Vector2{
				X: rect.X + spacing*(float32(i)+0.5),
				Y: (rect.Y + rect.Height) - (rect.Height / (108) * float32(log+12)),
			},
			rect.Width/10,
			// rl.NewColor(23, 92, 22, 255),
			rl.White,
		)
	}

	rl.EndShaderMode()

}
