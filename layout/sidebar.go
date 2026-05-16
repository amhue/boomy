package layout

import (
	"fmt"

	rg "github.com/gen2brain/raylib-go/raygui"
	rl "github.com/gen2brain/raylib-go/raylib"
)

type MusicFile struct {
	Name  string
	Path  string
	Music rl.Music
}

type ButtonStyle struct {
	NormalButtonBg     rg.PropertyValue
	NormalButtonColor  rg.PropertyValue
	PressedButtonBg    rg.PropertyValue
	PressedButtonColor rg.PropertyValue
}

func GetSidePanel() rl.Rectangle {
	return rl.Rectangle{
		X:      20,
		Y:      20,
		Width:  200,
		Height: float32(rl.GetScreenHeight()) - 40,
	}
}

func Sidebar(
	files []MusicFile,
	currentPlaying *int,
	panelScroll *rl.Vector2,
	panelView *rl.Rectangle,
	buttonStyle ButtonStyle,
) {
	sidePanel := GetSidePanel()

	panelContent := rl.Rectangle{
		X:      10,
		Y:      20,
		Width:  185,
		Height: float32(len(files)*30) + 10,
	}

	rg.ScrollPanel(sidePanel, "", panelContent, panelScroll, panelView)

	rl.BeginScissorMode(
		panelView.ToInt32().X,
		panelView.ToInt32().Y,
		panelView.ToInt32().Width,
		panelView.ToInt32().Height-10,
	)

	for i, path := range files {
		if i == *currentPlaying {
			rg.SetStyle(
				rg.BUTTON,
				rg.BASE_COLOR_NORMAL,
				buttonStyle.PressedButtonBg,
			)

			rg.SetStyle(
				rg.BUTTON,
				rg.TEXT_COLOR_NORMAL,
				buttonStyle.PressedButtonColor,
			)
		} else {
			rg.SetStyle(
				rg.BUTTON,
				rg.BASE_COLOR_NORMAL,
				buttonStyle.NormalButtonBg,
			)

			rg.SetStyle(
				rg.BUTTON,
				rg.TEXT_COLOR_NORMAL,
				buttonStyle.NormalButtonColor,
			)
		}

		isPressed := rg.Button(rl.Rectangle{
			X:      sidePanel.X + 10,
			Y:      sidePanel.Y + float32(i*30) + panelScroll.Y + 10,
			Width:  panelContent.Width - 15,
			Height: 20,
		}, path.Name)

		if isPressed {
			rl.StopMusicStream(files[*currentPlaying].Music)
			*currentPlaying = i
			rl.PlayMusicStream(files[*currentPlaying].Music)
			PlayPauseIcon = rg.IconText(rg.ICON_PLAYER_PAUSE, "")
		}

		rl.SetWindowTitle(fmt.Sprintf("Boomy - %s", files[*currentPlaying].Name))
		rg.SetStyle(rg.BUTTON, rg.BASE_COLOR_NORMAL, buttonStyle.NormalButtonBg)
		rg.SetStyle(rg.BUTTON, rg.TEXT_COLOR_NORMAL, buttonStyle.NormalButtonColor)
	}

	rl.EndScissorMode()
}
