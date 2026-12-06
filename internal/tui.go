// Copyright (c) The Quickware Editor, 2026

package internal

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
)

type Area struct {
	width  int
	height int
}

type TUI struct {
	screen tcell.Screen
}

func NewScreen() *TUI {
	S, err := tcell.NewScreen()
	if err != nil {
		panic("qwe: error to instantiate a tcell screen")
	}

	err = S.Init()
	if err != nil {
		panic("qwe: error initing tcell screen")
	}

	S.SetStyle(tcell.StyleDefault.Background(tcell.ColorReset).Foreground(tcell.ColorReset))
	S.SetCursorStyle(tcell.CursorStyleBlinkingBlock)
	S.EnableMouse()
	S.Clear()
	S.Sync()

	tui := &TUI{
		screen: S,
	}

	return tui
}

func (self *TUI) GetScreen() tcell.Screen {
	return self.screen
}

func (self *TUI) drawLine(line *Line, area *Area) {
	S := self.screen

	cursor := EDITOR.GetCursor()
	cursor.ComputeScrollOffset(int64(area.width), int64(area.height))
	off_y := cursor.GetOffsetY()

	line_y := line.GetNum() - off_y
	linenum := line.GetNum() + 1
	numpad := int(EDITOR.ComputeNumLineOffset()) - 1

	ftreeWidth := EDITOR.GetFileTreeWidth()

	if CONFIG["lineMode"] == "relative" {
		if dist := line.GetNum() - cursor.GetY(); dist != 0 {
			linenum = max(dist, -dist)
		}
	}

	data := fmt.Sprintf("%*d %s", numpad, linenum, string(line.GetData()))

	for col, ch := range data {
		S.SetContent(ftreeWidth+col, int(line_y), ch, nil, tcell.StyleDefault)
	}
}

func (self *TUI) rehydrateFileTree() {
	tree := EDITOR.GetFileTree()

	if tree == nil || !tree.IsShown() {
		return
	}

	S := self.screen
	_, y_max := S.Size()

	area := Area{
		height: y_max - 1,
	}

	tree.ComputeScrollOffset(area.height)

	focused := EDITOR.GetMode() == Mode__Tree
	border := tcell.StyleDefault.Foreground(tcell.ColorGray)

	for line := range area.height {
		idx := tree.GetScroll() + line

		style := tcell.StyleDefault
		text := ""

		if idx < len(tree.IsVisible()) {
			node := tree.IsVisible()[idx]
			icon := "  "

			if node.IsDir() {
				icon = "> "

				if node.IsExpanded() {
					icon = "/ "
				}

				style = style.Foreground(tcell.ColorLightGray).Bold(true)
			}

			text = strings.Repeat("  ", node.GetDepth()) + icon + node.GetName()

			if idx == tree.GetCursor() {
				if focused {
					style = style.Reverse(true)
				} else {
					style = style.Underline(true)
				}
			}
		}

		runes := []rune(text)
		width := tree.GetWidth()

		if len(runes) > width {
			runes = append(runes[:width-1], '…')
		}

		for len(runes) < width {
			runes = append(runes, ' ')
		}

		for col, ch := range string(runes) {
			S.SetContent(col, line, ch, nil, style)
		}

		S.SetContent(width, line, '|', nil, border)
	}
}

func (self *TUI) rehydrateEditor() {
	S := self.screen
	x_max, y_max := S.Size()

	area := Area{
		width:  x_max,
		height: y_max - 1,
	}

	cursor := EDITOR.GetCursor()
	cursor.ComputeScrollOffset(int64(area.width), int64(area.height))
	off_y := cursor.GetOffsetY()

	if buf := EDITOR.GetBuffer(); !buf.IsEmpty() {
		line := buf.GetCurLine()

		self.drawLine(line, &area)

		for prev := line.GetPrev(); prev != nil && prev.GetNum() >= off_y; prev = prev.GetPrev() {
			self.drawLine(prev, &area)
		}

		for next := line.GetNext(); next != nil && next.GetNum() < off_y+int64(area.height); next = next.GetNext() {
			self.drawLine(next, &area)
		}
	}
}

func (self *TUI) rehydrateStatusline() {
	S := self.screen
	x_max, y_max := S.Size()

	area := Area{
		width:  x_max,
		height: y_max - 1,
	}

	cursor := EDITOR.GetCursor()
	mode := fmt.Sprintf("[%v]", EDITOR.GetModeAsStr())
	curinfo := fmt.Sprintf("%v:%v", cursor.GetY()+1, cursor.GetX()+1)
	gap := area.width - len(mode) - len(curinfo)

	if EDITOR.GetMode() == Mode__Command {
		// render cmdline
		for col, ch := range EDITOR.GetCmdline() {
			S.SetContent(col, area.height, ch, nil, tcell.StyleDefault)
		}
	} else {
		// render mode
		for col, ch := range mode {
			S.SetContent(col, area.height, ch, nil, tcell.StyleDefault)
		}
	}

	if EDITOR.HaveStatus() {
		// render statusline
		for col, ch := range EDITOR.GetStatusline() {
			modeGap := len(mode) + 1
			S.SetContent(col+modeGap, area.height, ch, nil, tcell.StyleDefault)
		}

		EDITOR.ClearStatusline()
	}

	// render cursor info
	for col, ch := range curinfo {
		S.SetContent(col+len(mode)+gap, area.height, ch, nil, tcell.StyleDefault)
	}
}

func (self *TUI) rehydrateCursor() {
	S := self.screen

	if EDITOR.GetMode() == Mode__Tree {
		S.HideCursor()
		return
	}

	cursor := EDITOR.GetCursor()
	nlineOff := EDITOR.ComputeNumLineOffset()
	fileTreeWidth := EDITOR.GetFileTreeWidth()

	S.ShowCursor(fileTreeWidth+int(cursor.GetX()-cursor.GetOffsetX())+int(nlineOff), int(cursor.GetY()-cursor.GetOffsetY()))
}

func (self *TUI) Rehydrate() {
	S := self.screen

	S.Clear()

	self.rehydrateFileTree()
	self.rehydrateEditor()
	self.rehydrateStatusline()
	self.rehydrateCursor()

	S.Show()
}
