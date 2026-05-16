package layout

import (
	"fmt"
	"math"
	"time"

	rg "github.com/gen2brain/raylib-go/raygui"
	rl "github.com/gen2brain/raylib-go/raylib"
)

const BTNSIZE = 30
var spinnerFocus = false

var PlayPauseIcon string = rg.IconText(rg.ICON_PLAYER_PAUSE, "")

func PlayPause(music *rl.Music) {
	if rl.IsMusicStreamPlaying(*music) {
		rl.PauseMusicStream(*music)
		PlayPauseIcon = rg.IconText(rg.ICON_PLAYER_PLAY, "")
	} else {
		rl.PlayMusicStream(*music)
		PlayPauseIcon = rg.IconText(rg.ICON_PLAYER_PAUSE, "")
	}
}

func Next(currentPlaying *int, files []MusicFile) {
	rl.StopMusicStream(files[*currentPlaying].Music)
	*currentPlaying++

	if *currentPlaying == len(files) {
		*currentPlaying = 0
	}

	rl.PlayMusicStream(files[*currentPlaying].Music)
	PlayPauseIcon = rg.IconText(rg.ICON_PLAYER_PAUSE, "")
	rl.SetWindowTitle(fmt.Sprintf("Boomy - %s", files[*currentPlaying].Name))
}

func Previous(currentPlaying *int, files []MusicFile) {
	rl.StopMusicStream(files[*currentPlaying].Music)
	*currentPlaying--

	if *currentPlaying < 0 {
		*currentPlaying = len(files) - 1
	}

	rl.PlayMusicStream(files[*currentPlaying].Music)
	PlayPauseIcon = rg.IconText(rg.ICON_PLAYER_PAUSE, "")
	rl.SetWindowTitle(fmt.Sprintf("Boomy - %s", files[*currentPlaying].Name))
}

func Forward(currentPlaying *int, files []MusicFile) {
	music := files[*currentPlaying].Music
	seekTo := rl.GetMusicTimePlayed(music) + 5
	if (seekTo >= rl.GetMusicTimeLength(music)) {
		Next(currentPlaying, files)
	}
	rl.SeekMusicStream(music, seekTo)
}

func BackWard(music rl.Music) {
	seekTo := math.Max(float64(rl.GetMusicTimePlayed(music) - 5), 0)
	rl.SeekMusicStream(music, float32(seekTo))
}

func Controls(files []MusicFile, currentPlaying *int, volume *int32) {
	sidePanel := GetSidePanel()

	// Play/Pause Button
	if (rg.Button(rl.Rectangle{
		X:      (float32(rl.GetScreenWidth())-sidePanel.Width)/2 + sidePanel.Width,
		Y:      float32(rl.GetScreenHeight() - 100),
		Width:  BTNSIZE,
		Height: BTNSIZE,
	}, PlayPauseIcon)) {
		PlayPause(&files[*currentPlaying].Music)
	}

	if (rg.Button(rl.Rectangle{
		X:      (float32(rl.GetScreenWidth())-sidePanel.Width)/2 + sidePanel.Width - 40,
		Y:      float32(rl.GetScreenHeight() - 100),
		Width:  BTNSIZE,
		Height: BTNSIZE,
	}, rg.IconText(rg.ICON_PLAYER_PREVIOUS, ""))) {
		Previous(currentPlaying, files)
	}

	if (rg.Button(rl.Rectangle{
		X:      (float32(rl.GetScreenWidth())-sidePanel.Width)/2 + sidePanel.Width + 40,
		Y:      float32(rl.GetScreenHeight() - 100),
		Width:  BTNSIZE,
		Height: BTNSIZE,
	}, rg.IconText(rg.ICON_PLAYER_NEXT, ""))) {
		Next(currentPlaying, files)
	}

	if (rg.Spinner(rl.Rectangle{
		X:      float32(rl.GetScreenWidth() - (6 * BTNSIZE)),
		Y:      float32(rl.GetScreenHeight() - 100),
		Width:  BTNSIZE * 5,
		Height: BTNSIZE,
	}, "", volume, 0, 100, spinnerFocus)) {
		spinnerFocus = !spinnerFocus
		rl.SetMusicVolume(files[*currentPlaying].Music, float32(*volume)*0.01)
	}

	// Keyboard Controls
	if rl.IsKeyPressed(rl.KeyComma) {
		Previous(currentPlaying, files)
	} else if rl.IsKeyPressed(rl.KeyPeriod) {
		Next(currentPlaying, files)
	} else if rl.IsKeyPressed(rl.KeySpace) {
		PlayPause(&files[*currentPlaying].Music)
	} else if rl.IsKeyDown(rl.KeyUp) && *volume < 100 {
		*volume += 1
		rl.SetMusicVolume(files[*currentPlaying].Music, float32(*volume)*0.01)
	} else if rl.IsKeyDown(rl.KeyDown) && *volume > 0 {
		*volume -= 1
		rl.SetMusicVolume(files[*currentPlaying].Music, float32(*volume)*0.01)
	} else if (rl.IsKeyDown(rl.KeyLeft)) {
		BackWard(files[*currentPlaying].Music)
		<-time.After(100 * time.Millisecond)
	} else if (rl.IsKeyDown(rl.KeyRight)) {
		Forward(currentPlaying, files)
		<-time.After(100 * time.Millisecond)
	}
}
