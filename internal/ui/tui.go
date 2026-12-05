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

func (self *TUI) drawLine(line *text.Line) {
	S := self.screen

	cursor := core.EDITOR.GetCursor()

	_, y_max := S.Size()
	height := int64(y_max - 1) // keep the status line free

	cursor.ComputeScrollOffset(0, height)
	off := cursor.GetOffsetY()

	linePos := line.GetNum() - off
	fileTreeWidth := core.EDITOR.GetFileTreeWidth()

	numpad := int(core.EDITOR.ComputeNumLineOffset()) - 1
	linenum := line.GetNum() + 1

	if internal.CONFIG["lineMode"] == internal.LineMode__Relative {
		if distance := line.GetNum() - cursor.GetY(); distance != 0 {
			linenum = max(distance, -distance)
		}
	}

	data := fmt.Sprintf("%*d %s", numpad, linenum, string(line.GetData()))

	for col, ch := range data {
		S.SetContent(fileTreeWidth+col, int(linePos), ch, nil, tcell.StyleDefault)
	}
}

func (self *TUI) rehydrateFileTree() {
	tree := core.EDITOR.GetFileTree()

	if tree == nil || !tree.IsShown() {
		return
	}

	S := self.screen
	_, y_max := S.Size()
	height := y_max - 1 // keep the status line free

	tree.ComputeScrollOffset(height)

	focused := core.EDITOR.GetMode() == core.Mode__Tree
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

		for col, ch := range string(runes) {
			S.SetContent(col, line, ch, nil, style)
		}

		S.SetContent(width, line, '|', nil, border)
	}
}

func (self *TUI) rehydrateEditor() {
	S := self.screen

	cursor := core.EDITOR.GetCursor()

	_, y_max := S.Size()
	height := int64(y_max - 1) // keep the status line free

	cursor.ComputeScrollOffset(0, height)
	off := cursor.GetOffsetY()

	if buf := core.EDITOR.GetBuffer(); !buf.IsEmpty() {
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
	cursor := core.EDITOR.GetCursor()

	mode := fmt.Sprintf("[%v]", core.EDITOR.GetModeAsStr())
	icursor := fmt.Sprintf("%v:%v", cursor.GetX(), cursor.GetY())

	gap := x_max - len(mode) - len(icursor)

	if core.EDITOR.GetMode() == core.Mode__Command {
		// render cmdline
		for col, ch := range core.EDITOR.GetCmdline() {
			S.SetContent(col, y_max-1, ch, nil, tcell.StyleDefault)
		}
	} else {
		// render mode
		for col, ch := range mode {
			S.SetContent(col, y_max-1, ch, nil, tcell.StyleDefault)
		}
	}

	if core.EDITOR.HaveStatus() {
		for col, ch := range core.EDITOR.GetStatusline() {
			modeGap := len(mode) + 1
			S.SetContent(col+modeGap, y_max-1, ch, nil, tcell.StyleDefault)
		}

		core.EDITOR.ClearStatusline()
	}

	// render cursor info
	for col, ch := range icursor {
		S.SetContent(col+len(mode)+gap, y_max-1, ch, nil, tcell.StyleDefault)
	}
}

func (self *TUI) rehydrateCursor() {
	S := self.screen

	if core.EDITOR.GetMode() == core.Mode__Tree {
		S.HideCursor()
		return
	}

	nlineOff := core.EDITOR.ComputeNumLineOffset()
	cursor := core.EDITOR.GetCursor()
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
