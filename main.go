package main

import (
	"boomy/audio"
	"boomy/layout"
	"fmt"
	"os"
	"path/filepath"

	// "unsafe"

	// tag "github.com/dhowden/tag"
	rg "github.com/gen2brain/raylib-go/raygui"
	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	args := os.Args[1:]

	rl.SetConfigFlags(rl.FlagWindowResizable | rl.FlagMsaa4xHint)
	rl.SetTargetFPS(60)
	rl.InitWindow(800, 600, "Boomy")
	defer rl.CloseWindow()

	rg.LoadStyle("styles/style.txt.rgs")

	rl.InitAudioDevice()
	defer rl.CloseAudioDevice()

	fmt.Printf("INFO: Opening file args %s\n", args[0])
	files := make([]layout.MusicFile, 0)
	for _, path := range args {
		file := rl.LoadMusicStream(path)
		file.Looping = false
		defer rl.UnloadMusicStream(file)

		// f, err := os.Open(path)
		// if err != nil {
		// fmt.Fprintf(os.Stderr, "ERROR: Could not open file %s\n", path)
		// }

		// m, err := tag.ReadFrom(f)
		// if err != nil {
		// 	fmt.Fprintf(os.Stderr,
		// 		"ERROR: Could not read metadata of file %s\n",
		// 		path,
		// 	)
		// }

		// image := rl.NewImage(m.Picture().Data, 300, 300, 1, rl.UncompressedR8g8b8a8)

		files = append(files, layout.MusicFile{
			Name:  filepath.Base(path),
			Path:  path,
			Music: file,
		})
		fmt.Printf("INFO: Opened file %s\n", path)
	}

	currentPlaying := 0

	rl.PlayMusicStream(files[currentPlaying].Music)
	for i := range files {
		defer rl.StopMusicStream(files[i].Music)
	}

	var volume int32 = 50
	rl.SetMusicVolume(files[currentPlaying].Music, float32(volume)*0.01)

	buttonStyle := layout.ButtonStyle{
		NormalButtonBg:     rg.GetStyle(rg.BUTTON, rg.BASE_COLOR_NORMAL),
		NormalButtonColor:  rg.GetStyle(rg.BUTTON, rg.TEXT_COLOR_NORMAL),
		PressedButtonBg:    rg.GetStyle(rg.BUTTON, rg.BASE_COLOR_PRESSED),
		PressedButtonColor: rg.GetStyle(rg.BUTTON, rg.TEXT_COLOR_PRESSED),
	}

	panelScroll := &rl.Vector2{}
	panelView := &rl.Rectangle{}

	// 0 = Wave; 1 = Bars
	dropdownOpt := int32(1)
	dropdownEdit := false

	shader := rl.LoadShader("", "shader.glsl")
	defer rl.UnloadShader(shader)

	rl.SetWindowTitle(fmt.Sprintf("Boomy - %s", files[currentPlaying].Name))

	for !rl.WindowShouldClose() {
		rl.UpdateMusicStream(files[currentPlaying].Music)
		rl.BeginDrawing()

		rl.ClearBackground(rg.GetColor(rg.DEFAULT, rg.BACKGROUND_COLOR))

		// newVar := unsafe.Slice(
		// (*float32)(unsafe.Pointer(files[currentPlaying].Music.Stream.Buffer.Data)),
		// files[currentPlaying].Music.Stream.Buffer.SizeInFrames*2,
		// )
		// fmt.Println('[', newVar[:20], ']')

		layout.Sidebar(files, &currentPlaying, panelScroll, panelView, buttonStyle)
		layout.ProgressBar(files, &currentPlaying)
		layout.Controls(files, &currentPlaying, &volume)

		if (rg.DropdownBox(rl.Rectangle{
			X:      (float32(rl.GetScreenWidth())+layout.GetSidePanel().Width)/2 - 50,
			Y:      layout.GetSidePanel().Y,
			Width:  100,
			Height: 40,
		}, "Wave;Bars", &dropdownOpt, dropdownEdit)) {
			dropdownEdit = !dropdownEdit
		}

		switch dropdownOpt {
		case 0:
			audio.DrawWave(files[currentPlaying].Music)
		case 1:
			audio.DrawBars(files[currentPlaying].Music, shader)
		}

		rl.EndDrawing()
	}
}
