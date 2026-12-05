// Copyright (c) The Quickware Editor, 2026

package ui

import (
	"fmt"
	"qwe/internal"
	"qwe/internal/editor"
	"qwe/internal/text"
	"strings"

	"github.com/gdamore/tcell/v2"
)

var EDITOR = editor.EDITOR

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

func (self *TUI) drawText(S tcell.Screen, x int, y int, text string, style tcell.Style) {
	for col, ch := range text {
		S.SetContent(x+col, y, ch, nil, style)
	}
}

func (self *TUI) drawLine(line *text.Line) {
	S := self.screen

	cursor := EDITOR.GetCursor()

	_, y_max := S.Size()
	height := int64(y_max - 1) // keep the status line free

	cursor.ComputeScrollOffset(height)
	off := cursor.GetOffsetY()

	linenum := line.GetNum() - off
	fileTreeWidth := EDITOR.GetFileTreeWidth()

	numpad := int(EDITOR.ComputeNumLineOffset()) - 1
	num := line.GetNum() + 1

	if internal.CONFIG["lineMode"] == internal.LineMode__Relative {
		if distance := line.GetNum() - cursor.GetY(); distance != 0 {
			num = max(distance, -distance)
		}
	}

	data := fmt.Sprintf("%*d %s", numpad, num, string(line.GetData()))
	self.drawText(S, fileTreeWidth, int(linenum), data, tcell.StyleDefault)
}

func (self *TUI) rehydrateFileTree() {
	tree := EDITOR.GetFileTree()

	if tree == nil || !tree.IsShown() {
		return
	}

	S := self.screen
	_, y_max := S.Size()
	height := y_max - 1 // keep the status line free

	tree.ComputeScrollOffset(height)

	focused := EDITOR.GetMode() == editor.Mode__Tree
	border := tcell.StyleDefault.Foreground(tcell.ColorGray)

	for line := range height {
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

		self.drawText(S, 0, line, string(runes), style)
		S.SetContent(width, line, '|', nil, border)
	}
}

func (self *TUI) rehydrateEditor() {
	S := self.screen

	cursor := EDITOR.GetCursor()

	_, y_max := S.Size()
	height := int64(y_max - 1) // keep the status line free

	cursor.ComputeScrollOffset(height)
	off := cursor.GetOffsetY()

	if buf := EDITOR.GetBuffer(); !buf.IsEmpty() {
		line := buf.GetCurLine()

		self.drawLine(line)

		for prev := line.GetPrev(); prev != nil && prev.GetNum() >= off; prev = prev.GetPrev() {
			self.drawLine(prev)
		}

		for next := line.GetNext(); next != nil && next.GetNum() < off+height; next = next.GetNext() {
			self.drawLine(next)
		}
	}
}

func (self *TUI) rehydrateStatusline() {
	S := self.screen

	x_max, y_max := S.Size()
	cursor := EDITOR.GetCursor()

	mode := fmt.Sprintf("[%v]", EDITOR.GetModeAsStr())
	icursor := fmt.Sprintf("%v:%v", cursor.GetX(), cursor.GetY())

	gap := x_max - len(mode) - len(icursor)

	if EDITOR.GetMode() == editor.Mode__Command {
		// render cmdline
		for col, ch := range EDITOR.GetCmdline() {
			S.SetContent(col, y_max-1, ch, nil, tcell.StyleDefault)
		}
	} else {
		// render mode
		for col, ch := range mode {
			S.SetContent(col, y_max-1, ch, nil, tcell.StyleDefault)
		}
	}

	if EDITOR.HaveStatus() {
		for col, ch := range EDITOR.GetStatusline() {
			modeGap := len(mode) + 1
			S.SetContent(col+modeGap, y_max-1, ch, nil, tcell.StyleDefault)
		}

		EDITOR.ClearStatusline()
	}

	// render cursor info
	for col, ch := range icursor {
		S.SetContent(col+len(mode)+gap, y_max-1, ch, nil, tcell.StyleDefault)
	}
}

func (self *TUI) rehydrateCursor() {
	S := self.screen

	if EDITOR.GetMode() == editor.Mode__Tree {
		S.HideCursor()
		return
	}

	nlineOff := EDITOR.ComputeNumLineOffset()
	cursor := EDITOR.GetCursor()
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
