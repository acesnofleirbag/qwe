// Copyright (c) The Quickware Editor, 2026

package ui

import (
	"fmt"
	"qwe/internal"
	"qwe/internal/core"
	"qwe/internal/text"
	"strings"

	"github.com/gdamore/tcell/v2"
)

type Area struct {
	x int
	y int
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

func (self *TUI) drawLine(line *text.Line, area *Area) {
	S := self.screen

	cursor := core.EDITOR.GetCursor()
	cursor.ComputeScrollOffset(int64(area.x), int64(area.y))
	off_y := cursor.GetOffsetY()

	line_y := line.GetNum() - off_y
	linenum := line.GetNum() + 1
	numpad := int(core.EDITOR.ComputeNumLineOffset()) - 1

	ftreeWidth := core.EDITOR.GetFileTreeWidth()

	if internal.CONFIG["lineMode"] == internal.LineMode__Relative {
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
	tree := core.EDITOR.GetFileTree()

	if tree == nil || !tree.IsShown() {
		return
	}

	S := self.screen
	_, y_max := S.Size()

	area := Area{
		y: y_max - 1,
	}

	tree.ComputeScrollOffset(area.y)

	focused := core.EDITOR.GetMode() == core.Mode__Tree
	border := tcell.StyleDefault.Foreground(tcell.ColorGray)

	for line := range area.y {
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
		x: x_max,
		y: y_max - 1,
	}

	cursor := core.EDITOR.GetCursor()
	cursor.ComputeScrollOffset(int64(area.x), int64(area.y))
	off_y := cursor.GetOffsetY()

	if buf := core.EDITOR.GetBuffer(); !buf.IsEmpty() {
		line := buf.GetCurLine()

		self.drawLine(line, &area)

		for prev := line.GetPrev(); prev != nil && prev.GetNum() >= off_y; prev = prev.GetPrev() {
			self.drawLine(prev, &area)
		}

		for next := line.GetNext(); next != nil && next.GetNum() < off_y+int64(area.y); next = next.GetNext() {
			self.drawLine(next, &area)
		}
	}
}

func (self *TUI) rehydrateStatusline() {
	S := self.screen
	x_max, y_max := S.Size()

	area := Area{
		x: x_max,
		y: y_max - 1,
	}

	cursor := core.EDITOR.GetCursor()
	mode := fmt.Sprintf("[%v]", core.EDITOR.GetModeAsStr())
	curinfo := fmt.Sprintf("%v:%v", cursor.GetY()+1, cursor.GetX()+1)
	gap := area.x - len(mode) - len(curinfo)

	if core.EDITOR.GetMode() == core.Mode__Command {
		// render cmdline
		for col, ch := range core.EDITOR.GetCmdline() {
			S.SetContent(col, area.y, ch, nil, tcell.StyleDefault)
		}
	} else {
		// render mode
		for col, ch := range mode {
			S.SetContent(col, area.y, ch, nil, tcell.StyleDefault)
		}
	}

	if core.EDITOR.HaveStatus() {
		// render statusline
		for col, ch := range core.EDITOR.GetStatusline() {
			modeGap := len(mode) + 1
			S.SetContent(col+modeGap, area.y, ch, nil, tcell.StyleDefault)
		}

		core.EDITOR.ClearStatusline()
	}

	// render cursor info
	for col, ch := range curinfo {
		S.SetContent(col+len(mode)+gap, area.y, ch, nil, tcell.StyleDefault)
	}
}

func (self *TUI) rehydrateCursor() {
	S := self.screen

	if core.EDITOR.GetMode() == core.Mode__Tree {
		S.HideCursor()
		return
	}

	cursor := core.EDITOR.GetCursor()
	nlineOff := core.EDITOR.ComputeNumLineOffset()
	fileTreeWidth := core.EDITOR.GetFileTreeWidth()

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
