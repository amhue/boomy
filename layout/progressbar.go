package layout

import (
	"fmt"
	"time"

	rg "github.com/gen2brain/raylib-go/raygui"
	rl "github.com/gen2brain/raylib-go/raylib"
)

func ProgressBar(files []MusicFile, currentlyPlaying *int) {
	file := files[*currentlyPlaying].Music
	sidePanel := GetSidePanel()
	timePlayed := rl.GetMusicTimePlayed(file) / rl.GetMusicTimeLength(file)
	length := rl.GetMusicTimeLength(file)
	duration := time.Duration(timePlayed*length) * time.Second
	total := time.Duration(length) * time.Second

	newProgress := rg.SliderBar(
		rl.Rectangle{
			X:      sidePanel.Width + 80,
			Y:      float32(rl.GetScreenHeight() - 50),
			Width:  float32(rl.GetScreenWidth() - int(sidePanel.Width) - 2*70),
			Height: 10,
		},
		fmt.Sprintf("%d:%02d", int(duration.Minutes()), int(duration.Seconds())%60),
		fmt.Sprintf("%d:%02d", int(total.Minutes()), int(total.Seconds())%60),
		timePlayed, 0.01, 1,
	)

	if newProgress != timePlayed && newProgress > 0.01 {
		rl.SeekMusicStream(file, newProgress*length)
	}

	if timePlayed >= 0.999 {
		Next(currentlyPlaying, files)
	}
}
